package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

// 分类自定义属性列表请求
type CustomAttrListReq struct {
	g.Meta     `path:"/custom-attr/list" tags:"CustomAttr" method:"get" summary:"自定义属性列表"`
	Page       int  `json:"page" v:"required|min:1" dc:"页码"`
	Size       int  `json:"size" v:"required|min:1|max:100" dc:"每页数量"`
	CategoryId uint `json:"categoryId" dc:"分类ID(可选)"`
}

type CustomAttrListRes struct {
	List  []CustomAttrItem `json:"list"`
	Total int              `json:"total"`
}

type CustomAttrItem struct {
	Id           uint   `json:"id"`
	CategoryId   uint   `json:"categoryId"`
	CategoryName string `json:"categoryName"`
	AttrName     string `json:"attrName"`
	AttrType     string `json:"attrType"`
	IsRequired   int    `json:"isRequired"`
	DefaultValue string `json:"defaultValue"`
	Options      string `json:"options"`
	SortOrder    int    `json:"sortOrder"`
	Status       int    `json:"status"`
	CreatedAt    string `json:"createdAt"`
	UpdatedAt    string `json:"updatedAt"`
}

// 创建自定义属性请求
type CustomAttrCreateReq struct {
	g.Meta       `path:"/custom-attr/create" tags:"CustomAttr" method:"post" summary:"创建自定义属性"`
	CategoryId   uint   `json:"categoryId" v:"required" dc:"分类ID"`
	AttrName     string `json:"attrName" v:"required|length:1,100" dc:"属性名称"`
	AttrType     string `json:"attrType" v:"required|in:text,textarea,radio,select,date,time,datetime,number" dc:"属性类型"`
	IsRequired   int    `json:"isRequired" dc:"是否必填"`
	DefaultValue string `json:"defaultValue" dc:"默认值"`
	Options      string `json:"options" dc:"选项值(使用|分隔)"`
	SortOrder    int    `json:"sortOrder" dc:"排序"`
}

type CustomAttrCreateRes struct {
	Id uint `json:"id"`
}

// 更新自定义属性请求
type CustomAttrUpdateReq struct {
	g.Meta       `path:"/custom-attr/update" tags:"CustomAttr" method:"post" summary:"更新自定义属性"`
	Id           uint   `json:"id" v:"required" dc:"属性ID"`
	AttrName     string `json:"attrName" v:"required|length:1,100" dc:"属性名称"`
	AttrType     string `json:"attrType" v:"required|in:text,textarea,radio,select,date,time,datetime,number" dc:"属性类型"`
	IsRequired   int    `json:"isRequired" dc:"是否必填"`
	DefaultValue string `json:"defaultValue" dc:"默认值"`
	Options      string `json:"options" dc:"选项值(使用|分隔)"`
	SortOrder    int    `json:"sortOrder" dc:"排序"`
}

type CustomAttrUpdateRes struct {
}

// 删除自定义属性请求
type CustomAttrDeleteReq struct {
	g.Meta `path:"/custom-attr/delete" tags:"CustomAttr" method:"post" summary:"删除自定义属性"`
	Id     uint `json:"id" v:"required" dc:"属性ID"`
}

type CustomAttrDeleteRes struct {
}
