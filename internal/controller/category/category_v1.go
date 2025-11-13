package category

import (
	"context"
	"fmt"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"

	"demo/api/category/v1"
)

// List 获取分类列表
func (c *ControllerV1) List(ctx context.Context, req *v1.CategoryListReq) (res *v1.CategoryListRes, err error) {
	res = &v1.CategoryListRes{}

	// 计算分页参数
	offset := (req.Page - 1) * req.Size

	// 查询列表
	var categories []struct {
		Id        uint   `json:"id"`
		Name      string `json:"name"`
		Status    int    `json:"status"`
		CreatedAt string `json:"created_at"`
		UpdatedAt string `json:"updated_at"`
	}

	err = g.DB().Model("category").
		Where("status", 1).
		OrderDesc("id").
		Limit(offset, req.Size).
		Scan(&categories)
	if err != nil {
		return nil, err
	}

	// 查询总数
	total, err := g.DB().Model("category").Where("status", 1).Count()
	if err != nil {
		return nil, err
	}

	// 转换数据
	res.List = make([]v1.CategoryItem, len(categories))
	for i, cat := range categories {
		res.List[i] = v1.CategoryItem{
			Id:        cat.Id,
			Name:      cat.Name,
			Status:    cat.Status,
			CreatedAt: cat.CreatedAt,
			UpdatedAt: cat.UpdatedAt,
		}
	}
	res.Total = total

	return res, nil
}

// Detail 获取分类详情
func (c *ControllerV1) Detail(ctx context.Context, req *v1.CategoryDetailReq) (res *v1.CategoryDetailRes, err error) {
	res = &v1.CategoryDetailRes{}

	var category struct {
		Id        uint   `json:"id"`
		Name      string `json:"name"`
		Status    int    `json:"status"`
		CreatedAt string `json:"created_at"`
		UpdatedAt string `json:"updated_at"`
	}

	err = g.DB().Model("category").
		Where("id", req.Id).
		Where("status", 1).
		Scan(&category)
	if err != nil {
		return nil, err
	}

	if category.Id == 0 {
		return nil, gerror.New("分类不存在")
	}

	res.CategoryItem = v1.CategoryItem{
		Id:        category.Id,
		Name:      category.Name,
		Status:    category.Status,
		CreatedAt: category.CreatedAt,
		UpdatedAt: category.UpdatedAt,
	}

	return res, nil
}

// Create 创建分类
func (c *ControllerV1) Create(ctx context.Context, req *v1.CategoryCreateReq) (res *v1.CategoryCreateRes, err error) {
	res = &v1.CategoryCreateRes{}

	// 检查名称是否已存在
	count, err := g.DB().Model("category").
		Where("name", req.Name).
		Where("status", 1).
		Count()
	if err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, gerror.New("分类名称已存在")
	}

	// 插入数据
	result, err := g.DB().Model("category").Data(g.Map{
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

// Update 更新分类
func (c *ControllerV1) Update(ctx context.Context, req *v1.CategoryUpdateReq) (res *v1.CategoryUpdateRes, err error) {
	res = &v1.CategoryUpdateRes{}

	// 检查分类是否存在
	count, err := g.DB().Model("category").
		Where("id", req.Id).
		Where("status", 1).
		Count()
	if err != nil {
		return nil, err
	}
	if count == 0 {
		return nil, gerror.New("分类不存在")
	}

	// 检查名称是否已被其他分类使用
	count, err = g.DB().Model("category").
		Where("name", req.Name).
		Where("id <>", req.Id).
		Where("status", 1).
		Count()
	if err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, gerror.New("分类名称已存在")
	}

	// 更新数据
	_, err = g.DB().Model("category").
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

// Delete 删除分类（软删除）
func (c *ControllerV1) Delete(ctx context.Context, req *v1.CategoryDeleteReq) (res *v1.CategoryDeleteRes, err error) {
	res = &v1.CategoryDeleteRes{}

	// 检查是否有产品使用该分类
	productCount, err := g.DB().Model("product").
		Where("category_id", req.Id).
		Where("status", 1).
		Count()
	if err != nil {
		return nil, err
	}
	if productCount > 0 {
		return nil, gerror.New(fmt.Sprintf("该分类下有 %d 个产品正在使用，无法删除", productCount))
	}

	// 软删除
	_, err = g.DB().Model("category").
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
