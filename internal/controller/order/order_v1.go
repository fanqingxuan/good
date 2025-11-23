package order

import (
	"context"
	"fmt"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/xuri/excelize/v2"

	"demo/api/order/v1"
	"demo/internal/consts"
	"demo/internal/util/auth"
)

// generateOrderNo 生成报价单号 格式: CF年月日+4位数字自增
func generateOrderNo(ctx context.Context, tx gdb.TX) (string, error) {
	now := time.Now()
	prefix := fmt.Sprintf("CF%s", now.Format("20060102"))

	// 先检查是否有符合条件的报价单号
	count, err := tx.Model("order").
		Where("order_no LIKE ?", prefix+"%").
		Count()
	if err != nil {
		return "", err
	}

	// 生成新序号
	seqNo := 1
	if count > 0 {
		// 查询已有的最大序号
		var result struct {
			OrderNo string `json:"order_no"`
		}
		err = tx.Model("order").
			Where("order_no LIKE ?", prefix+"%").
			OrderDesc("order_no").
			Limit(1).
			Fields("order_no").
			Scan(&result)
		if err != nil {
			return "", err
		}

		if result.OrderNo != "" && len(result.OrderNo) >= len(prefix)+4 {
			// 提取后4位序号
			var lastSeq int
			fmt.Sscanf(result.OrderNo[len(prefix):], "%d", &lastSeq)
			seqNo = lastSeq + 1
		}
	}

	return fmt.Sprintf("%s%04d", prefix, seqNo), nil
}

