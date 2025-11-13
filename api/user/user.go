// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package user

import (
	"context"

	"demo/api/user/v1"
)

type IUserV1 interface {
	Login(ctx context.Context, req *v1.UserLoginReq) (res *v1.UserLoginRes, err error)
	List(ctx context.Context, req *v1.UserListReq) (res *v1.UserListRes, err error)
	Create(ctx context.Context, req *v1.UserCreateReq) (res *v1.UserCreateRes, err error)
	Update(ctx context.Context, req *v1.UserUpdateReq) (res *v1.UserUpdateRes, err error)
	ChangePassword(ctx context.Context, req *v1.UserChangePasswordReq) (res *v1.UserChangePasswordRes, err error)
	ToggleStatus(ctx context.Context, req *v1.UserToggleStatusReq) (res *v1.UserToggleStatusRes, err error)
}
