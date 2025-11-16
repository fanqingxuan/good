package customattr

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"

	"demo/api/customattr/v1"
)

// List 获取自定义属性列表
func (c *ControllerV1) List(ctx context.Context, req *v1.CustomAttrListReq) (res *v1.CustomAttrListRes, err error) {
	res = &v1.CustomAttrListRes{}

	offset := (req.Page - 1) * req.Size

	// 构建查询
	model := g.DB().Model("custom_attr").Where("status", 1)

	// 查询列表
	var attrs []struct {
		Id           uint   `json:"id"`
		AttrName     string `json:"attr_name"`
		AttrType     string `json:"attr_type"`
		IsRequired   int    `json:"is_required"`
		DefaultValue string `json:"default_value"`
		Options      string `json:"options"`
		SortOrder    int    `json:"sort_order"`
		Status       int    `json:"status"`
		CreatedAt    string `json:"created_at"`
		UpdatedAt    string `json:"updated_at"`
	}

	err = model.OrderAsc("sort_order").OrderDesc("id").Limit(offset, req.Size).Scan(&attrs)
	if err != nil {
		return nil, err
	}

	// 查询总数
	total, err := g.DB().Model("custom_attr").Where("status", 1).Count()
	if err != nil {
		return nil, err
	}

	res.List = make([]v1.CustomAttrItem, len(attrs))
	for i, attr := range attrs {
		res.List[i] = v1.CustomAttrItem{
			Id:           attr.Id,
			AttrName:     attr.AttrName,
			AttrType:     attr.AttrType,
			IsRequired:   attr.IsRequired,
			DefaultValue: attr.DefaultValue,
			Options:      attr.Options,
			SortOrder:    attr.SortOrder,
			Status:       attr.Status,
			CreatedAt:    attr.CreatedAt,
			UpdatedAt:    attr.UpdatedAt,
		}
	}
	res.Total = total

	return res, nil
}

// Create 创建自定义属性
func (c *ControllerV1) Create(ctx context.Context, req *v1.CustomAttrCreateReq) (res *v1.CustomAttrCreateRes, err error) {
	res = &v1.CustomAttrCreateRes{}

	// 插入数据
	result, err := g.DB().Model("custom_attr").Data(g.Map{
		"attr_name":     req.AttrName,
		"attr_type":     req.AttrType,
		"is_required":   req.IsRequired,
		"default_value": req.DefaultValue,
		"options":       req.Options,
		"sort_order":    req.SortOrder,
		"status":        1,
	}).Insert()
	if err != nil {
		return nil, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}

	res.Id = uint(id)
	return res, nil
}

// Update 更新自定义属性
func (c *ControllerV1) Update(ctx context.Context, req *v1.CustomAttrUpdateReq) (res *v1.CustomAttrUpdateRes, err error) {
	res = &v1.CustomAttrUpdateRes{}

	count, err := g.DB().Model("custom_attr").
		Where("id", req.Id).
		Where("status", 1).
		Count()
	if err != nil {
		return nil, err
	}
	if count == 0 {
		return nil, gerror.New("属性不存在")
	}

	_, err = g.DB().Model("custom_attr").
		Where("id", req.Id).
		Data(g.Map{
			"attr_name":     req.AttrName,
			"attr_type":     req.AttrType,
			"is_required":   req.IsRequired,
			"default_value": req.DefaultValue,
			"options":       req.Options,
			"sort_order":    req.SortOrder,
		}).
		Update()
	if err != nil {
		return nil, err
	}

	return res, nil
}

// Delete 删除自定义属性
func (c *ControllerV1) Delete(ctx context.Context, req *v1.CustomAttrDeleteReq) (res *v1.CustomAttrDeleteRes, err error) {
	res = &v1.CustomAttrDeleteRes{}

	_, err = g.DB().Model("custom_attr").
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