// List 获取报价单列表
func (c *ControllerV1) List(ctx context.Context, req *v1.OrderListReq) (res *v1.OrderListRes, err error) {
	res = &v1.OrderListRes{}

	// 获取当前用户信息
	userInfo := auth.GetCurrentUserInfo(ctx)

	offset := (req.Page - 1) * req.Size

	// 构建查询
	model := g.DB().Model("order o").
		LeftJoin("user u1", "o.created_by = u1.id").
		LeftJoin("user u2", "o.abandoned_by = u2.id").
		LeftJoin("user u3", "o.approved_by = u3.id").
		Fields("o.*, u1.real_name as created_by_name, u2.real_name as abandoned_by_name, u3.real_name as approved_by_name")

	// 根据用户类型添加权限过滤
	// UserTypeSuperAdmin：查看所有
	// UserTypeAdmin、UserTypeSupplier：只能查看自己创建的
	// UserTypeNormalUser：只能查看自己创建的
	if userInfo.UserType == consts.UserTypeAdmin || userInfo.UserType == consts.UserTypeNormalUser || userInfo.UserType == consts.UserTypeSupplier {
		// 普通管理员、供应商和普通用户只能查看自己创建的报价单
		model = model.Where("o.created_by", userInfo.UserId)
	}

	// 添加搜索条件
	if req.OrderNo != "" {
		model = model.Where("o.order_no LIKE ?", "%"+req.OrderNo+"%")
	}
	if req.Keyword != "" {
		// 搜索工程名称
		keyword := "%" + req.Keyword + "%"
		model = model.Where("o.project_name LIKE ?", keyword)
	}
	if req.StartTime != "" {
		model = model.Where("o.created_at >= ?", req.StartTime)
	}
	if req.EndTime != "" {
		model = model.Where("o.created_at <= ?", req.EndTime)
	}
	// 状态过滤：如果传了status参数，则按状态过滤；如果没传或传-1，则显示所有
	if req.Status >= 0 {
		model = model.Where("o.status = ?", req.Status)
	}

	// 查询列表
	var orders []struct {
		Id              uint   `json:"id"`
		OrderNo         string `json:"order_no"`
		ProjectName     string `json:"project_name"`
		ProjectCode     string `json:"project_code"`
		Status          int    `json:"status"`
		Remark          string `json:"remark"`
		CreatedBy       uint   `json:"created_by"`
		CreatedByName   string `json:"created_by_name"`
		CreatedAt       string `json:"created_at"`
		UpdatedAt       string `json:"updated_at"`
		ApprovedBy      uint   `json:"approved_by"`
		ApprovedByName  string `json:"approved_by_name"`
		ApprovedAt      string `json:"approved_at"`
		AbandonedBy     uint   `json:"abandoned_by"`
		AbandonedByName string `json:"abandoned_by_name"`
		AbandonedAt     string `json:"abandoned_at"`
	}

	err = model.OrderDesc("o.id").Limit(offset, req.Size).Scan(&orders)
	if err != nil {
		return nil, err
	}

	// 查询总数 - 重新构建查询以避免 Fields 影响
	countModel := g.DB().Model("order o")

	// 添加相同的权限过滤
	if userInfo.UserType == consts.UserTypeAdmin || userInfo.UserType == consts.UserTypeNormalUser || userInfo.UserType == consts.UserTypeSupplier {
		countModel = countModel.Where("o.created_by", userInfo.UserId)
	}

	// 添加相同的搜索条件
	if req.OrderNo != "" {
		countModel = countModel.Where("o.order_no LIKE ?", "%"+req.OrderNo+"%")
	}
	if req.Keyword != "" {
		// 搜索工程名称
		keyword := "%" + req.Keyword + "%"
		countModel = countModel.Where("o.project_name LIKE ?", keyword)
	}
	if req.StartTime != "" {
		countModel = countModel.Where("o.created_at >= ?", req.StartTime)
	}
	if req.EndTime != "" {
		countModel = countModel.Where("o.created_at <= ?", req.EndTime)
	}
	// 状态过滤：与上面保持一致
	if req.Status >= 0 {
		countModel = countModel.Where("o.status = ?", req.Status)
	}

	total, err := countModel.Count()
	if err != nil {
		return nil, err
	}

	res.List = make([]v1.OrderItem, len(orders))
	for i, ord := range orders {
		// 计算该报价单的总工时
		totalWorkHours, err := g.DB().Model("order_item").
			Where("order_id", ord.Id).
			Sum("work_hours_total")
		if err != nil {
			totalWorkHours = 0
		}

		// 计算该报价单的总金额（单价 × 数量，保留2位小数）
		var amountResult struct {
			Total float64 `json:"total"`
		}
		err = g.DB().Model("order_item").
			Where("order_id", ord.Id).
			Fields("SUM(ROUND(unit_price * quantity, 2)) as total").
			Scan(&amountResult)
		if err != nil {
			amountResult.Total = 0
		}

		res.List[i] = v1.OrderItem{
			Id:              ord.Id,
			OrderNo:         ord.OrderNo,
			ProjectName:     ord.ProjectName,
			ProjectCode:     ord.ProjectCode,
			Status:          ord.Status,
			Remark:          ord.Remark,
			CreatedBy:       ord.CreatedBy,
			CreatedByName:   ord.CreatedByName,
			CreatedAt:       ord.CreatedAt,
			UpdatedAt:       ord.UpdatedAt,
			ApprovedBy:      ord.ApprovedBy,
			ApprovedByName:  ord.ApprovedByName,
			ApprovedAt:      ord.ApprovedAt,
			AbandonedBy:     ord.AbandonedBy,
			AbandonedByName: ord.AbandonedByName,
			AbandonedAt:     ord.AbandonedAt,
			TotalWorkHours:  totalWorkHours,
			TotalAmount:     amountResult.Total,
		}
	}
	res.Total = total

	return res, nil
}

