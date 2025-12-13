// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package calculator

import (
	"context"

	"demo/api/calculator/v1"
)

type ICalculatorV1 interface {
	DeviceTypeList(ctx context.Context, req *v1.DeviceTypeListReq) (res *v1.DeviceTypeListRes, err error)
	DeviceProductAdd(ctx context.Context, req *v1.DeviceProductAddReq) (res *v1.DeviceProductAddRes, err error)
	DeviceProductDelete(ctx context.Context, req *v1.DeviceProductDeleteReq) (res *v1.DeviceProductDeleteRes, err error)
	DeviceProductSetDefault(ctx context.Context, req *v1.DeviceProductSetDefaultReq) (res *v1.DeviceProductSetDefaultRes, err error)
}
