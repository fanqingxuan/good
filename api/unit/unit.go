// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package unit

import (
	"context"

	"demo/api/unit/v1"
)

type IUnitV1 interface {
	List(ctx context.Context, req *v1.UnitListReq) (res *v1.UnitListRes, err error)
	Create(ctx context.Context, req *v1.UnitCreateReq) (res *v1.UnitCreateRes, err error)
	Update(ctx context.Context, req *v1.UnitUpdateReq) (res *v1.UnitUpdateRes, err error)
	Delete(ctx context.Context, req *v1.UnitDeleteReq) (res *v1.UnitDeleteRes, err error)
}
