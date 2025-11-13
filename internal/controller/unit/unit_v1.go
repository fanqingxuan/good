package unit

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"

	"demo/api/unit/v1"
)

// List 获取单位列表
func (c *ControllerV1) List(ctx context.Context, req *v1.UnitListReq) (res *v1.UnitListRes, err error) {
	res = &v1.UnitListRes{}

	offset := (req.Page - 1) * req.Size

	var units []struct {
		Id        uint   `json:"id"`
		Name      string `json:"name"`
		Status    int    `json:"status"`
		CreatedAt string `json:"created_at"`
		UpdatedAt string `json:"updated_at"`
	}

	err = g.DB().Model("unit").
		Where("status", 1).
		OrderDesc("id").
		Limit(offset, req.Size).
		Scan(&units)
	if err != nil {
		return nil, err
	}

	total, err := g.DB().Model("unit").Where("status", 1).Count()
	if err != nil {
		return nil, err
	}

	res.List = make([]v1.UnitItem, len(units))
	for i, u := range units {
		res.List[i] = v1.UnitItem{
			Id:        u.Id,
			Name:      u.Name,
			Status:    u.Status,
			CreatedAt: u.CreatedAt,
			UpdatedAt: u.UpdatedAt,
		}
	}
	res.Total = total

	return res, nil
}

// Create 创建单位
func (c *ControllerV1) Create(ctx context.Context, req *v1.UnitCreateReq) (res *v1.UnitCreateRes, err error) {
	res = &v1.UnitCreateRes{}

	count, err := g.DB().Model("unit").
		Where("name", req.Name).
		Where("status", 1).
		Count()
	if err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, gerror.New("单位名称已存在")
	}

	result, err := g.DB().Model("unit").Data(g.Map{
		"name":   req.Name,
		"status": 1,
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

// Update 更新单位
func (c *ControllerV1) Update(ctx context.Context, req *v1.UnitUpdateReq) (res *v1.UnitUpdateRes, err error) {
	res = &v1.UnitUpdateRes{}

	count, err := g.DB().Model("unit").
		Where("id", req.Id).
		Where("status", 1).
		Count()
	if err != nil {
		return nil, err
	}
	if count == 0 {
		return nil, gerror.New("单位不存在")
	}

	count, err = g.DB().Model("unit").
		Where("name", req.Name).
		Where("id <>", req.Id).
		Where("status", 1).
		Count()
	if err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, gerror.New("单位名称已存在")
	}

	_, err = g.DB().Model("unit").
		Where("id", req.Id).
		Data(g.Map{
			"name": req.Name,
		}).
		Update()
	if err != nil {
		return nil, err
	}

	return res, nil
}

// Delete 删除单位
func (c *ControllerV1) Delete(ctx context.Context, req *v1.UnitDeleteReq) (res *v1.UnitDeleteRes, err error) {
	res = &v1.UnitDeleteRes{}

	_, err = g.DB().Model("unit").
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
