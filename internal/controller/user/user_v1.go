package user

import (
	"context"

	"github.com/gogf/gf/v2/crypto/gmd5"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/guid"

	"demo/api/user/v1"
	"demo/internal/util/auth"
)

// Login 用户登录
func (c *ControllerV1) Login(ctx context.Context, req *v1.UserLoginReq) (res *v1.UserLoginRes, err error) {
	res = &v1.UserLoginRes{}

	var user struct {
		Id             uint   `json:"id"`
		Username       string `json:"username"`
		UserType       int    `json:"user_type"`
		Password       string `json:"password"`
		RealName       string `json:"real_name"`
		Phone          string `json:"phone"`
		Status         int    `json:"status"`
		ApprovalStatus int    `json:"approval_status"`
	}

	err = g.DB().Model("user").
		Where("username", req.Username).
		Scan(&user)
	if err != nil {
		return nil, err
	}

	if user.Id == 0 {
		return nil, gerror.New("用户名或密码错误")
	}

	if user.Status == 0 {
		return nil, gerror.New("用户已被禁用")
	}

	// 检查审批状态
	if user.ApprovalStatus == 0 {
		return nil, gerror.New("账号待审批，请等待管理员审核")
	}

	// 简化的密码验证（实际项目应使用 bcrypt）
	hashedPassword := gmd5.MustEncryptString(req.Password)
	if user.Password != hashedPassword {
		return nil, gerror.New("用户名或密码错误")
	}

	// 生成token（这里简化处理，实际应使用JWT）
	token := guid.S()

	// 存储token和用户ID的映射
	auth.SetToken(token, user.Id)
	g.Log().Infof(ctx, "Login success: stored token=%s for userId=%d, username=%s", token, user.Id, user.Username)

	res.Token = token
	res.UserInfo = v1.UserInfo{
		Id:       user.Id,
		Username: user.Username,
		UserType: user.UserType,
		RealName: user.RealName,
		Phone:    user.Phone,
		Status:   user.Status,
	}

	return res, nil
}

// List 获取用户列表
func (c *ControllerV1) List(ctx context.Context, req *v1.UserListReq) (res *v1.UserListRes, err error) {
	res = &v1.UserListRes{}

	offset := (req.Page - 1) * req.Size

	model := g.DB().Model("user")

	// 添加搜索条件
	if req.Keyword != "" {
		keyword := "%" + req.Keyword + "%"
		model = model.Where("username LIKE ? OR real_name LIKE ? OR phone LIKE ?", keyword, keyword, keyword)
	}
	// 默认不过滤 status，显示所有用户
	// 如果需要过滤，前端需要明确传递 status 参数

	// 查询列表
	var users []struct {
		Id             uint   `json:"id"`
		Username       string `json:"username"`
		UserType       int    `json:"user_type"`
		RealName       string `json:"real_name"`
		Phone          string `json:"phone"`
		Status         int    `json:"status"`
		ApprovalStatus int    `json:"approval_status"`
		CreatedAt      string `json:"created_at"`
		UpdatedAt      string `json:"updated_at"`
	}

	err = model.OrderDesc("id").Limit(offset, req.Size).Scan(&users)
	if err != nil {
		return nil, err
	}

	// 查询总数 - 重新构建查询以避免重用 model
	countModel := g.DB().Model("user")

	// 添加相同的搜索条件
	if req.Keyword != "" {
		keyword := "%" + req.Keyword + "%"
		countModel = countModel.Where("username LIKE ? OR real_name LIKE ? OR phone LIKE ?", keyword, keyword, keyword)
	}

	total, err := countModel.Count()
	if err != nil {
		return nil, err
	}

	res.List = make([]v1.UserItem, len(users))
	for i, user := range users {
		res.List[i] = v1.UserItem{
			Id:             user.Id,
			Username:       user.Username,
			UserType:       user.UserType,
			RealName:       user.RealName,
			Phone:          user.Phone,
			Status:         user.Status,
			ApprovalStatus: user.ApprovalStatus,
			CreatedAt:      user.CreatedAt,
			UpdatedAt:      user.UpdatedAt,
		}
	}
	res.Total = total

	return res, nil
}

// Create 创建用户
func (c *ControllerV1) Create(ctx context.Context, req *v1.UserCreateReq) (res *v1.UserCreateRes, err error) {
	res = &v1.UserCreateRes{}

	// 检查用户名是否已存在
	count, err := g.DB().Model("user").
		Where("username", req.Username).
		Count()
	if err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, gerror.New("用户名已存在")
	}

	// 密码加密（简化处理，实际应使用 bcrypt）
	hashedPassword := gmd5.MustEncryptString(req.Password)

	// 插入数据
	result, err := g.DB().Model("user").Data(g.Map{
		"username":  req.Username,
		"user_type": req.UserType,
		"password":  hashedPassword,
		"real_name": req.RealName,
		"phone":     req.Phone,
		"status":    1,
	}).Insert()
	if err != nil {
		return nil, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}

	res.Id = uint(id)
	return res, nil
}