// Detail 获取报价单详情
func (c *ControllerV1) Detail(ctx context.Context, req *v1.OrderDetailReq) (res *v1.OrderDetailRes, err error) {
	res = &v1.OrderDetailRes{}

	// 获取当前用户信息
	userInfo := auth.GetCurrentUserInfo(ctx)

	// 查询报价单主信息
	var order struct {
		Id              uint   `json:"id"`
		OrderNo         string `json:"order_no"`
		ProjectName     string `json:"project_name"`
		ProjectCode     string `json:"project_code"`
		Status          int    `json:"status"`
		Remark          string `json:"remark"`
		CreatedBy       uint   `json:"created_by"`
		CreatedByName   string `json:"created_by_name"`
		CreatedAt       string `json:"created_at"`
		UpdatedAt       string `json:"updated_at"`
		AbandonedBy     uint   `json:"abandoned_by"`
		AbandonedByName string `json:"abandoned_by_name"`
		AbandonedAt     string `json:"abandoned_at"`
	}

	model := g.DB().Model("order o").
		LeftJoin("user u1", "o.created_by = u1.id").
		LeftJoin("user u2", "o.abandoned_by = u2.id").
		Fields("o.*, u1.real_name as created_by_name, u2.real_name as abandoned_by_name").
		Where("o.id", req.Id)

	// 添加权限过滤：普通管理员、供应商和普通用户只能查看自己创建的报价单
	if userInfo.UserType == consts.UserTypeAdmin || userInfo.UserType == consts.UserTypeNormalUser || userInfo.UserType == consts.UserTypeSupplier {
		model = model.Where("o.created_by", userInfo.UserId)
	}

	err = model.Scan(&order)
	if err != nil {
		return nil, err
	}

	if order.Id == 0 {
		return nil, gerror.New("报价单不存在或无权限访问")
	}

	// 计算总工时
	totalWorkHours, err := g.DB().Model("order_item").
		Where("order_id", req.Id).
		Sum("work_hours_total")
	if err != nil {
		totalWorkHours = 0
	}

	// 计算总金额（保留2位小数）
	var amountResult struct {
		Total float64 `json:"total"`
	}
	err = g.DB().Model("order_item").
		Where("order_id", req.Id).
		Fields("SUM(ROUND(unit_price * quantity, 2)) as total").
		Scan(&amountResult)
	if err != nil {
		amountResult.Total = 0
	}

	res.OrderItem = v1.OrderItem{
		Id:              order.Id,
		OrderNo:         order.OrderNo,
		ProjectName:     order.ProjectName,
		ProjectCode:     order.ProjectCode,
		Status:          order.Status,
		Remark:          order.Remark,
		CreatedBy:       order.CreatedBy,
		CreatedByName:   order.CreatedByName,
		CreatedAt:       order.CreatedAt,
		UpdatedAt:       order.UpdatedAt,
		AbandonedBy:     order.AbandonedBy,
		AbandonedByName: order.AbandonedByName,
		AbandonedAt:     order.AbandonedAt,
		TotalWorkHours:  totalWorkHours,
		TotalAmount:     amountResult.Total,
	}

	// 查询报价单项（从product表JOIN获取install_price）
	var items []struct {
		Id             uint    `json:"id"`
		ProductId      uint    `json:"product_id"`
		ProductName    string  `json:"product_name"`
		ProductCode    string  `json:"product_code"`
		Pinyin         string  `json:"pinyin"`
		Spec           string  `json:"spec"`
		UnitPrice      float64 `json:"unit_price"`
		InstallPrice   float64 `json:"install_price"`
		TaxRate        float64 `json:"tax_rate"`
		Quantity       float64 `json:"quantity"`
		WorkHoursTotal float64 `json:"work_hours_total"`
	}

	err = g.DB().Model("order_item oi").
		LeftJoin("product p", "oi.product_id = p.id").
		Fields("oi.id, oi.product_id, oi.product_name, oi.product_code, oi.pinyin, oi.spec, oi.unit_price, oi.tax_rate, oi.quantity, oi.work_hours_total, p.install_price").
		Where("oi.order_id", req.Id).
		Scan(&items)
	if err != nil {
		return nil, err
	}

	res.Items = make([]v1.OrderItemDetail, len(items))
	for i, item := range items {
		// 计算单位工时：总工时 / 数量
		var workHours float64
		if item.Quantity > 0 {
			workHours = item.WorkHoursTotal / item.Quantity
		}

		res.Items[i] = v1.OrderItemDetail{
			Id:             item.Id,
			ProductId:      item.ProductId,
			ProductName:    item.ProductName,
			ProductCode:    item.ProductCode,
			Pinyin:         item.Pinyin,
			Spec:           item.Spec,
			UnitPrice:      item.UnitPrice,
			InstallPrice:   item.InstallPrice,
			TaxRate:        item.TaxRate,
			Quantity:       item.Quantity,
			WorkHours:      workHours,
			WorkHoursTotal: item.WorkHoursTotal,
		}
	}

	return res, nil
}

