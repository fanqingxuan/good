package product

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/xuri/excelize/v2"

	"demo/api/product/v1"
	"demo/internal/consts"
	"demo/internal/util/auth"
	"demo/internal/util/pinyin"
	productutil "demo/internal/util/product"
)

// List 获取产品列表
func (c *ControllerV1) List(ctx context.Context, req *v1.ProductListReq) (res *v1.ProductListRes, err error) {
	res = &v1.ProductListRes{}

	// 获取当前用户信息
	userInfo := auth.GetCurrentUserInfo(ctx)

	// 计算分页参数
	offset := (req.Page - 1) * req.Size

	// 构建查询
	model := g.DB().Model("product p").
		LeftJoin("unit u", "p.unit_id = u.id").
		Fields("p.*, u.name as unit_name")

	// 根据用户类型添加权限过滤
	// 如果是用于选择场景（如报价单选择产品），则不进行权限过滤，显示所有产品
	// UserTypeSuperAdmin：查看所有
	// UserTypeAdmin、UserTypeSupplier：只能查看自己创建的
	// UserTypeNormalUser：无权限访问产品
	if req.ForSelection != 1 {
		// 非选择场景，进行权限过滤
		if userInfo.UserType == consts.UserTypeAdmin || userInfo.UserType == consts.UserTypeSupplier {
			// 普通管理员和供应商只能查看自己创建的产品
			model = model.Where("p.created_by", userInfo.UserId)
		} else if userInfo.UserType == consts.UserTypeNormalUser {
			// 普通用户无权限访问产品管理
			return nil, gerror.New("无权限访问")
		}
	}

	// 添加搜索条件
	if req.Keyword != "" {
		keyword := "%" + req.Keyword + "%"
		model = model.Where("p.name LIKE ? OR p.pinyin LIKE ? OR p.code LIKE ?", keyword, keyword, keyword)
	}
	if req.Status > 0 {
		model = model.Where("p.status", req.Status)
	} else {
		model = model.Where("p.status", 1)
	}

	// 查询列表
	var products []struct {
		Id           uint    `json:"id"`
		Name         string  `json:"name"`
		Pinyin       string  `json:"pinyin"`
		Code         string  `json:"code"`
		UnitId       uint    `json:"unit_id"`
		UnitName     string  `json:"unit_name"`
		Spec         string  `json:"spec"`
		Status       int     `json:"status"`
		TaxPrice     float64 `json:"tax_price"`
		TaxRate      float64 `json:"tax_rate"`
		InstallPrice float64 `json:"install_price"`
		WorkHours    float64 `json:"work_hours"`
		IsSystem     int     `json:"is_system"`
		CreatedAt    string  `json:"created_at"`
		UpdatedAt    string  `json:"updated_at"`
	}

	err = model.OrderDesc("p.id").Limit(offset, req.Size).Scan(&products)
	if err != nil {
		return nil, err
	}

	// 查询总数 - 重新构建查询以避免 Fields 影响
	countModel := g.DB().Model("product p")

	// 添加相同的权限过滤
	if req.ForSelection != 1 {
		// 非选择场景，进行权限过滤
		if userInfo.UserType == consts.UserTypeAdmin || userInfo.UserType == consts.UserTypeSupplier {
			countModel = countModel.Where("p.created_by", userInfo.UserId)
		} else if userInfo.UserType == consts.UserTypeNormalUser {
			return nil, gerror.New("无权限访问")
		}
	}

	// 添加相同的搜索条件
	if req.Keyword != "" {
		keyword := "%" + req.Keyword + "%"
		countModel = countModel.Where("p.name LIKE ? OR p.pinyin LIKE ? OR p.code LIKE ?", keyword, keyword, keyword)
	}
	if req.Status > 0 {
		countModel = countModel.Where("p.status", req.Status)
	} else {
		countModel = countModel.Where("p.status", 1)
	}

	total, err := countModel.Count()
	if err != nil {
		return nil, err
	}

	// 转换数据
	res.List = make([]v1.ProductItem, len(products))
	for i, prod := range products {
		res.List[i] = v1.ProductItem{
			Id:           prod.Id,
			Name:         prod.Name,
			Pinyin:       prod.Pinyin,
			Code:         prod.Code,
			UnitId:       prod.UnitId,
			UnitName:     prod.UnitName,
			Spec:         prod.Spec,
			Status:       prod.Status,
			TaxPrice:     prod.TaxPrice,
			TaxRate:      prod.TaxRate,
			InstallPrice: prod.InstallPrice,
			WorkHours:    prod.WorkHours,
			IsSystem:     prod.IsSystem,
			CreatedAt:    prod.CreatedAt,
			UpdatedAt:    prod.UpdatedAt,
		}
	}
	res.Total = total

	return res, nil
}

