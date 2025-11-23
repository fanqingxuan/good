package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

// 产品列表请求
type ProductListReq struct {
	g.Meta       `path:"/product/list" tags:"Product" method:"get" summary:"产品列表"`
	Page         int    `json:"page" v:"required|min:1" dc:"页码"`
	Size         int    `json:"size" v:"required|min:1|max:100" dc:"每页数量"`
	Keyword      string `json:"keyword" dc:"搜索关键字(名称/首字母/编号)"`
	Status       int    `json:"status" dc:"状态"`
	ForSelection int    `json:"forSelection" dc:"是否用于选择(1=是,用于报价单等选择场景,显示所有产品)"`
}

type ProductListRes struct {
	List  []ProductItem `json:"list"`
	Total int           `json:"total"`
}

type ProductItem struct {
	Id           uint    `json:"id"`
	Name         string  `json:"name"`
	Pinyin       string  `json:"pinyin"`
	Code         string  `json:"code"`
	UnitId       uint    `json:"unitId"`
	UnitName     string  `json:"unitName"`
	Spec         string  `json:"spec"`
	Status       int     `json:"status"`
	TaxPrice     float64 `json:"taxPrice"`
	TaxRate      float64 `json:"taxRate"`
	InstallPrice float64 `json:"installPrice"`
	WorkHours    float64 `json:"workHours"`
	IsSystem     int     `json:"isSystem"`
	CreatedAt    string  `json:"createdAt"`
	UpdatedAt    string  `json:"updatedAt"`
}

// 产品详情请求
type ProductDetailReq struct {
	g.Meta `path:"/product/detail" tags:"Product" method:"get" summary:"产品详情"`
	Id     uint `json:"id" v:"required" dc:"产品ID"`
}

type ProductDetailRes struct {
	ProductItem
	CustomAttrs []ProductCustomAttr `json:"customAttrs"`
}

type ProductCustomAttr struct {
	AttrId    uint   `json:"attrId"`
	AttrName  string `json:"attrName"`
	AttrType  string `json:"attrType"`
	AttrValue string `json:"attrValue"`
}

// 创建产品请求
type ProductCreateReq struct {
	g.Meta       `path:"/product/create" tags:"Product" method:"post" summary:"创建产品"`
	Name         string                       `json:"name" v:"required|length:1,200" dc:"产品名称"`
	Code         string                       `json:"code" dc:"产品编号"`
	UnitId       uint                         `json:"unitId" dc:"单位ID"`
	Spec         string                       `json:"spec" dc:"规格"`
	TaxPrice     float64                      `json:"taxPrice" dc:"含税价格"`
	TaxRate      float64                      `json:"taxRate" dc:"税点"`
	InstallPrice float64                      `json:"installPrice" dc:"安装单价"`
	WorkHours    float64                      `json:"workHours" v:"min:0" dc:"工时"`
	IsSystem     int                          `json:"isSystem" dc:"是否系统内置"`
	CustomAttrs  []ProductCustomAttrValueItem `json:"customAttrs" dc:"自定义属性"`
}

type ProductCustomAttrValueItem struct {
	AttrId    uint   `json:"attrId" v:"required"`
	AttrValue string `json:"attrValue"`
}

type ProductCreateRes struct {
	Id uint `json:"id"`
}

// 更新产品请求
type ProductUpdateReq struct {
	g.Meta       `path:"/product/update" tags:"Product" method:"post" summary:"更新产品"`
	Id           uint                         `json:"id" v:"required" dc:"产品ID"`
	Name         string                       `json:"name" v:"required|length:1,200" dc:"产品名称"`
	Code         string                       `json:"code" dc:"产品编号"`
	UnitId       uint                         `json:"unitId" dc:"单位ID"`
	Spec         string                       `json:"spec" dc:"规格"`
	TaxPrice     float64                      `json:"taxPrice" dc:"含税价格"`
	TaxRate      float64                      `json:"taxRate" dc:"税点"`
	InstallPrice float64                      `json:"installPrice" dc:"安装单价"`
	WorkHours    float64                      `json:"workHours" v:"min:0" dc:"工时"`
	IsSystem     int                          `json:"isSystem" dc:"是否系统内置"`
	CustomAttrs  []ProductCustomAttrValueItem `json:"customAttrs" dc:"自定义属性"`
}

type ProductUpdateRes struct {
}

// 删除产品请求
type ProductDeleteReq struct {
	g.Meta `path:"/product/delete" tags:"Product" method:"post" summary:"删除产品"`
	Id     uint `json:"id" v:"required" dc:"产品ID"`
}

type ProductDeleteRes struct {
}

// 下载导入模板请求
type ProductImportTemplateReq struct {
	g.Meta `path:"/product/import-template" tags:"Product" method:"get" summary:"下载产品导入模板"`
}

type ProductImportTemplateRes struct {
}

// 导入产品请求
type ProductImportReq struct {
	g.Meta `path:"/product/import" tags:"Product" method:"post" summary:"导入产品" mime:"multipart/form-data"`
}

type ProductImportRes struct {
	SuccessCount int      `json:"successCount" dc:"成功数量"`
	FailCount    int      `json:"failCount" dc:"失败数量"`
	Errors       []string `json:"errors" dc:"错误信息列表"`
}