// Create 创建报价单
func (c *ControllerV1) Create(ctx context.Context, req *v1.OrderCreateReq) (res *v1.OrderCreateRes, err error) {
	res = &v1.OrderCreateRes{}

	if len(req.Items) == 0 {
		return nil, gerror.New("报价单项不能为空")
	}

	// 获取当前登录用户ID
	userId := auth.GetCurrentUserId(ctx)
	if userId == 0 {
		return nil, gerror.New("未登录或登录已过期")
	}

	// 开启事务
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 生成报价单号
		orderNo, err := generateOrderNo(ctx, tx)
		if err != nil {
			return err
		}

		// 插入报价单主记录
		result, err := tx.Model("order").Data(g.Map{
			"order_no":     orderNo,
			"project_name": req.ProjectName,
			"project_code": req.ProjectCode,
			"status":       1,
			"remark":       req.Remark,
			"created_by":   userId,
			"created_at":   gtime.Now(),
		}).Insert()
		if err != nil {
			return err
		}

		orderId, err := result.LastInsertId()
		if err != nil {
			return err
		}

		res.Id = uint(orderId)
		res.OrderNo = orderNo

		// 插入报价单项
		for _, item := range req.Items {
			// 查询产品信息
			var product struct {
				Id        uint    `json:"id"`
				Name      string  `json:"name"`
				Code      string  `json:"code"`
				Pinyin    string  `json:"pinyin"`
				Spec      string  `json:"spec"`
				TaxPrice  float64 `json:"tax_price"`
				TaxRate   float64 `json:"tax_rate"`
				WorkHours float64 `json:"work_hours"`
			}

			err = tx.Model("product p").
				Fields("p.*").
				Where("p.id", item.ProductId).
				Where("p.status", 1).
				Scan(&product)
			if err != nil {
				return err
			}

			if product.Id == 0 {
				return gerror.New(fmt.Sprintf("产品ID %d 不存在", item.ProductId))
			}

			// 计算工时合计
			workHoursTotal := product.WorkHours * item.Quantity

			// 插入报价单项
			_, err = tx.Model("order_item").Data(g.Map{
				"order_id":         orderId,
				"product_id":       product.Id,
				"product_name":     product.Name,
				"product_code":     product.Code,
				"pinyin":           product.Pinyin,
				"spec":             product.Spec,
				"unit_price":       product.TaxPrice,
				"tax_rate":         product.TaxRate,
				"quantity":         item.Quantity,
				"work_hours_total": workHoursTotal,
			}).Insert()
			if err != nil {
				return err
			}
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return res, nil
}

// Update 更新报价单
func (c *ControllerV1) Update(ctx context.Context, req *v1.OrderUpdateReq) (res *v1.OrderUpdateRes, err error) {
	res = &v1.OrderUpdateRes{}

	if len(req.Items) == 0 {
		return nil, gerror.New("报价单项不能为空")
	}

	// 获取当前用户信息
	userInfo := auth.GetCurrentUserInfo(ctx)

	// 开启事务
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 检查报价单是否存在且未废弃
		var order struct {
			Id        uint `json:"id"`
			Status    int  `json:"status"`
			CreatedBy uint `json:"created_by"`
		}
		err := tx.Model("order").
			Where("id", req.Id).
			Scan(&order)
		if err != nil {
			return err
		}

		if order.Id == 0 {
			return gerror.New("报价单不存在")
		}
		if order.Status == 0 {
			return gerror.New("报价单已废弃，无法修改")
		}
		if order.Status == 2 {
			return gerror.New("报价单已审批，无法修改")
		}

		// 验证权限：普通管理员、供应商和普通用户只能修改自己创建的报价单
		if userInfo.UserType == consts.UserTypeAdmin || userInfo.UserType == consts.UserTypeNormalUser || userInfo.UserType == consts.UserTypeSupplier {
			if order.CreatedBy != userInfo.UserId {
				return gerror.New("无权限修改此报价单")
			}
		}

		// 更新报价单主记录
		_, err = tx.Model("order").
			Where("id", req.Id).
			Data(g.Map{
				"project_name": req.ProjectName,
				"project_code": req.ProjectCode,
				"remark":       req.Remark,
			}).
			Update()
		if err != nil {
			return err
		}

		// 删除旧报价单项
		_, err = tx.Model("order_item").
			Where("order_id", req.Id).
			Delete()
		if err != nil {
			return err
		}

		// 插入新报价单项
		for _, item := range req.Items {
			// 查询产品信息
			var product struct {
				Id        uint    `json:"id"`
				Name      string  `json:"name"`
				Code      string  `json:"code"`
				Pinyin    string  `json:"pinyin"`
				Spec      string  `json:"spec"`
				TaxPrice  float64 `json:"tax_price"`
				TaxRate   float64 `json:"tax_rate"`
				WorkHours float64 `json:"work_hours"`
			}

			err = tx.Model("product p").
				Fields("p.*").
				Where("p.id", item.ProductId).
				Where("p.status", 1).
				Scan(&product)
			if err != nil {
				return err
			}

			if product.Id == 0 {
				return gerror.New(fmt.Sprintf("产品ID %d 不存在", item.ProductId))
			}

			// 计算工时合计
			workHoursTotal := product.WorkHours * item.Quantity

			// 插入报价单项
			_, err = tx.Model("order_item").Data(g.Map{
				"order_id":         req.Id,
				"product_id":       product.Id,
				"product_name":     product.Name,
				"product_code":     product.Code,
				"pinyin":           product.Pinyin,
				"spec":             product.Spec,
				"unit_price":       product.TaxPrice,
				"tax_rate":         product.TaxRate,
				"quantity":         item.Quantity,
				"work_hours_total": workHoursTotal,
			}).Insert()
			if err != nil {
				return err
			}
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return res, nil
}

// Abandon 废弃报价单
func (c *ControllerV1) Abandon(ctx context.Context, req *v1.OrderAbandonReq) (res *v1.OrderAbandonRes, err error) {
	res = &v1.OrderAbandonRes{}

	// 获取当前登录用户ID
	userId := auth.GetCurrentUserId(ctx)
	if userId == 0 {
		return nil, gerror.New("未登录或登录已过期")
	}

	// 检查报价单是否存在且处于待审批状态
	var order struct {
		Id     uint `json:"id"`
		Status int  `json:"status"`
	}
	err = g.DB().Model("order").
		Where("id", req.Id).
		Scan(&order)
	if err != nil {
		return nil, err
	}

	if order.Id == 0 {
		return nil, gerror.New("报价单不存在")
	}

	if order.Status == 0 {
		return nil, gerror.New("报价单已废弃")
	}

	if order.Status == 2 {
		return nil, gerror.New("报价单已审批，无法废弃")
	}

	// 更新报价单状态为已废弃
	_, err = g.DB().Model("order").
		Where("id", req.Id).
		Data(g.Map{
			"status":       0,
			"abandoned_by": userId,
			"abandoned_at": gtime.Now(),
		}).
		Update()
	if err != nil {
		return nil, err
	}

	return res, nil
}

// Export 导出报价单明细
func (c *ControllerV1) Export(ctx context.Context, req *v1.OrderExportReq) (res *v1.OrderExportRes, err error) {
	res = &v1.OrderExportRes{}

	// 查询报价单主信息（包含工程名称和编号）
	var order struct {
		Id          uint   `json:"id"`
		OrderNo     string `json:"order_no"`
		ProjectName string `json:"project_name"`
		ProjectCode string `json:"project_code"`
		Status      int    `json:"status"`
		Remark      string `json:"remark"`
	}

	err = g.DB().Model("order").
		Fields("id, order_no, project_name, project_code, status, remark").
		Where("id", req.Id).
		Scan(&order)
	if err != nil {
		return nil, err
	}

	if order.Id == 0 {
		return nil, gerror.New("报价单不存在")
	}

	// 查询所有自定义属性定义
	var customAttrs []struct {
		Id       uint   `json:"id"`
		AttrName string `json:"attr_name"`
	}
	err = g.DB().Model("custom_attr").
		Fields("id, attr_name").
		Where("status", 1).
		OrderAsc("sort_order").
		Scan(&customAttrs)
	if err != nil {
		return nil, err
	}

	// 查询报价单项（从product表JOIN获取install_price）
	var items []struct {
		ProductId      uint    `json:"product_id"`
		ProductName    string  `json:"product_name"`
		ProductCode    string  `json:"product_code"`
		Spec           string  `json:"spec"`
		UnitPrice      float64 `json:"unit_price"`
		InstallPrice   float64 `json:"install_price"`
		TaxRate        float64 `json:"tax_rate"`
		Quantity       float64 `json:"quantity"`
		WorkHoursTotal float64 `json:"work_hours_total"`
	}

	err = g.DB().Model("order_item oi").
		LeftJoin("product p", "oi.product_id = p.id").
		Fields("oi.product_id, oi.product_name, oi.product_code, oi.spec, oi.unit_price, oi.tax_rate, oi.quantity, oi.work_hours_total, p.install_price").
		Where("oi.order_id", req.Id).
		Scan(&items)
	if err != nil {
		return nil, err
	}

	// 为每个产品查询单位和自定义属性值
	type ItemWithAttrs struct {
		ProductId      uint
		ProductName    string
		ProductCode    string
		Spec           string
		UnitName       string
		UnitPrice      float64
		InstallPrice   float64
		TaxRate        float64
		Quantity       float64
		WorkHoursTotal float64
		CustomAttrs    map[uint]string // attrId -> attrValue
	}

	var enrichedItems []ItemWithAttrs
	for _, item := range items {
		// 查询产品单位
		var product struct {
			UnitName string `json:"unit_name"`
		}
		g.DB().Model("product p").
			LeftJoin("unit u", "p.unit_id = u.id").
			Fields("u.name as unit_name").
			Where("p.id", item.ProductId).
			Scan(&product)

		// 查询产品的自定义属性值
		var attrValues []struct {
			AttrId    uint   `json:"attr_id"`
			AttrValue string `json:"attr_value"`
		}
		g.DB().Model("product_custom_attr_value").
			Fields("attr_id, attr_value").
			Where("product_id", item.ProductId).
			Scan(&attrValues)

		customAttrMap := make(map[uint]string)
		for _, av := range attrValues {
			customAttrMap[av.AttrId] = av.AttrValue
		}

		enrichedItems = append(enrichedItems, ItemWithAttrs{
			ProductId:      item.ProductId,
			ProductName:    item.ProductName,
			ProductCode:    item.ProductCode,
			Spec:           item.Spec,
			UnitName:       product.UnitName,
			UnitPrice:      item.UnitPrice,
			InstallPrice:   item.InstallPrice,
			TaxRate:        item.TaxRate,
			Quantity:       item.Quantity,
			WorkHoursTotal: item.WorkHoursTotal,
			CustomAttrs:    customAttrMap,
		})
	}

	// 创建Excel文件
	f := excelize.NewFile()
	defer func() {
		if err := f.Close(); err != nil {
			g.Log().Error(ctx, err)
		}
	}()

	sheetName := "报价单明细"
	index, err := f.NewSheet(sheetName)
	if err != nil {
		return nil, err
	}
	f.SetActiveSheet(index)
	f.DeleteSheet("Sheet1")

	// 设置标题样式（第一行 - 报价单）
	titleStyle, err := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{
			Bold: true,
			Size: 16,
		},
		Alignment: &excelize.Alignment{
			Horizontal: "center",
			Vertical:   "center",
		},
	})
	if err != nil {
		return nil, err
	}

	// 设置表头样式（第三行）
	headerStyle, err := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{
			Bold: true,
			Size: 11,
		},
		Alignment: &excelize.Alignment{
			Horizontal: "center",
			Vertical:   "center",
		},
		Fill: excelize.Fill{
			Type:    "pattern",
			Color:   []string{"#E0E0E0"},
			Pattern: 1,
		},
		Border: []excelize.Border{
			{Type: "left", Color: "000000", Style: 1},
			{Type: "top", Color: "000000", Style: 1},
			{Type: "bottom", Color: "000000", Style: 1},
			{Type: "right", Color: "000000", Style: 1},
		},
	})
	if err != nil {
		return nil, err
	}

	// 设置数据样式
	dataStyle, err := f.NewStyle(&excelize.Style{
		Alignment: &excelize.Alignment{
			Vertical: "center",
		},
		Border: []excelize.Border{
			{Type: "left", Color: "000000", Style: 1},
			{Type: "top", Color: "000000", Style: 1},
			{Type: "bottom", Color: "000000", Style: 1},
			{Type: "right", Color: "000000", Style: 1},
		},
	})
	if err != nil {
		return nil, err
	}

	// 计算总列数：序号 + 产品编号 + 产品名称 + 规格型号 + 自定义属性数量 + 单位 + 数量 + 单价 + 金额 + 安装单价 + 安装费用 + 税率 + 备注
	totalCols := 13 + len(customAttrs) // 基础13列 + 自定义属性列

	// 第一行：合并单元格，居中显示"报价单"
	lastCol, _ := excelize.ColumnNumberToName(totalCols)
	f.SetCellValue(sheetName, "A1", "报价单")
	f.MergeCell(sheetName, "A1", lastCol+"1")
	f.SetCellStyle(sheetName, "A1", lastCol+"1", titleStyle)
	f.SetRowHeight(sheetName, 1, 30)

	// 第二行：工程名称和编号
	projectCodeText := order.ProjectCode
	if projectCodeText == "" {
		projectCodeText = "-"
	}
	f.SetCellValue(sheetName, "A2", fmt.Sprintf("工程名称：%s                           编号：%s", order.ProjectName, projectCodeText))
	f.MergeCell(sheetName, "A2", lastCol+"2")
	f.SetRowHeight(sheetName, 2, 20)

	// 第三行：表头
	headers := []string{"序号", "产品编号", "产品名称", "规格型号"}
	// 添加自定义属性列
	for _, attr := range customAttrs {
		headers = append(headers, attr.AttrName)
	}
	// 添加固定列
	headers = append(headers, "单位", "数量", "单价", "金额", "安装单价", "安装费用", "税率", "备注")

	col := 1
	for _, header := range headers {
		cell, _ := excelize.CoordinatesToCellName(col, 3)
		f.SetCellValue(sheetName, cell, header)
		f.SetCellStyle(sheetName, cell, cell, headerStyle)
		col++
	}
	f.SetRowHeight(sheetName, 3, 25)

	// 写入数据（从第4行开始）
	row := 4
	var totalAmount float64
	for idx, item := range enrichedItems {
		col = 1

		// 序号
		cell, _ := excelize.CoordinatesToCellName(col, row)
		f.SetCellValue(sheetName, cell, idx+1)
		f.SetCellStyle(sheetName, cell, cell, dataStyle)
		col++

		// 产品编号
		cell, _ = excelize.CoordinatesToCellName(col, row)
		f.SetCellValue(sheetName, cell, item.ProductCode)
		f.SetCellStyle(sheetName, cell, cell, dataStyle)
		col++

		// 产品名称
		cell, _ = excelize.CoordinatesToCellName(col, row)
		f.SetCellValue(sheetName, cell, item.ProductName)
		f.SetCellStyle(sheetName, cell, cell, dataStyle)
		col++

		// 规格型号
		cell, _ = excelize.CoordinatesToCellName(col, row)
		f.SetCellValue(sheetName, cell, item.Spec)
		f.SetCellStyle(sheetName, cell, cell, dataStyle)
		col++

		// 自定义属性值
		for _, attr := range customAttrs {
			cell, _ = excelize.CoordinatesToCellName(col, row)
			attrValue := item.CustomAttrs[attr.Id]
			if attrValue == "" {
				attrValue = "-"
			}
			f.SetCellValue(sheetName, cell, attrValue)
			f.SetCellStyle(sheetName, cell, cell, dataStyle)
			col++
		}

		// 单位
		cell, _ = excelize.CoordinatesToCellName(col, row)
		f.SetCellValue(sheetName, cell, item.UnitName)
		f.SetCellStyle(sheetName, cell, cell, dataStyle)
		col++

		// 数量
		cell, _ = excelize.CoordinatesToCellName(col, row)
		f.SetCellValue(sheetName, cell, item.Quantity)
		f.SetCellStyle(sheetName, cell, cell, dataStyle)
		col++

		// 单价
		cell, _ = excelize.CoordinatesToCellName(col, row)
		f.SetCellValue(sheetName, cell, item.UnitPrice)
		f.SetCellStyle(sheetName, cell, cell, dataStyle)
		col++

		// 金额
		amount := item.UnitPrice * item.Quantity
		totalAmount += amount
		cell, _ = excelize.CoordinatesToCellName(col, row)
		f.SetCellValue(sheetName, cell, fmt.Sprintf("%.2f", amount))
		f.SetCellStyle(sheetName, cell, cell, dataStyle)
		col++

		// 安装单价
		cell, _ = excelize.CoordinatesToCellName(col, row)
		f.SetCellValue(sheetName, cell, item.InstallPrice)
		f.SetCellStyle(sheetName, cell, cell, dataStyle)
		col++

		// 安装费用
		installFee := item.InstallPrice * item.Quantity
		cell, _ = excelize.CoordinatesToCellName(col, row)
		f.SetCellValue(sheetName, cell, fmt.Sprintf("%.2f", installFee))
		f.SetCellStyle(sheetName, cell, cell, dataStyle)
		col++

		// 税率（数值类型）
		cell, _ = excelize.CoordinatesToCellName(col, row)
		f.SetCellValue(sheetName, cell, item.TaxRate)
		f.SetCellStyle(sheetName, cell, cell, dataStyle)
		col++

		// 备注
		cell, _ = excelize.CoordinatesToCellName(col, row)
		f.SetCellValue(sheetName, cell, order.Remark)
		f.SetCellStyle(sheetName, cell, cell, dataStyle)

		row++
	}

	// 设置列宽
	f.SetColWidth(sheetName, "A", "A", 8)   // 序号
	f.SetColWidth(sheetName, "B", "B", 15)  // 产品编号
	f.SetColWidth(sheetName, "C", "C", 20)  // 产品名称
	f.SetColWidth(sheetName, "D", "D", 15)  // 规格型号

	// 自定义属性列宽
	startCol := 5
	for i := 0; i < len(customAttrs); i++ {
		colName, _ := excelize.ColumnNumberToName(startCol + i)
		f.SetColWidth(sheetName, colName, colName, 12)
	}

	// 固定列宽
	unitCol, _ := excelize.ColumnNumberToName(5 + len(customAttrs))
	f.SetColWidth(sheetName, unitCol, unitCol, 10) // 单位

	qtyCol, _ := excelize.ColumnNumberToName(6 + len(customAttrs))
	f.SetColWidth(sheetName, qtyCol, qtyCol, 10) // 数量

	priceCol, _ := excelize.ColumnNumberToName(7 + len(customAttrs))
	f.SetColWidth(sheetName, priceCol, priceCol, 12) // 单价

	amountCol, _ := excelize.ColumnNumberToName(8 + len(customAttrs))
	f.SetColWidth(sheetName, amountCol, amountCol, 12) // 金额

	installPriceCol, _ := excelize.ColumnNumberToName(9 + len(customAttrs))
	f.SetColWidth(sheetName, installPriceCol, installPriceCol, 12) // 安装单价

	installFeeCol, _ := excelize.ColumnNumberToName(10 + len(customAttrs))
	f.SetColWidth(sheetName, installFeeCol, installFeeCol, 12) // 安装费用

	taxCol, _ := excelize.ColumnNumberToName(11 + len(customAttrs))
	f.SetColWidth(sheetName, taxCol, taxCol, 10) // 税率

	remarkCol, _ := excelize.ColumnNumberToName(12 + len(customAttrs))
	f.SetColWidth(sheetName, remarkCol, remarkCol, 20) // 备注

	// 获取HTTP请求对象
	r := ghttp.RequestFromCtx(ctx)
	if r == nil {
		return nil, gerror.New("无法获取请求对象")
	}

	// 设置响应头
	fileName := fmt.Sprintf("报价单_%s_%s.xlsx", order.ProjectName, order.OrderNo)
	r.Response.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	r.Response.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", fileName))

	// 写入响应
	buf, err := f.WriteToBuffer()
	if err != nil {
		return nil, err
	}

	r.Response.Write(buf.Bytes())
	r.ExitAll()

	return res, nil
}

