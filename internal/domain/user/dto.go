package user

import "time"

// 这个文件负责定义各类请求等

// RegisterRequest 注册请求
type RegisterRequest struct {
	Username string `json:"user_name" binding:"required,min=1,max=50"`
	Password string `json:"password" binding:"required,min=6,max=16"`
	Gender   string `json:"gender" binding:"required,oneof=男 女"`
	Email    string `json:"email" binding:"required,max=50"`
	Phone    string `json:"phone" binding:"required,max=11"`
}

// LoginRequest 登录请求
type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6,max=16"`
}

// LoginResponse 登录成功响应结构体
type LoginResponse struct {
	AccessToken string       `json:"access_token"`
	TokenType   string       `json:"token_type"`
	ExpiresIn   int64        `json:"expires_in"`
	User        UserResponse `json:"user"`
}

// UserResponse 返回哪些信息给用户和获取用户id
type UserResponse struct {
	ID        uint      `json:"id"`
	UserName  string    `json:"user_name"`
	Email     string    `json:"email"`
	CreatedAT time.Time `json:"create_at"`
}

// UpdateProfilrRequest 更新信息请求
type UpdateProfilrRequest struct {
	// 使用指针便于查看是否发出了请求
	Username *string `json:"user_name" binding:"omitempty,max=50"`
	Email    *string `json:"email" binding:"omitempty,max=50"`
	Phone    *string `json:"phone" binding:"omitempty,max=50"`
	Gender   *string `json:"gender" binding:"omitempty"`
}

// 将查询结果转换成返回结果
func toUserResponse(u *User) *UserResponse {
	return &UserResponse{
		ID:        u.ID,
		UserName:  u.Username,
		Email:     u.Email,
		CreatedAT: u.CreatedAt,
	}
}
