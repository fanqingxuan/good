package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

// 分类列表请求
type CategoryListReq struct {
	g.Meta `path:"/category/list" tags:"Category" method:"get" summary:"分类列表"`
	Page   int `json:"page" v:"required|min:1" dc:"页码"`
	Size   int `json:"size" v:"required|min:1|max:100" dc:"每页数量"`
}

type CategoryListRes struct {
	List  []CategoryItem `json:"list"`
	Total int            `json:"total"`
}

type CategoryItem struct {
	Id        uint   `json:"id"`
	Name      string `json:"name"`
	Status    int    `json:"status"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

// 分类详情请求
type CategoryDetailReq struct {
	g.Meta `path:"/category/detail" tags:"Category" method:"get" summary:"分类详情"`
	Id     uint `json:"id" v:"required" dc:"分类ID"`
}

type CategoryDetailRes struct {
	CategoryItem
}

// 创建分类请求
type CategoryCreateReq struct {
	g.Meta `path:"/category/create" tags:"Category" method:"post" summary:"创建分类"`
	Name   string `json:"name" v:"required|length:1,100" dc:"分类名称"`
}

type CategoryCreateRes struct {
	Id uint `json:"id"`
}

// 更新分类请求
type CategoryUpdateReq struct {
	g.Meta `path:"/category/update" tags:"Category" method:"post" summary:"更新分类"`
	Id     uint   `json:"id" v:"required" dc:"分类ID"`
	Name   string `json:"name" v:"required|length:1,100" dc:"分类名称"`
}

type CategoryUpdateRes struct {
}

// 删除分类请求
type CategoryDeleteReq struct {
	g.Meta `path:"/category/delete" tags:"Category" method:"post" summary:"删除分类"`
	Id     uint `json:"id" v:"required" dc:"分类ID"`
}

type CategoryDeleteRes struct {
}
