package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

// 单位列表请求
type UnitListReq struct {
	g.Meta `path:"/unit/list" tags:"Unit" method:"get" summary:"单位列表"`
	Page   int `json:"page" v:"required|min:1" dc:"页码"`
	Size   int `json:"size" v:"required|min:1|max:100" dc:"每页数量"`
}

type UnitListRes struct {
	List  []UnitItem `json:"list"`
	Total int        `json:"total"`
}

type UnitItem struct {
	Id        uint   `json:"id"`
	Name      string `json:"name"`
	Status    int    `json:"status"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

// 创建单位请求
type UnitCreateReq struct {
	g.Meta `path:"/unit/create" tags:"Unit" method:"post" summary:"创建单位"`
	Name   string `json:"name" v:"required|length:1,50" dc:"单位名称"`
}

type UnitCreateRes struct {
	Id uint `json:"id"`
}

// 更新单位请求
type UnitUpdateReq struct {
	g.Meta `path:"/unit/update" tags:"Unit" method:"post" summary:"更新单位"`
	Id     uint   `json:"id" v:"required" dc:"单位ID"`
	Name   string `json:"name" v:"required|length:1,50" dc:"单位名称"`
}

type UnitUpdateRes struct {
}

// 删除单位请求
type UnitDeleteReq struct {
	g.Meta `path:"/unit/delete" tags:"Unit" method:"post" summary:"删除单位"`
	Id     uint `json:"id" v:"required" dc:"单位ID"`
}

type UnitDeleteRes struct {
}
