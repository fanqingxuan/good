package calculator

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"

	v1 "demo/api/calculator/v1"
)

// DeviceTypeList 获取设备类型列表（含关联的产品选项）
func (c *ControllerV1) DeviceTypeList(ctx context.Context, req *v1.DeviceTypeListReq) (res *v1.DeviceTypeListRes, err error) {
	res = &v1.DeviceTypeListRes{
		List: make([]v1.DeviceTypeItem, 0),
	}

	// 查询所有启用的设备类型
	deviceTypes, err := g.DB().Model("calculator_device_type").
		Where("status", 1).
		Order("sort ASC, id ASC").
		All()
	if err != nil {
		return nil, err
	}

	for _, dt := range deviceTypes {
		item := v1.DeviceTypeItem{
			Id:       dt["id"].Uint(),
			TypeCode: dt["type_code"].String(),
			TypeName: dt["type_name"].String(),
			SpecCode: dt["spec_code"].String(),
			SpecName: dt["spec_name"].String(),
			Sort:     dt["sort"].Int(),
			Products: make([]v1.DeviceProductItem, 0),
		}

		// 查询该设备类型关联的产品
		products, err := g.DB().Model("calculator_device_product dp").
			LeftJoin("product p", "dp.product_id = p.id").
			LeftJoin("unit u", "p.unit_id = u.id").
			Fields("dp.id, dp.product_id, dp.is_default, p.name as product_name, p.code as product_code, p.spec, p.tax_price, p.install_price, p.tax_rate, u.name as unit_name").
			Where("dp.device_type_id", item.Id).
			Where("dp.status", 1).
			Where("p.status", 1).
			Order("dp.is_default DESC, dp.sort ASC, dp.id ASC").
			All()
		if err != nil {
			return nil, err
		}

		for _, p := range products {
			item.Products = append(item.Products, v1.DeviceProductItem{
				Id:           p["id"].Uint(),
				ProductId:    p["product_id"].Uint(),
				ProductName:  p["product_name"].String(),
				ProductCode:  p["product_code"].String(),
				Spec:         p["spec"].String(),
				TaxPrice:     p["tax_price"].Float64(),
				InstallPrice: p["install_price"].Float64(),
				TaxRate:      p["tax_rate"].Float64(),
				UnitName:     p["unit_name"].String(),
				IsDefault:    p["is_default"].Int(),
			})
		}

		res.List = append(res.List, item)
	}

	return res, nil
}

// DeviceProductAdd 添加设备产品映射
func (c *ControllerV1) DeviceProductAdd(ctx context.Context, req *v1.DeviceProductAddReq) (res *v1.DeviceProductAddRes, err error) {
	res = &v1.DeviceProductAddRes{}

	// 检查是否已存在相同映射
	count, err := g.DB().Model("calculator_device_product").
		Where("device_type_id", req.DeviceTypeId).
		Where("product_id", req.ProductId).
		Where("status", 1).
		Count()
	if err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, gerror.New("该产品已关联到此设备类型")
	}

	// 如果设置为默认，先取消其他默认
	if req.IsDefault == 1 {
		_, err = g.DB().Model("calculator_device_product").
			Where("device_type_id", req.DeviceTypeId).
			Data(g.Map{"is_default": 0}).
			Update()
		if err != nil {
			return nil, err
		}
	}

	// 插入新映射
	result, err := g.DB().Model("calculator_device_product").Data(g.Map{
		"device_type_id": req.DeviceTypeId,
		"product_id":     req.ProductId,
		"is_default":     req.IsDefault,
		"status":         1,
	}).Insert()
	if err != nil {
		return nil, err
	}

	id, _ := result.LastInsertId()
	res.Id = uint(id)
	return res, nil
}

// DeviceProductDelete 删除设备产品映射
func (c *ControllerV1) DeviceProductDelete(ctx context.Context, req *v1.DeviceProductDeleteReq) (res *v1.DeviceProductDeleteRes, err error) {
	res = &v1.DeviceProductDeleteRes{}

	_, err = g.DB().Model("calculator_device_product").
		Where("id", req.Id).
		Data(g.Map{"status": 0}).
		Update()
	if err != nil {
		return nil, err
	}

	return res, nil
}

// DeviceProductSetDefault 设置默认产品
func (c *ControllerV1) DeviceProductSetDefault(ctx context.Context, req *v1.DeviceProductSetDefaultReq) (res *v1.DeviceProductSetDefaultRes, err error) {
	res = &v1.DeviceProductSetDefaultRes{}

	// 获取该映射记录的设备类型ID
	record, err := g.DB().Model("calculator_device_product").
		Where("id", req.Id).
		One()
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, gerror.New("映射记录不存在")
	}

	deviceTypeId := record["device_type_id"].Uint()

	// 先取消该设备类型下所有默认
	_, err = g.DB().Model("calculator_device_product").
		Where("device_type_id", deviceTypeId).
		Data(g.Map{"is_default": 0}).
		Update()
	if err != nil {
		return nil, err
	}

	// 设置当前记录为默认
	_, err = g.DB().Model("calculator_device_product").
		Where("id", req.Id).
		Data(g.Map{"is_default": 1}).
		Update()
	if err != nil {
		return nil, err
	}

	return res, nil
}
