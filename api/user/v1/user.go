package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

// 用户登录请求
type UserLoginReq struct {
	g.Meta   `path:"/user/login" tags:"User" method:"post" summary:"用户登录"`
	Username string `json:"username" v:"required|length:1,50" dc:"用户名"`
	Password string `json:"password" v:"required|length:1,100" dc:"密码"`
}

type UserLoginRes struct {
	Token    string   `json:"token"`
	UserInfo UserInfo `json:"userInfo"`
}

type UserInfo struct {
	Id       uint   `json:"id"`
	Username string `json:"username"`
	UserType int    `json:"userType"`
	RealName string `json:"realName"`
	Phone    string `json:"phone"`
	Status   int    `json:"status"`
}

// 用户列表请求
type UserListReq struct {
	g.Meta   `path:"/user/list" tags:"User" method:"get" summary:"用户列表"`
	Page     int    `json:"page" v:"required|min:1" dc:"页码"`
	Size     int    `json:"size" v:"required|min:1|max:100" dc:"每页数量"`
	Keyword  string `json:"keyword" dc:"搜索关键字"`
	Status   int    `json:"status" dc:"状态"`
}

type UserListRes struct {
	List  []UserItem `json:"list"`
	Total int        `json:"total"`
}

type UserItem struct {
	Id             uint   `json:"id"`
	Username       string `json:"username"`
	UserType       int    `json:"userType"`
	RealName       string `json:"realName"`
	Phone          string `json:"phone"`
	Status         int    `json:"status"`
	ApprovalStatus int    `json:"approvalStatus"`
	CreatedAt      string `json:"createdAt"`
	UpdatedAt      string `json:"updatedAt"`
}

// 创建用户请求
type UserCreateReq struct {
	g.Meta          `path:"/user/create" tags:"User" method:"post" summary:"创建用户"`
	Username        string `json:"username" v:"required|length:1,50" dc:"用户名"`
	Password        string `json:"password" v:"required|length:6,100" dc:"密码"`
	ConfirmPassword string `json:"confirmPassword" v:"required|same:Password" dc:"确认密码"`
	UserType        int    `json:"userType" v:"required|in:1,2,3,4" dc:"用户类型：1=超级管理员，2=普通管理员，3=普通用户，4=供应商"`
	RealName        string `json:"realName" v:"required|length:1,100" dc:"真实姓名"`
	Phone           string `json:"phone" v:"length:11,11" dc:"手机号"`
}

type UserCreateRes struct {
	Id uint `json:"id"`
}

// 更新用户请求
type UserUpdateReq struct {
	g.Meta   `path:"/user/update" tags:"User" method:"post" summary:"更新用户"`
	Id       uint   `json:"id" v:"required" dc:"用户ID"`
	UserType int    `json:"userType" v:"required|in:1,2,3,4" dc:"用户类型：1=超级管理员，2=普通管理员，3=普通用户，4=供应商"`
	RealName string `json:"realName" v:"required|length:1,100" dc:"真实姓名"`
	Phone    string `json:"phone" v:"length:11,11" dc:"手机号"`
}

type UserUpdateRes struct {
}

// 修改密码请求
type UserChangePasswordReq struct {
	g.Meta      `path:"/user/change-password" tags:"User" method:"post" summary:"修改密码"`
	Id          uint   `json:"id" v:"required" dc:"用户ID"`
	NewPassword string `json:"newPassword" v:"required|length:6,100" dc:"新密码"`
}

type UserChangePasswordRes struct {
}

// 禁用/启用用户请求
type UserToggleStatusReq struct {
	g.Meta `path:"/user/toggle-status" tags:"User" method:"post" summary:"禁用/启用用户"`
	Id     uint `json:"id" v:"required" dc:"用户ID"`
	Status int  `json:"status" v:"required|in:0,1" dc:"状态"`
}

type UserToggleStatusRes struct {
}

// 用户注册请求
type UserRegisterReq struct {
	g.Meta          `path:"/user/register" tags:"User" method:"post" summary:"用户注册"`
	Username        string `json:"username" v:"required|length:1,50" dc:"用户名"`
	Password        string `json:"password" v:"required|length:6,100" dc:"密码"`
	ConfirmPassword string `json:"confirmPassword" v:"required|same:Password" dc:"确认密码"`
	UserType        int    `json:"userType" v:"required|in:3,4" dc:"用户类型：3=普通用户，4=供应商"`
	RealName        string `json:"realName" v:"required|length:1,100" dc:"真实姓名"`
	Phone           string `json:"phone" v:"required|length:11,11" dc:"手机号"`
}

type UserRegisterRes struct {
	Message string `json:"message"`
}

// 审批用户请求
type UserApproveReq struct {
	g.Meta `path:"/user/approve" tags:"User" method:"post" summary:"审批用户"`
	Id     uint `json:"id" v:"required" dc:"用户ID"`
}

type UserApproveRes struct {
}