// Detail 获取产品详情
func (c *ControllerV1) Detail(ctx context.Context, req *v1.ProductDetailReq) (res *v1.ProductDetailRes, err error) {
	res = &v1.ProductDetailRes{}

	// 获取当前用户信息
	userInfo := auth.GetCurrentUserInfo(ctx)

	var product struct {
		Id           uint    `json:"id"`
		Name         string  `json:"name"`
		Pinyin       string  `json:"pinyin"`
		Code         string  `json:"code"`
		UnitId       uint    `json:"unit_id"`
		UnitName     string  `json:"unit_name"`
		Spec         string  `json:"spec"`
		Status       int     `json:"status"`
		TaxPrice     float64 `json:"tax_price"`
		TaxRate      float64 `json:"tax_rate"`
		WorkHours    float64 `json:"work_hours"`
		IsSystem     int     `json:"is_system"`
		CreatedBy    uint    `json:"created_by"`
		CreatedAt    string  `json:"created_at"`
		UpdatedAt    string  `json:"updated_at"`
	}

	model := g.DB().Model("product p").
		LeftJoin("unit u", "p.unit_id = u.id").
		Fields("p.*, u.name as unit_name").
		Where("p.id", req.Id).
		Where("p.status", 1)

	// 添加权限过滤：普通管理员和供应商只能查看自己创建的产品
	if userInfo.UserType == consts.UserTypeAdmin || userInfo.UserType == consts.UserTypeSupplier {
		model = model.Where("p.created_by", userInfo.UserId)
	} else if userInfo.UserType == consts.UserTypeNormalUser {
		return nil, gerror.New("无权限访问")
	}

	err = model.Scan(&product)
	if err != nil {
		return nil, err
	}

	if product.Id == 0 {
		return nil, gerror.New("产品不存在或无权限访问")
	}

	res.ProductItem = v1.ProductItem{
		Id:           product.Id,
		Name:         product.Name,
		Pinyin:       product.Pinyin,
		Code:         product.Code,
		UnitId:       product.UnitId,
		UnitName:     product.UnitName,
		Spec:         product.Spec,
		Status:       product.Status,
		TaxPrice:     product.TaxPrice,
		TaxRate:      product.TaxRate,
		WorkHours:    product.WorkHours,
		IsSystem:     product.IsSystem,
		CreatedAt:    product.CreatedAt,
		UpdatedAt:    product.UpdatedAt,
	}

	// 查询自定义属性值
	var attrValues []struct {
		AttrId    uint   `json:"attr_id"`
		AttrName  string `json:"attr_name"`
		AttrType  string `json:"attr_type"`
		AttrValue string `json:"attr_value"`
	}

	err = g.DB().Model("product_custom_attr_value pv").
		LeftJoin("custom_attr ca", "pv.attr_id = ca.id").
		Fields("pv.attr_id, ca.attr_name, ca.attr_type, pv.attr_value").
		Where("pv.product_id", req.Id).
		Scan(&attrValues)
	if err != nil {
		return nil, err
	}

	res.CustomAttrs = make([]v1.ProductCustomAttr, len(attrValues))
	for i, attr := range attrValues {
		res.CustomAttrs[i] = v1.ProductCustomAttr{
			AttrId:    attr.AttrId,
			AttrName:  attr.AttrName,
			AttrType:  attr.AttrType,
			AttrValue: attr.AttrValue,
		}
	}

	return res, nil
}

