package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

// 获取设备类型列表（含关联的产品选项）
type DeviceTypeListReq struct {
	g.Meta `path:"/calculator/device-type/list" tags:"Calculator" method:"get" summary:"获取设备类型列表"`
}

type DeviceTypeListRes struct {
	List []DeviceTypeItem `json:"list"`
}

type DeviceTypeItem struct {
	Id       uint                `json:"id"`
	TypeCode string              `json:"typeCode"`
	TypeName string              `json:"typeName"`
	SpecCode string              `json:"specCode"`
	SpecName string              `json:"specName"`
	Sort     int                 `json:"sort"`
	Products []DeviceProductItem `json:"products"`
}

type DeviceProductItem struct {
	Id           uint    `json:"id"`
	ProductId    uint    `json:"productId"`
	ProductName  string  `json:"productName"`
	ProductCode  string  `json:"productCode"`
	Spec         string  `json:"spec"`
	TaxPrice     float64 `json:"taxPrice"`
	InstallPrice float64 `json:"installPrice"`
	TaxRate      float64 `json:"taxRate"`
	UnitName     string  `json:"unitName"`
	IsDefault    int     `json:"isDefault"`
}

// 添加设备产品映射
type DeviceProductAddReq struct {
	g.Meta       `path:"/calculator/device-product/add" tags:"Calculator" method:"post" summary:"添加设备产品映射"`
	DeviceTypeId uint `json:"deviceTypeId" v:"required" dc:"设备类型ID"`
	ProductId    uint `json:"productId" v:"required" dc:"产品ID"`
	IsDefault    int  `json:"isDefault" dc:"是否默认选项"`
}

type DeviceProductAddRes struct {
	Id uint `json:"id"`
}

// 删除设备产品映射
type DeviceProductDeleteReq struct {
	g.Meta `path:"/calculator/device-product/delete" tags:"Calculator" method:"post" summary:"删除设备产品映射"`
	Id     uint `json:"id" v:"required" dc:"映射记录ID"`
}

type DeviceProductDeleteRes struct{}

// 设置默认产品
type DeviceProductSetDefaultReq struct {
	g.Meta `path:"/calculator/device-product/set-default" tags:"Calculator" method:"post" summary:"设置默认产品"`
	Id     uint `json:"id" v:"required" dc:"映射记录ID"`
}

type DeviceProductSetDefaultRes struct{}
