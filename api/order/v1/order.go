package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

// 报价单列表请求
type OrderListReq struct {
	g.Meta      `path:"/order/list" tags:"Order" method:"get" summary:"报价单列表"`
	Page        int    `json:"page" v:"required|min:1" dc:"页码"`
	Size        int    `json:"size" v:"required|min:1|max:100" dc:"每页数量"`
	OrderNo     string `json:"orderNo" dc:"单号"`
	Keyword     string `json:"keyword" dc:"工程名称搜索关键字"`
	StartTime   string `json:"startTime" dc:"开始时间"`
	EndTime     string `json:"endTime" dc:"结束时间"`
	Status      int    `json:"status" d:"-1" dc:"状态：-1全部，0废弃，1待审批，2已审批"`
}

type OrderListRes struct {
	List  []OrderItem `json:"list"`
	Total int         `json:"total"`
}

type OrderItem struct {
	Id              uint    `json:"id"`
	OrderNo         string  `json:"orderNo"`
	ProjectName     string  `json:"projectName"`
	ProjectCode     string  `json:"projectCode"`
	Status          int     `json:"status"`
	Remark          string  `json:"remark"`
	CreatedBy       uint    `json:"createdBy"`
	CreatedByName   string  `json:"createdByName"`
	CreatedAt       string  `json:"createdAt"`
	UpdatedAt       string  `json:"updatedAt"`
	ApprovedBy      uint    `json:"approvedBy"`
	ApprovedByName  string  `json:"approvedByName"`
	ApprovedAt      string  `json:"approvedAt"`
	AbandonedBy     uint    `json:"abandonedBy"`
	AbandonedByName string  `json:"abandonedByName"`
	AbandonedAt     string  `json:"abandonedAt"`
	TotalWorkHours  float64 `json:"totalWorkHours"`
	TotalAmount     float64 `json:"totalAmount"`
}

// 报价单详情请求
type OrderDetailReq struct {
	g.Meta `path:"/order/detail" tags:"Order" method:"get" summary:"报价单详情"`
	Id     uint `json:"id" v:"required" dc:"报价单ID"`
}

type OrderDetailRes struct {
	OrderItem
	Items []OrderItemDetail `json:"items"`
}

type OrderItemDetail struct {
	Id             uint    `json:"id"`
	ProductId      uint    `json:"productId"`
	ProductName    string  `json:"productName"`
	ProductCode    string  `json:"productCode"`
	Pinyin         string  `json:"pinyin"`
	Spec           string  `json:"spec"`
	UnitPrice      float64 `json:"unitPrice"`
	InstallPrice   float64 `json:"installPrice"`
	TaxRate        float64 `json:"taxRate"`
	Quantity       float64 `json:"quantity"`
	WorkHours      float64 `json:"workHours"`
	WorkHoursTotal float64 `json:"workHoursTotal"`
}

// 创建报价单请求
type OrderCreateReq struct {
	g.Meta      `path:"/order/create" tags:"Order" method:"post" summary:"创建报价单"`
	ProjectName string               `json:"projectName" v:"required" dc:"工程名称"`
	ProjectCode string               `json:"projectCode" dc:"工程编号"`
	Remark      string               `json:"remark" dc:"备注"`
	Items       []OrderItemCreateReq `json:"items" v:"required" dc:"报价单项"`
}

type OrderItemCreateReq struct {
	ProductId uint    `json:"productId" v:"required" dc:"产品ID"`
	Quantity  float64 `json:"quantity" v:"required|min:0.01" dc:"数量"`
}

type OrderCreateRes struct {
	Id      uint   `json:"id"`
	OrderNo string `json:"orderNo"`
}

// 更新报价单请求
type OrderUpdateReq struct {
	g.Meta      `path:"/order/update" tags:"Order" method:"post" summary:"更新报价单"`
	Id          uint                 `json:"id" v:"required" dc:"报价单ID"`
	ProjectName string               `json:"projectName" v:"required" dc:"工程名称"`
	ProjectCode string               `json:"projectCode" dc:"工程编号"`
	Remark      string               `json:"remark" dc:"备注"`
	Items       []OrderItemCreateReq `json:"items" v:"required" dc:"报价单项"`
}

type OrderUpdateRes struct {
}

// 废弃报价单请求
type OrderAbandonReq struct {
	g.Meta `path:"/order/abandon" tags:"Order" method:"post" summary:"废弃报价单"`
	Id     uint `json:"id" v:"required" dc:"报价单ID"`
}

type OrderAbandonRes struct {
}

// 导出报价单明细请求
type OrderExportReq struct {
	g.Meta `path:"/order/export" tags:"Order" method:"get" summary:"导出报价单明细"`
	Id     uint `json:"id" v:"required" dc:"报价单ID"`
}

type OrderExportRes struct {
}

// 导出报价单明细为PDF请求
type OrderExportPdfReq struct {
	g.Meta `path:"/order/export-pdf" tags:"Order" method:"get" summary:"导出报价单明细为PDF"`
	Id     uint `json:"id" v:"required" dc:"报价单ID"`
}

type OrderExportPdfRes struct {
}

// 审批报价单请求
type OrderApproveReq struct {
	g.Meta `path:"/order/approve" tags:"Order" method:"post" summary:"审批报价单"`
	Id     uint `json:"id" v:"required" dc:"报价单ID"`
}

type OrderApproveRes struct {
}
