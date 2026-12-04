package user

import (
	"errors"
	"log/slog"
	"strings"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// 业务层，业务逻辑操作

// 定义错误
var (
	ErrUsernameTaken = errors.New("username already exists")
	ErrEmailTaken    = errors.New("email already exists")
	ErrInvalidInput  = errors.New("invalid registration input")
)

// Service Service结构体
type Service struct {
	repo *Repository
}

// 构造函数，创建Service结构体
func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// Register 注册业务
func (s *Service) Register(req RegisterRequest) (*UserResponse, error) {
	//对参数进行清理
	username := strings.TrimSpace(req.Username)
	email := strings.ToLower(strings.TrimSpace(req.Email))
	phone := strings.TrimSpace(req.Phone)

	// 参数检验
	if len(username) < 1 || len(username) > 50 ||
		len(req.Password) < 6 || len(req.Password) > 16 ||
		len(email) == 0 || len(phone) == 0 || len(phone) > 11 {
		return nil, ErrInvalidInput
	}

	// 检查用户名是否存在
	_, err := s.repo.FindByUsername(username)
	if err == nil { // 因为这里在注册，能查到才是异常

		return nil, ErrUsernameTaken
	}
	// 其他错误
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	// 检查邮箱是否存在
	_, err = s.repo.FindByEmail(email)
	if err == nil {

		return nil, ErrEmailTaken
	}

	// 查询失败，分为没找到和数据库连接断开
	// 下面的分支判断是否是断开
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	// 密码hash
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	// 赋值给user
	if err != nil {
		slog.Error("password hash failed", "error:", err)
		return nil, err
	}
	// 创建用户
	newUser := User{
		Username: username,
		Password: string(passwordHash),
		Email:    email,
		Phone:    phone,
		Gender:   req.Gender,
	}
	if err := s.repo.Create(&newUser); err != nil {
		slog.Error("register failed", "error:", err)
		return nil, err
	}
	// 转换成响应结果
	result := &UserResponse{
		ID:        newUser.ID,
		UserName:  newUser.Username,
		Email:     newUser.Email,
		CreatedAT: newUser.CreatedAt,
	}
	// 返回结果
	return result, nil
}
