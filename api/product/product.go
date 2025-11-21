// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package product

import (
	"context"

	"demo/api/product/v1"
)

type IProductV1 interface {
	List(ctx context.Context, req *v1.ProductListReq) (res *v1.ProductListRes, err error)
	Detail(ctx context.Context, req *v1.ProductDetailReq) (res *v1.ProductDetailRes, err error)
	Create(ctx context.Context, req *v1.ProductCreateReq) (res *v1.ProductCreateRes, err error)
	Update(ctx context.Context, req *v1.ProductUpdateReq) (res *v1.ProductUpdateRes, err error)
	Delete(ctx context.Context, req *v1.ProductDeleteReq) (res *v1.ProductDeleteRes, err error)
	ImportTemplate(ctx context.Context, req *v1.ProductImportTemplateReq) (res *v1.ProductImportTemplateRes, err error)
	Import(ctx context.Context, req *v1.ProductImportReq) (res *v1.ProductImportRes, err error)
}
