package auth

import (
	"context"
	"sync"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

// tokenStore 存储 token 到用户ID的映射
var tokenStore = &sync.Map{}

// SetToken 存储token和用户ID的映射
func SetToken(token string, userId uint) {
	tokenStore.Store(token, userId)
}

// GetUserIdByToken 根据token获取用户ID
func GetUserIdByToken(token string) (uint, bool) {
	if val, ok := tokenStore.Load(token); ok {
		if userId, ok := val.(uint); ok {
			return userId, true
		}
	}
	return 0, false
}

// RemoveToken 删除token
func RemoveToken(token string) {
	tokenStore.Delete(token)
}

// GetCurrentUserId 从context中获取当前登录用户ID
func GetCurrentUserId(ctx context.Context) uint {
	// 从HTTP请求头获取token
	r := ghttp.RequestFromCtx(ctx)
	if r == nil {
		g.Log().Info(ctx, "GetCurrentUserId: request is nil")
		return 0
	}

	token := r.Header.Get("Admin-Token")
	if token == "" {
		g.Log().Info(ctx, "GetCurrentUserId: Admin-Token header is empty")
		return 0
	}

	userId, ok := GetUserIdByToken(token)
	if !ok {
		g.Log().Infof(ctx, "GetCurrentUserId: token not found in store, token=%s", token)
	} else {
		g.Log().Infof(ctx, "GetCurrentUserId: found userId=%d for token=%s", userId, token)
	}
	return userId
}

// UserInfo 当前用户信息
type UserInfo struct {
	UserId   uint
	UserType int
}

// GetCurrentUserInfo 从context中获取当前登录用户信息（ID和类型）
func GetCurrentUserInfo(ctx context.Context) *UserInfo {
	userId := GetCurrentUserId(ctx)
	if userId == 0 {
		return &UserInfo{UserId: 0, UserType: 0}
	}

	// 从数据库查询用户类型
	var user struct {
		UserType int `json:"user_type"`
	}
	err := g.DB().Model("user").Where("id", userId).Scan(&user)
	if err != nil {
		g.Log().Warningf(ctx, "GetCurrentUserInfo: failed to query user_type for userId=%d, err=%v", userId, err)
		return &UserInfo{UserId: userId, UserType: 0}
	}

	return &UserInfo{UserId: userId, UserType: user.UserType}
}
