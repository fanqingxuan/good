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

	offset := (req.Page - 1) * req.Size

	// 构建查询
	model := g.DB().Model("order o").
		LeftJoin("user u1", "o.created_by = u1.id").
		LeftJoin("user u2", "o.abandoned_by = u2.id").
		Fields("o.*, u1.real_name as created_by_name, u2.real_name as abandoned_by_name")

	// 添加搜索条件
	if req.OrderNo != "" {
		model = model.Where("o.order_no LIKE ?", "%"+req.OrderNo+"%")
	}
	if req.Keyword != "" {
		// 通过报价单项关联产品搜索
		keyword := "%" + req.Keyword + "%"
		model = model.Where("EXISTS (SELECT 1 FROM order_item oi WHERE oi.order_id = o.id AND (oi.product_name LIKE ? OR oi.pinyin LIKE ? OR oi.product_code LIKE ?))", keyword, keyword, keyword)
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

	err = model.OrderDesc("o.id").Limit(offset, req.Size).Scan(&orders)
	if err != nil {
		return nil, err
	}

	// 查询总数 - 重新构建查询以避免 Fields 影响
	countModel := g.DB().Model("order o")

	// 添加相同的搜索条件
	if req.OrderNo != "" {
		countModel = countModel.Where("o.order_no LIKE ?", "%"+req.OrderNo+"%")
	}
	if req.Keyword != "" {
		keyword := "%" + req.Keyword + "%"
		countModel = countModel.Where("EXISTS (SELECT 1 FROM order_item oi WHERE oi.order_id = o.id AND (oi.product_name LIKE ? OR oi.pinyin LIKE ? OR oi.product_code LIKE ?))", keyword, keyword, keyword)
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
			Status:          ord.Status,
			Remark:          ord.Remark,
			CreatedBy:       ord.CreatedBy,
			CreatedByName:   ord.CreatedByName,
			CreatedAt:       ord.CreatedAt,
			UpdatedAt:       ord.UpdatedAt,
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

	// 查询报价单主信息
	var order struct {
		Id              uint   `json:"id"`
		OrderNo         string `json:"order_no"`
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

	err = g.DB().Model("order o").
		LeftJoin("user u1", "o.created_by = u1.id").
		LeftJoin("user u2", "o.abandoned_by = u2.id").
		Fields("o.*, u1.real_name as created_by_name, u2.real_name as abandoned_by_name").
		Where("o.id", req.Id).
		Scan(&order)
	if err != nil {
		return nil, err
	}

	if order.Id == 0 {
		return nil, gerror.New("报价单不存在")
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

	// 查询报价单项
	var items []struct {
		Id             uint    `json:"id"`
		ProductId      uint    `json:"product_id"`
		ProductName    string  `json:"product_name"`
		ProductCode    string  `json:"product_code"`
		Pinyin         string  `json:"pinyin"`
		CategoryName   string  `json:"category_name"`
		Spec           string  `json:"spec"`
		UnitPrice      float64 `json:"unit_price"`
		TaxRate        float64 `json:"tax_rate"`
		Quantity       float64 `json:"quantity"`
		WorkHoursTotal float64 `json:"work_hours_total"`
	}

	err = g.DB().Model("order_item").
		Where("order_id", req.Id).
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
			CategoryName:   item.CategoryName,
			Spec:           item.Spec,
			UnitPrice:      item.UnitPrice,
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
			"order_no":   orderNo,
			"status":     1,
			"remark":     req.Remark,
			"created_by": userId,
			"created_at": gtime.Now(),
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
				Id           uint    `json:"id"`
				Name         string  `json:"name"`
				Code         string  `json:"code"`
				Pinyin       string  `json:"pinyin"`
				CategoryId   uint    `json:"category_id"`
				CategoryName string  `json:"category_name"`
				Spec         string  `json:"spec"`
				TaxPrice     float64 `json:"tax_price"`
				TaxRate      float64 `json:"tax_rate"`
				WorkHours    float64 `json:"work_hours"`
			}

			err = tx.Model("product p").
				LeftJoin("category c", "p.category_id = c.id").
				Fields("p.*, c.name as category_name").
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
				"category_name":    product.CategoryName,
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

	// 开启事务
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 检查报价单是否存在且未废弃
		var order struct {
			Id     uint `json:"id"`
			Status int  `json:"status"`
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

		// 更新报价单主记录
		_, err = tx.Model("order").
			Where("id", req.Id).
			Data(g.Map{
				"remark": req.Remark,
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
				Id           uint    `json:"id"`
				Name         string  `json:"name"`
				Code         string  `json:"code"`
				Pinyin       string  `json:"pinyin"`
				CategoryId   uint    `json:"category_id"`
				CategoryName string  `json:"category_name"`
				Spec         string  `json:"spec"`
				TaxPrice     float64 `json:"tax_price"`
				TaxRate      float64 `json:"tax_rate"`
				WorkHours    float64 `json:"work_hours"`
			}

			err = tx.Model("product p").
				LeftJoin("category c", "p.category_id = c.id").
				Fields("p.*, c.name as category_name").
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
				"category_name":    product.CategoryName,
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

	// 检查报价单是否存在
	count, err := g.DB().Model("order").
		Where("id", req.Id).
		Where("status", 1).
		Count()
	if err != nil {
		return nil, err
	}
	if count == 0 {
		return nil, gerror.New("报价单不存在或已废弃")
	}

	// 更新报价单状态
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

	// 查询报价单主信息
	var order struct {
		Id            uint   `json:"id"`
		OrderNo       string `json:"order_no"`
		Status        int    `json:"status"`
		Remark        string `json:"remark"`
		CreatedByName string `json:"created_by_name"`
		CreatedAt     string `json:"created_at"`
	}

	err = g.DB().Model("order o").
		LeftJoin("user u", "o.created_by = u.id").
		Fields("o.id, o.order_no, o.status, o.remark, o.created_at, u.real_name as created_by_name").
		Where("o.id", req.Id).
		Scan(&order)
	if err != nil {
		return nil, err
	}

	if order.Id == 0 {
		return nil, gerror.New("报价单不存在")
	}

	// 查询报价单项
	var items []struct {
		ProductName    string  `json:"product_name"`
		ProductCode    string  `json:"product_code"`
		CategoryName   string  `json:"category_name"`
		Spec           string  `json:"spec"`
		UnitPrice      float64 `json:"unit_price"`
		TaxRate        float64 `json:"tax_rate"`
		Quantity       float64 `json:"quantity"`
		WorkHoursTotal float64 `json:"work_hours_total"`
	}

	err = g.DB().Model("order_item").
		Where("order_id", req.Id).
		Scan(&items)
	if err != nil {
		return nil, err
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

	// 设置标题样式
	titleStyle, err := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{
			Bold: true,
			Size: 12,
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
	})
	if err != nil {
		return nil, err
	}

	// 设置标题行样式（加大字体）
	headerStyle, err := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{
			Bold: true,
			Size: 14,
		},
		Alignment: &excelize.Alignment{
			Horizontal: "center",
			Vertical:   "center",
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
	})
	if err != nil {
		return nil, err
	}

	// 写入标题行（第一行合并居中）
	exportTime := time.Now().Format("2006-01-02 15:04:05")
	titleText := fmt.Sprintf("报价单号：%s    导出时间：%s", order.OrderNo, exportTime)
	f.SetCellValue(sheetName, "A1", titleText)
	f.MergeCell(sheetName, "A1", "K1")
	f.SetCellStyle(sheetName, "A1", "K1", headerStyle)
	f.SetRowHeight(sheetName, 1, 25)

	// 写入报价单基本信息（第2-3行）
	f.SetCellValue(sheetName, "A2", "创建人：")
	f.SetCellValue(sheetName, "B2", order.CreatedByName)
	f.SetCellValue(sheetName, "D2", "创建时间：")
	f.SetCellValue(sheetName, "E2", order.CreatedAt)
	f.SetCellValue(sheetName, "A3", "备注：")
	f.SetCellValue(sheetName, "B3", order.Remark)
	f.MergeCell(sheetName, "B3", "K3")

	// 写入表头（第5行）
	headers := []string{"产品名称", "产品编号", "分类", "规格", "未税单价", "未税金额", "含税单价", "税率(%)", "数量", "工时(h)", "含税金额"}
	for i, header := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 5)
		f.SetCellValue(sheetName, cell, header)
		f.SetCellStyle(sheetName, cell, cell, titleStyle)
	}

	// 写入数据（从第6行开始）
	row := 6
	var totalAmount float64         // 含税总金额
	var totalUntaxedAmount float64  // 未税总金额
	var totalWorkHours float64
	for _, item := range items {
		// 含税金额
		amount := item.UnitPrice * item.Quantity
		totalAmount += amount

		// 计算未税单价和未税金额
		var untaxedUnitPrice float64
		var untaxedAmount float64
		if item.TaxRate > 0 {
			// 未税单价 = 含税单价 / (1 + 税率)
			untaxedUnitPrice = item.UnitPrice / (1 + item.TaxRate)
			untaxedAmount = untaxedUnitPrice * item.Quantity
		} else {
			// 如果没有税率，未税价格等于含税价格
			untaxedUnitPrice = item.UnitPrice
			untaxedAmount = amount
		}
		totalUntaxedAmount += untaxedAmount
		totalWorkHours += item.WorkHoursTotal

		f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), item.ProductName)
		f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), item.ProductCode)
		f.SetCellValue(sheetName, fmt.Sprintf("C%d", row), item.CategoryName)
		f.SetCellValue(sheetName, fmt.Sprintf("D%d", row), item.Spec)
		f.SetCellValue(sheetName, fmt.Sprintf("E%d", row), fmt.Sprintf("%.2f", untaxedUnitPrice)) // 未税单价
		f.SetCellValue(sheetName, fmt.Sprintf("F%d", row), fmt.Sprintf("%.2f", untaxedAmount))    // 未税金额
		f.SetCellValue(sheetName, fmt.Sprintf("G%d", row), item.UnitPrice)             // 含税单价
		f.SetCellValue(sheetName, fmt.Sprintf("H%d", row), item.TaxRate*100)           // 税率(%)
		f.SetCellValue(sheetName, fmt.Sprintf("I%d", row), item.Quantity)              // 数量
		f.SetCellValue(sheetName, fmt.Sprintf("J%d", row), item.WorkHoursTotal)        // 工时
		f.SetCellValue(sheetName, fmt.Sprintf("K%d", row), fmt.Sprintf("%.2f", amount))// 含税金额

		// 设置数据样式
		for col := 1; col <= 11; col++ {
			cell, _ := excelize.CoordinatesToCellName(col, row)
			f.SetCellStyle(sheetName, cell, cell, dataStyle)
		}
		row++
	}

	// 写入合计行
	f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), "合计")
	f.SetCellValue(sheetName, fmt.Sprintf("F%d", row), fmt.Sprintf("%.2f", totalUntaxedAmount)) // 未税总金额
	f.SetCellValue(sheetName, fmt.Sprintf("J%d", row), fmt.Sprintf("%.2f", totalWorkHours))     // 总工时
	f.SetCellValue(sheetName, fmt.Sprintf("K%d", row), fmt.Sprintf("%.2f", totalAmount))        // 含税总金额
	f.SetCellStyle(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("K%d", row), titleStyle)

	// 设置列宽
	f.SetColWidth(sheetName, "A", "A", 20)  // 产品名称
	f.SetColWidth(sheetName, "B", "B", 15)  // 产品编号
	f.SetColWidth(sheetName, "C", "C", 15)  // 分类
	f.SetColWidth(sheetName, "D", "D", 20)  // 规格
	f.SetColWidth(sheetName, "E", "E", 12)  // 未税单价
	f.SetColWidth(sheetName, "F", "F", 12)  // 未税金额
	f.SetColWidth(sheetName, "G", "G", 12)  // 含税单价
	f.SetColWidth(sheetName, "H", "H", 12)  // 税率(%)
	f.SetColWidth(sheetName, "I", "I", 10)  // 数量
	f.SetColWidth(sheetName, "J", "J", 12)  // 工时(h)
	f.SetColWidth(sheetName, "K", "K", 12)  // 含税金额

	// 获取HTTP请求对象
	r := ghttp.RequestFromCtx(ctx)
	if r == nil {
		return nil, gerror.New("无法获取请求对象")
	}

	// 设置响应头
	fileName := fmt.Sprintf("报价单明细_%s.xlsx", order.OrderNo)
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
