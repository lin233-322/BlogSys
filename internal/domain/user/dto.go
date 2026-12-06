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
	AccessToken string       `json:"access_token" binding:"required"`
	TokenType   string       `json:"token_type" binding:"required"`
	ExpiresIn   int64        `json:"expires_in" binding:"required"`
	User        UserResponse `json:"user"`
}

// UserResponse 返回哪些信息给用户
type UserResponse struct {
	ID        uint      `json:"id"`
	UserName  string    `json:"user_name"`
	Email     string    `json:"email"`
	CreatedAT time.Time `json:"create_at"`
}

// UpdateRequest 更新信息请求
type UpdateRequest struct {
	ID       uint   `json:"id" binding:"required"`
	Username string `json:"user_name"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	Gender   string `json:"gender"`
}

type UpdateResponse struct {
	ID       uint   `json:"id"`
	Username string `json:"user_name"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	Gender   string `json:"gender"`
}