// Update 更新用户
func (c *ControllerV1) Update(ctx context.Context, req *v1.UserUpdateReq) (res *v1.UserUpdateRes, err error) {
	res = &v1.UserUpdateRes{}

	// 检查用户是否存在
	count, err := g.DB().Model("user").
		Where("id", req.Id).
		Count()
	if err != nil {
		return nil, err
	}
	if count == 0 {
		return nil, gerror.New("用户不存在")
	}

	// 更新数据
	_, err = g.DB().Model("user").
		Where("id", req.Id).
		Data(g.Map{
			"user_type": req.UserType,
			"real_name": req.RealName,
			"phone":     req.Phone,
		}).
		Update()
	if err != nil {
		return nil, err
	}

	return res, nil
}

// ChangePassword 修改密码
func (c *ControllerV1) ChangePassword(ctx context.Context, req *v1.UserChangePasswordReq) (res *v1.UserChangePasswordRes, err error) {
	res = &v1.UserChangePasswordRes{}

	// 检查用户是否存在
	count, err := g.DB().Model("user").
		Where("id", req.Id).
		Count()
	if err != nil {
		return nil, err
	}
	if count == 0 {
		return nil, gerror.New("用户不存在")
	}

	// 密码加密
	hashedPassword := gmd5.MustEncryptString(req.NewPassword)

	// 更新密码
	_, err = g.DB().Model("user").
		Where("id", req.Id).
		Data(g.Map{
			"password": hashedPassword,
		}).
		Update()
	if err != nil {
		return nil, err
	}

	return res, nil
}

// ToggleStatus 禁用/启用用户
func (c *ControllerV1) ToggleStatus(ctx context.Context, req *v1.UserToggleStatusReq) (res *v1.UserToggleStatusRes, err error) {
	res = &v1.UserToggleStatusRes{}

	// 检查用户是否存在
	count, err := g.DB().Model("user").
		Where("id", req.Id).
		Count()
	if err != nil {
		return nil, err
	}
	if count == 0 {
		return nil, gerror.New("用户不存在")
	}

	// 更新状态
	_, err = g.DB().Model("user").
		Where("id", req.Id).
		Data(g.Map{
			"status": req.Status,
		}).
		Update()
	if err != nil {
		return nil, err
	}

	return res, nil
}

// Register 用户注册
func (c *ControllerV1) Register(ctx context.Context, req *v1.UserRegisterReq) (res *v1.UserRegisterRes, err error) {
	res = &v1.UserRegisterRes{}

	// 检查用户名是否已存在
	count, err := g.DB().Model("user").
		Where("username", req.Username).
		Count()
	if err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, gerror.New("用户名已存在")
	}

	// 检查手机号是否已存在
	if req.Phone != "" {
		count, err := g.DB().Model("user").
			Where("phone", req.Phone).
			Count()
		if err != nil {
			return nil, err
		}
		if count > 0 {
			return nil, gerror.New("手机号已被注册")
		}
	}

	// 密码加密（简化处理，实际应使用 bcrypt）
	hashedPassword := gmd5.MustEncryptString(req.Password)

	// 确定审批状态：普通用户直接通过，供应商需要审批
	approvalStatus := 1 // 默认已审批
	if req.UserType == 4 { // 供应商需要审批
		approvalStatus = 0
	}

	// 插入数据
	_, err = g.DB().Model("user").Data(g.Map{
		"username":        req.Username,
		"user_type":       req.UserType,
		"password":        hashedPassword,
		"real_name":       req.RealName,
		"phone":           req.Phone,
		"status":          1,
		"approval_status": approvalStatus,
	}).Insert()
	if err != nil {
		return nil, err
	}

	if req.UserType == 3 {
		res.Message = "注册成功，请登录"
	} else {
		res.Message = "注册成功，请等待管理员审批"
	}

	return res, nil
}

// Approve 审批用户
func (c *ControllerV1) Approve(ctx context.Context, req *v1.UserApproveReq) (res *v1.UserApproveRes, err error) {
	res = &v1.UserApproveRes{}

	// 检查用户是否存在
	count, err := g.DB().Model("user").
		Where("id", req.Id).
		Count()
	if err != nil {
		return nil, err
	}
	if count == 0 {
		return nil, gerror.New("用户不存在")
	}

	// 更新审批状态
	_, err = g.DB().Model("user").
		Where("id", req.Id).
		Data(g.Map{
			"approval_status": 1,
		}).
		Update()
	if err != nil {
		return nil, err
	}

	return res, nil
}