// Create 创建产品
func (c *ControllerV1) Create(ctx context.Context, req *v1.ProductCreateReq) (res *v1.ProductCreateRes, err error) {
	res = &v1.ProductCreateRes{}

	// 检查产品编号唯一性（如果不为空）
	if req.Code != "" {
		count, err := g.DB().Model("product").
			Where("code", req.Code).
			Where("status", 1).
			Count()
		if err != nil {
			return nil, err
		}
		if count > 0 {
			return nil, gerror.New("产品编号已存在")
		}
	}

	// 检查规格型号唯一性（如果不为空）
	if req.Spec != "" {
		count, err := g.DB().Model("product").
			Where("spec", req.Spec).
			Where("status", 1).
			Count()
		if err != nil {
			return nil, err
		}
		if count > 0 {
			return nil, gerror.New("规格型号已存在")
		}
	}

	// 生成拼音首字母
	pinyinStr := pinyin.GetInitials(req.Name)

	// 获取当前登录用户ID
	userId := auth.GetCurrentUserId(ctx)

	// 开启事务
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 插入产品
		result, err := tx.Model("product").Data(g.Map{
			"name":          req.Name,
			"pinyin":        pinyinStr,
			"code":          req.Code,
			"unit_id":       req.UnitId,
			"spec":          req.Spec,
			"tax_price":     req.TaxPrice,
			"tax_rate":      req.TaxRate,
			"install_price": req.InstallPrice,
			"work_hours":    req.WorkHours,
			"is_system":     req.IsSystem,
			"created_by":    userId,
			"status":        1,
		}).Insert()
		if err != nil {
			return err
		}

		productId, err := result.LastInsertId()
		if err != nil {
			return err
		}
		res.Id = uint(productId)

		// 如果产品编号为空，自动生成：SN-0000001 (SN + 7位数字ID)
		_, err = productutil.GenerateProductCode(ctx, tx, productId, req.Code)
		if err != nil {
			return err
		}

		// 插入自定义属性值
		if len(req.CustomAttrs) > 0 {
			for _, attr := range req.CustomAttrs {
				_, err = tx.Model("product_custom_attr_value").Data(g.Map{
					"product_id": productId,
					"attr_id":    attr.AttrId,
					"attr_value": attr.AttrValue,
				}).Insert()
				if err != nil {
					return err
				}
			}
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return res, nil
}

// Update 更新产品
func (c *ControllerV1) Update(ctx context.Context, req *v1.ProductUpdateReq) (res *v1.ProductUpdateRes, err error) {
	res = &v1.ProductUpdateRes{}

	// 获取当前用户信息
	userInfo := auth.GetCurrentUserInfo(ctx)

	// 验证权限：普通管理员和供应商只能更新自己创建的产品
	if userInfo.UserType == consts.UserTypeAdmin || userInfo.UserType == consts.UserTypeSupplier {
		// 检查产品是否是当前用户创建的
		var product struct {
			CreatedBy uint `json:"created_by"`
		}
		err := g.DB().Model("product").
			Fields("created_by").
			Where("id", req.Id).
			Where("status", 1).
			Scan(&product)
		if err != nil {
			return nil, err
		}
		if product.CreatedBy == 0 {
			return nil, gerror.New("产品不存在")
		}
		if product.CreatedBy != userInfo.UserId {
			return nil, gerror.New("无权限修改此产品")
		}
	} else if userInfo.UserType == consts.UserTypeNormalUser {
		return nil, gerror.New("无权限访问")
	}

	// 检查产品编号唯一性（如果不为空）
	if req.Code != "" {
		count, err := g.DB().Model("product").
			Where("code", req.Code).
			Where("id != ?", req.Id).
			Where("status", 1).
			Count()
		if err != nil {
			return nil, err
		}
		if count > 0 {
			return nil, gerror.New("产品编号已存在")
		}
	}

	// 检查规格型号唯一性（如果不为空）
	if req.Spec != "" {
		count, err := g.DB().Model("product").
			Where("spec", req.Spec).
			Where("id != ?", req.Id).
			Where("status", 1).
			Count()
		if err != nil {
			return nil, err
		}
		if count > 0 {
			return nil, gerror.New("规格型号已存在")
		}
	}

	// 生成拼音首字母
	pinyinStr := pinyin.GetInitials(req.Name)

	// 开启事务
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 更新产品
		_, err := tx.Model("product").
			Where("id", req.Id).
			Data(g.Map{
				"name":          req.Name,
				"pinyin":        pinyinStr,
				"code":          req.Code,
				"unit_id":       req.UnitId,
				"spec":          req.Spec,
				"tax_price":     req.TaxPrice,
				"tax_rate":      req.TaxRate,
				"install_price": req.InstallPrice,
				"work_hours":    req.WorkHours,
				"is_system":     req.IsSystem,
			}).Update()
		if err != nil {
			return err
		}

		// 删除旧的自定义属性值
		_, err = tx.Model("product_custom_attr_value").
			Where("product_id", req.Id).
			Delete()
		if err != nil {
			return err
		}

		// 插入新的自定义属性值
		if len(req.CustomAttrs) > 0 {
			for _, attr := range req.CustomAttrs {
				_, err = tx.Model("product_custom_attr_value").Data(g.Map{
					"product_id": req.Id,
					"attr_id":    attr.AttrId,
					"attr_value": attr.AttrValue,
				}).Insert()
				if err != nil {
					return err
				}
			}
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return res, nil
}

// Delete 删除产品（软删除）
func (c *ControllerV1) Delete(ctx context.Context, req *v1.ProductDeleteReq) (res *v1.ProductDeleteRes, err error) {
	res = &v1.ProductDeleteRes{}

	// 获取当前用户信息
	userInfo := auth.GetCurrentUserInfo(ctx)

	// 验证权限：普通管理员和供应商只能删除自己创建的产品
	if userInfo.UserType == consts.UserTypeAdmin || userInfo.UserType == consts.UserTypeSupplier {
		// 检查产品是否是当前用户创建的
		var product struct {
			CreatedBy uint `json:"created_by"`
		}
		err := g.DB().Model("product").
			Fields("created_by").
			Where("id", req.Id).
			Where("status", 1).
			Scan(&product)
		if err != nil {
			return nil, err
		}
		if product.CreatedBy == 0 {
			return nil, gerror.New("产品不存在")
		}
		if product.CreatedBy != userInfo.UserId {
			return nil, gerror.New("无权限删除此产品")
		}
	} else if userInfo.UserType == consts.UserTypeNormalUser {
		return nil, gerror.New("无权限访问")
	}

	_, err = g.DB().Model("product").
		Where("id", req.Id).
		Data(g.Map{
			"status": 0,
		}).
		Update()
	if err != nil {
		return nil, err
	}

	return res, nil
}

// ImportTemplate 下载产品导入模板
func (c *ControllerV1) ImportTemplate(ctx context.Context, req *v1.ProductImportTemplateReq) (res *v1.ProductImportTemplateRes, err error) {
	res = &v1.ProductImportTemplateRes{}

	// 获取所有有效的自定义属性
	var customAttrs []struct {
		Id       uint   `json:"id"`
		AttrName string `json:"attr_name"`
		AttrType string `json:"attr_type"`
	}
	err = g.DB().Model("custom_attr").
		Fields("id, attr_name, attr_type").
		Where("status", 1).
		OrderAsc("sort_order").
		Scan(&customAttrs)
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

	sheetName := "产品导入模板"
	index, err := f.NewSheet(sheetName)
	if err != nil {
		return nil, err
	}
	f.SetActiveSheet(index)
	f.DeleteSheet("Sheet1")

	// 设置表头样式
	headerStyle, err := f.NewStyle(&excelize.Style{
		Alignment: &excelize.Alignment{
			Horizontal: "center",
			Vertical:   "center",
		},
		Fill: excelize.Fill{
			Type:    "pattern",
			Color:   []string{"#4472C4"},
			Pattern: 1,
		},
		Font: &excelize.Font{
			Bold:  true,
			Size:  11,
			Color: "#FFFFFF",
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

	// 设置说明文字样式
	noteStyle, err := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{
			Size:  10,
			Color: "#FF0000",
		},
	})
	if err != nil {
		return nil, err
	}

	// 构建表头
	headers := []string{
		"产品ID", "产品名称*", "产品编号", "单位", "规格型号",
		"含税价格", "税点", "安装单价", "工时",
	}
	// 添加自定义属性列
	for _, attr := range customAttrs {
		headers = append(headers, attr.AttrName)
	}

	// 写入表头
	col := 1
	for _, header := range headers {
		cell, _ := excelize.CoordinatesToCellName(col, 1)
		f.SetCellValue(sheetName, cell, header)
		f.SetCellStyle(sheetName, cell, cell, headerStyle)
		// 设置列宽
		colName, _ := excelize.ColumnNumberToName(col)
		f.SetColWidth(sheetName, colName, colName, 15)
		col++
	}
	f.SetRowHeight(sheetName, 1, 25)

	// 写入说明行（第二行）
	f.SetCellValue(sheetName, "A2", "说明：")
	f.SetCellStyle(sheetName, "A2", "A2", noteStyle)
	f.SetCellValue(sheetName, "B2", "产品ID为空则新增，填写则更新对应产品；产品名称必填且系统内唯一；单位填写单位名称")
	lastCol, _ := excelize.ColumnNumberToName(len(headers))
	f.MergeCell(sheetName, "B2", lastCol+"2")

	// 写入示例数据（第三行）
	sampleData := []interface{}{
		"", "示例产品名称", "P001", "个", "10*20*30",
		100.00, 13.00, 50.00, 2.50,
	}
	// 自定义属性示例
	for range customAttrs {
		sampleData = append(sampleData, "示例值")
	}

	col = 1
	for _, value := range sampleData {
		cell, _ := excelize.CoordinatesToCellName(col, 3)
		f.SetCellValue(sheetName, cell, value)
		col++
	}

	// 保存到response
	r := g.RequestFromCtx(ctx)
	r.Response.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	r.Response.Header().Set("Content-Disposition", "attachment; filename=product_import_template.xlsx")
	r.Response.Header().Set("Content-Transfer-Encoding", "binary")

	buf, err := f.WriteToBuffer()
	if err != nil {
		return nil, err
	}

	r.Response.Write(buf.Bytes())

	return res, nil
}

// Import 导入产品
func (c *ControllerV1) Import(ctx context.Context, req *v1.ProductImportReq) (res *v1.ProductImportRes, err error) {
	res = &v1.ProductImportRes{
		Errors: make([]string, 0),
	}

	r := g.RequestFromCtx(ctx)
	file := r.GetUploadFile("file")
	if file == nil {
		return nil, gerror.New("请上传文件")
	}

	// 读取Excel文件
	fileReader, err := file.Open()
	if err != nil {
		return nil, gerror.New("文件打开失败: " + err.Error())
	}
	defer fileReader.Close()

	f, err := excelize.OpenReader(fileReader)
	if err != nil {
		return nil, gerror.New("文件读取失败: " + err.Error())
	}
	defer func() {
		if err := f.Close(); err != nil {
			g.Log().Error(ctx, err)
		}
	}()

	// 获取第一个sheet
	sheets := f.GetSheetList()
	if len(sheets) == 0 {
		return nil, gerror.New("Excel文件无有效工作表")
	}
	sheetName := sheets[0]

	// 读取所有行
	rows, err := f.GetRows(sheetName)
	if err != nil {
		return nil, gerror.New("读取数据失败: " + err.Error())
	}

	if len(rows) < 2 {
		return nil, gerror.New("Excel文件无有效数据")
	}

	// 获取当前登录用户ID
	userId := auth.GetCurrentUserId(ctx)

	// 解析表头
	headers := rows[0]
	if len(headers) < 8 {
		return nil, gerror.New("Excel模板格式不正确，请使用下载的模板")
	}

	// 构建期望的表头（与模板一致）
	expectedHeaders := []string{
		"产品ID", "产品名称*", "产品编号", "单位", "规格型号",
		"含税价格", "税点", "安装单价", "工时",
	}

	// 获取所有自定义属性，构建完整的期望表头
	var customAttrsForValidation []struct {
		Id       uint   `json:"id"`
		AttrName string `json:"attr_name"`
	}
	err = g.DB().Model("custom_attr").
		Fields("id, attr_name").
		Where("status", 1).
		OrderAsc("sort_order").
		Scan(&customAttrsForValidation)
	if err != nil {
		return nil, err
	}

	// 添加自定义属性到期望表头
	for _, attr := range customAttrsForValidation {
		expectedHeaders = append(expectedHeaders, attr.AttrName)
	}

	// 验证表头数量
	if len(headers) != len(expectedHeaders) {
		return nil, gerror.New(fmt.Sprintf("Excel列数不正确，期望%d列，实际%d列，请使用最新下载的模板", len(expectedHeaders), len(headers)))
	}

	// 验证表头内容和顺序
	for i, expected := range expectedHeaders {
		if i >= len(headers) {
			return nil, gerror.New(fmt.Sprintf("Excel表头不完整，缺少第%d列：%s", i+1, expected))
		}
		actual := strings.TrimSpace(headers[i])
		if actual != expected {
			return nil, gerror.New(fmt.Sprintf("Excel第%d列表头不正确，期望「%s」，实际为「%s」，请使用下载的模板", i+1, expected, actual))
		}
	}

	// 获取所有自定义属性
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

	// 构建自定义属性名称到ID的映射
	attrNameToId := make(map[string]uint)
	for _, attr := range customAttrs {
		attrNameToId[attr.AttrName] = attr.Id
	}

	// 获取所有单位
	var units []struct {
		Id   uint   `json:"id"`
		Name string `json:"name"`
	}
	err = g.DB().Model("unit").
		Fields("id, name").
		Where("status", 1).
		Scan(&units)
	if err != nil {
		return nil, err
	}

	// 构建单位名称到ID的映射
	unitNameToId := make(map[string]uint)
	for _, unit := range units {
		unitNameToId[unit.Name] = unit.Id
	}

	// 跳过表头和说明行
	// 第1行：表头
	// 第2行：说明（如果存在）
	// 第3行开始：数据行（如果是"示例产品名称"则跳过）
	startRow := 1 // 跳过表头
	if len(rows) > 2 && strings.Contains(fmt.Sprint(rows[1]), "说明") {
		startRow = 2 // 跳过说明行
	}

	// 第一阶段：验证所有数据，收集所有错误
	type ImportRow struct {
		rowNum       int
		productId    uint
		productName  string
		productCode  string
		unitId       uint
		spec         string
		taxPrice     float64
		taxRate      float64
		installPrice float64
		workHours    float64
		customAttrs  []struct {
			attrId    uint
			attrValue string
		}
	}
	var validRows []ImportRow

	for i := startRow; i < len(rows); i++ {
		row := rows[i]
		rowNum := i + 1

		// 跳过空行
		if len(row) == 0 || (len(row) > 1 && row[1] == "") {
			continue
		}

		// 跳过示例数据行
		if len(row) > 1 && strings.TrimSpace(row[1]) == "示例产品名称" {
			continue
		}

		var importRow ImportRow
		importRow.rowNum = rowNum
		hasError := false

		// 解析产品ID
		var productId uint
		if len(row) > 0 && row[0] != "" {
			id, err := strconv.ParseUint(row[0], 10, 64)
			if err != nil {
				res.Errors = append(res.Errors, fmt.Sprintf("第%d行: 产品ID格式错误", rowNum))
				hasError = true
			} else {
				productId = uint(id)
			}
		}
		importRow.productId = productId

		// 产品名称（必填）
		if len(row) < 2 || row[1] == "" {
			res.Errors = append(res.Errors, fmt.Sprintf("第%d行: 产品名称不能为空", rowNum))
			hasError = true
			continue
		}
		productName := strings.TrimSpace(row[1])
		importRow.productName = productName

		// 产品编号
		if len(row) > 2 {
			importRow.productCode = strings.TrimSpace(row[2])
		}

		// 单位
		var unitId uint
		if len(row) > 3 && row[3] != "" {
			unitName := strings.TrimSpace(row[3])
			if id, ok := unitNameToId[unitName]; ok {
				unitId = id
			} else {
				res.Errors = append(res.Errors, fmt.Sprintf("第%d行: 单位'%s'不存在", rowNum, unitName))
				hasError = true
			}
		}
		importRow.unitId = unitId

		// 规格
		if len(row) > 4 {
			importRow.spec = strings.TrimSpace(row[4])
		}

		// 含税价格
		if len(row) > 5 && row[5] != "" {
			price, err := strconv.ParseFloat(row[5], 64)
			if err != nil {
				res.Errors = append(res.Errors, fmt.Sprintf("第%d行: 含税价格格式错误", rowNum))
				hasError = true
			} else {
				importRow.taxPrice = price
			}
		}

		// 税点
		if len(row) > 6 && row[6] != "" {
			rate, err := strconv.ParseFloat(row[6], 64)
			if err != nil {
				res.Errors = append(res.Errors, fmt.Sprintf("第%d行: 税点格式错误", rowNum))
				hasError = true
			} else {
				importRow.taxRate = rate
			}
		}

		// 安装单价
		if len(row) > 7 && row[7] != "" {
			installPrice, err := strconv.ParseFloat(row[7], 64)
			if err != nil {
				res.Errors = append(res.Errors, fmt.Sprintf("第%d行: 安装单价格式错误", rowNum))
				hasError = true
			} else {
				importRow.installPrice = installPrice
			}
		}

		// 工时
		if len(row) > 8 && row[8] != "" {
			hours, err := strconv.ParseFloat(row[8], 64)
			if err != nil {
				res.Errors = append(res.Errors, fmt.Sprintf("第%d行: 工时格式错误", rowNum))
				hasError = true
			} else {
				importRow.workHours = hours
			}
		}

		// 自定义属性
		for j := 9; j < len(row) && j < len(headers); j++ {
			attrName := headers[j]
			attrValue := strings.TrimSpace(row[j])

			if attrValue != "" {
				if attrId, ok := attrNameToId[attrName]; ok {
					importRow.customAttrs = append(importRow.customAttrs, struct {
						attrId    uint
						attrValue string
					}{attrId, attrValue})
				}
			}
		}

		if !hasError {
			validRows = append(validRows, importRow)
		}
	}

	// 如果有任何验证错误，直接返回，不执行导入
	if len(res.Errors) > 0 {
		res.FailCount = len(res.Errors)
		return res, nil
	}

	// 第二阶段：在事务中检查唯一性并导入数据
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		for _, importRow := range validRows {
			// 检查产品编号唯一性（如果不为空）
			if importRow.productCode != "" {
				var count int
				var err error
				if importRow.productId == 0 {
					// 新增时检查是否已存在
					count, err = tx.Model("product").
						Where("code", importRow.productCode).
						Where("status", 1).
						Count()
				} else {
					// 更新时检查是否被其他产品使用
					count, err = tx.Model("product").
						Where("code", importRow.productCode).
						Where("id != ?", importRow.productId).
						Where("status", 1).
						Count()
				}
				if err != nil {
					return err
				}
				if count > 0 {
					res.Errors = append(res.Errors, fmt.Sprintf("第%d行: 产品编号'%s'已存在", importRow.rowNum, importRow.productCode))
					res.FailCount++
					return gerror.New(fmt.Sprintf("第%d行: 产品编号'%s'已存在", importRow.rowNum, importRow.productCode))
				}
			}

			// 检查规格型号唯一性（如果不为空）
			if importRow.spec != "" {
				var count int
				var err error
				if importRow.productId == 0 {
					// 新增时检查是否已存在
					count, err = tx.Model("product").
						Where("spec", importRow.spec).
						Where("status", 1).
						Count()
				} else {
					// 更新时检查是否被其他产品使用
					count, err = tx.Model("product").
						Where("spec", importRow.spec).
						Where("id != ?", importRow.productId).
						Where("status", 1).
						Count()
				}
				if err != nil {
					return err
				}
				if count > 0 {
					res.Errors = append(res.Errors, fmt.Sprintf("第%d行: 规格型号'%s'已存在", importRow.rowNum, importRow.spec))
					res.FailCount++
					return gerror.New(fmt.Sprintf("第%d行: 规格型号'%s'已存在", importRow.rowNum, importRow.spec))
				}
			}

			// 生成拼音
			pinyinStr := pinyin.GetInitials(importRow.productName)

			// 新增或更新产品
			if importRow.productId == 0 {
				// 新增
				result, err := tx.Model("product").Data(g.Map{
					"name":          importRow.productName,
					"pinyin":        pinyinStr,
					"code":          importRow.productCode,
					"unit_id":       importRow.unitId,
					"spec":          importRow.spec,
					"tax_price":     importRow.taxPrice,
					"tax_rate":      importRow.taxRate,
					"install_price": importRow.installPrice,
					"work_hours":    importRow.workHours,
					"is_system":     1,
					"created_by":    userId,
					"status":        1,
				}).Insert()
				if err != nil {
					return err
				}

				id, err := result.LastInsertId()
				if err != nil {
					return err
				}
				importRow.productId = uint(id)

				// 如果产品编号为空，自动生成：SN-0000001 (SN + 7位数字ID)
				_, err = productutil.GenerateProductCode(ctx, tx, id, importRow.productCode)
				if err != nil {
					return err
				}
			} else {
				// 更新 - 先检查产品是否存在
				count, err := tx.Model("product").
					Where("id", importRow.productId).
					Where("status", 1).
					Count()
				if err != nil {
					return err
				}
				if count == 0 {
					res.Errors = append(res.Errors, fmt.Sprintf("第%d行: 产品ID %d 不存在", importRow.rowNum, importRow.productId))
					res.FailCount++
					return gerror.New(fmt.Sprintf("第%d行: 产品ID %d 不存在", importRow.rowNum, importRow.productId))
				}

				_, err = tx.Model("product").
					Where("id", importRow.productId).
					Data(g.Map{
						"name":          importRow.productName,
						"pinyin":        pinyinStr,
						"code":          importRow.productCode,
						"unit_id":       importRow.unitId,
						"spec":          importRow.spec,
						"tax_price":     importRow.taxPrice,
						"tax_rate":      importRow.taxRate,
						"install_price": importRow.installPrice,
						"work_hours":    importRow.workHours,
						"is_system":     1,
					}).Update()
				if err != nil {
					return err
				}

				// 删除旧的自定义属性值
				_, err = tx.Model("product_custom_attr_value").
					Where("product_id", importRow.productId).
					Delete()
				if err != nil {
					return err
				}
			}

			// 插入自定义属性值
			for _, attr := range importRow.customAttrs {
				_, err := tx.Model("product_custom_attr_value").Data(g.Map{
					"product_id": importRow.productId,
					"attr_id":    attr.attrId,
					"attr_value": attr.attrValue,
				}).Insert()
				if err != nil {
					return err
				}
			}

			res.SuccessCount++
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return res, nil
}

