// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package order

import (
	"context"

	"demo/api/order/v1"
)

type IOrderV1 interface {
	List(ctx context.Context, req *v1.OrderListReq) (res *v1.OrderListRes, err error)
	Detail(ctx context.Context, req *v1.OrderDetailReq) (res *v1.OrderDetailRes, err error)
	Create(ctx context.Context, req *v1.OrderCreateReq) (res *v1.OrderCreateRes, err error)
	Update(ctx context.Context, req *v1.OrderUpdateReq) (res *v1.OrderUpdateRes, err error)
	Abandon(ctx context.Context, req *v1.OrderAbandonReq) (res *v1.OrderAbandonRes, err error)
}