// Approve 审批报价单
func (c *ControllerV1) Approve(ctx context.Context, req *v1.OrderApproveReq) (res *v1.OrderApproveRes, err error) {
	res = &v1.OrderApproveRes{}

	// 获取当前登录用户ID和用户类型
	userId := auth.GetCurrentUserId(ctx)
	if userId == 0 {
		return nil, gerror.New("未登录或登录已过期")
	}

	// 获取用户信息，检查是否有审批权限（只有超级管理员可以审批）
	userInfo := auth.GetCurrentUserInfo(ctx)
	if userInfo.UserType != consts.UserTypeSuperAdmin {
		return nil, gerror.New("无权限审批，只有超级管理员可以审批报价单")
	}

	// 检查报价单是否存在且处于待审批状态
	var order struct {
		Id     uint `json:"id"`
		Status int  `json:"status"`
	}

	err = g.DB().Model("order").
		Where("id", req.Id).
		Scan(&order)
	if err != nil {
		return nil, err
	}

	if order.Id == 0 {
		return nil, gerror.New("报价单不存在")
	}

	if order.Status == 0 {
		return nil, gerror.New("报价单已废弃，无法审批")
	}

	if order.Status == 2 {
		return nil, gerror.New("报价单已审批，请勿重复审批")
	}

	// 更新报价单状态为已审批
	_, err = g.DB().Model("order").
		Where("id", req.Id).
		Data(g.Map{
			"status":      2,
			"approved_by": userId,
			"approved_at": gtime.Now(),
		}).
		Update()
	if err != nil {
		return nil, err
	}

	return res, nil
}

