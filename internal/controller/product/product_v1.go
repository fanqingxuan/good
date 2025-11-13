package product

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"

	"demo/api/product/v1"
	"demo/internal/util/pinyin"
)

// List 获取货品列表
func (c *ControllerV1) List(ctx context.Context, req *v1.ProductListReq) (res *v1.ProductListRes, err error) {
	res = &v1.ProductListRes{}

	// 计算分页参数
	offset := (req.Page - 1) * req.Size

	// 构建查询
	model := g.DB().Model("product p").
		LeftJoin("category c", "p.category_id = c.id").
		LeftJoin("unit u", "p.unit_id = u.id").
		Fields("p.*, c.name as category_name, u.name as unit_name")

	// 添加搜索条件
	if req.Keyword != "" {
		keyword := "%" + req.Keyword + "%"
		model = model.Where("p.name LIKE ? OR p.pinyin LIKE ? OR p.code LIKE ?", keyword, keyword, keyword)
	}
	if req.Category > 0 {
		model = model.Where("p.category_id", req.Category)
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
		CategoryId   uint    `json:"category_id"`
		CategoryName string  `json:"category_name"`
		UnitId       uint    `json:"unit_id"`
		UnitName     string  `json:"unit_name"`
		Spec         string  `json:"spec"`
		Status       int     `json:"status"`
		TaxPrice     float64 `json:"tax_price"`
		TaxRate      float64 `json:"tax_rate"`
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

	// 添加相同的搜索条件
	if req.Keyword != "" {
		keyword := "%" + req.Keyword + "%"
		countModel = countModel.Where("p.name LIKE ? OR p.pinyin LIKE ? OR p.code LIKE ?", keyword, keyword, keyword)
	}
	if req.Category > 0 {
		countModel = countModel.Where("p.category_id", req.Category)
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
			CategoryId:   prod.CategoryId,
			CategoryName: prod.CategoryName,
			UnitId:       prod.UnitId,
			UnitName:     prod.UnitName,
			Spec:         prod.Spec,
			Status:       prod.Status,
			TaxPrice:     prod.TaxPrice,
			TaxRate:      prod.TaxRate,
			WorkHours:    prod.WorkHours,
			IsSystem:     prod.IsSystem,
			CreatedAt:    prod.CreatedAt,
			UpdatedAt:    prod.UpdatedAt,
		}
	}
	res.Total = total

	return res, nil
}

// Detail 获取货品详情
func (c *ControllerV1) Detail(ctx context.Context, req *v1.ProductDetailReq) (res *v1.ProductDetailRes, err error) {
	res = &v1.ProductDetailRes{}

	var product struct {
		Id           uint    `json:"id"`
		Name         string  `json:"name"`
		Pinyin       string  `json:"pinyin"`
		Code         string  `json:"code"`
		CategoryId   uint    `json:"category_id"`
		CategoryName string  `json:"category_name"`
		UnitId       uint    `json:"unit_id"`
		UnitName     string  `json:"unit_name"`
		Spec         string  `json:"spec"`
		Status       int     `json:"status"`
		TaxPrice     float64 `json:"tax_price"`
		TaxRate      float64 `json:"tax_rate"`
		WorkHours    float64 `json:"work_hours"`
		IsSystem     int     `json:"is_system"`
		CreatedAt    string  `json:"created_at"`
		UpdatedAt    string  `json:"updated_at"`
	}

	err = g.DB().Model("product p").
		LeftJoin("category c", "p.category_id = c.id").
		LeftJoin("unit u", "p.unit_id = u.id").
		Fields("p.*, c.name as category_name, u.name as unit_name").
		Where("p.id", req.Id).
		Where("p.status", 1).
		Scan(&product)
	if err != nil {
		return nil, err
	}

	if product.Id == 0 {
		return nil, gerror.New("货品不存在")
	}

	res.ProductItem = v1.ProductItem{
		Id:           product.Id,
		Name:         product.Name,
		Pinyin:       product.Pinyin,
		Code:         product.Code,
		CategoryId:   product.CategoryId,
		CategoryName: product.CategoryName,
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
		LeftJoin("category_custom_attr ca", "pv.attr_id = ca.id").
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

// Create 创建货品
func (c *ControllerV1) Create(ctx context.Context, req *v1.ProductCreateReq) (res *v1.ProductCreateRes, err error) {
	res = &v1.ProductCreateRes{}

	// 检查货品名称是否已存在
	count, err := g.DB().Model("product").
		Where("name", req.Name).
		Where("status", 1).
		Count()
	if err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, gerror.New("货品名称已存在")
	}

	// 生成拼音首字母
	pinyinStr := pinyin.GetInitials(req.Name)

	// 开启事务
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 插入货品
		result, err := tx.Model("product").Data(g.Map{
			"name":        req.Name,
			"pinyin":      pinyinStr,
			"code":        req.Code,
			"category_id": req.CategoryId,
			"unit_id":     req.UnitId,
			"spec":        req.Spec,
			"tax_price":   req.TaxPrice,
			"tax_rate":    req.TaxRate,
			"work_hours":  req.WorkHours,
			"is_system":   req.IsSystem,
			"status":      1,
		}).Insert()
		if err != nil {
			return err
		}

		productId, err := result.LastInsertId()
		if err != nil {
			return err
		}
		res.Id = uint(productId)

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

// Update 更新货品
func (c *ControllerV1) Update(ctx context.Context, req *v1.ProductUpdateReq) (res *v1.ProductUpdateRes, err error) {
	res = &v1.ProductUpdateRes{}

	// 检查货品名称是否已被其他货品使用
	count, err := g.DB().Model("product").
		Where("name", req.Name).
		Where("id != ?", req.Id).
		Where("status", 1).
		Count()
	if err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, gerror.New("货品名称已存在")
	}

	// 生成拼音首字母
	pinyinStr := pinyin.GetInitials(req.Name)

	// 开启事务
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 更新货品
		_, err := tx.Model("product").
			Where("id", req.Id).
			Data(g.Map{
				"name":        req.Name,
				"pinyin":      pinyinStr,
				"code":        req.Code,
				"category_id": req.CategoryId,
				"unit_id":     req.UnitId,
				"spec":        req.Spec,
				"tax_price":   req.TaxPrice,
				"tax_rate":    req.TaxRate,
				"work_hours":  req.WorkHours,
				"is_system":   req.IsSystem,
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

// Delete 删除货品（软删除）
func (c *ControllerV1) Delete(ctx context.Context, req *v1.ProductDeleteReq) (res *v1.ProductDeleteRes, err error) {
	res = &v1.ProductDeleteRes{}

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
