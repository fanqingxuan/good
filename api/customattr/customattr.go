// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package customattr

import (
	"context"

	"demo/api/customattr/v1"
)

type ICustomAttrV1 interface {
	List(ctx context.Context, req *v1.CustomAttrListReq) (res *v1.CustomAttrListRes, err error)
	Create(ctx context.Context, req *v1.CustomAttrCreateReq) (res *v1.CustomAttrCreateRes, err error)
	Update(ctx context.Context, req *v1.CustomAttrUpdateReq) (res *v1.CustomAttrUpdateRes, err error)
	Delete(ctx context.Context, req *v1.CustomAttrDeleteReq) (res *v1.CustomAttrDeleteRes, err error)
}
