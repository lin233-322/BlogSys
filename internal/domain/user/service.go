package user

import (
	"blogsys/internal/auth"
	"errors"
	"log/slog"
	"strings"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// 业务层，业务逻辑操作

// 定义错误
var (
	ErrUsernameTaken      = errors.New("username already exists")
	ErrEmailTaken         = errors.New("email already exists")
	ErrInvalidInput       = errors.New("invalid registration input")
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrUserNotFound       = errors.New("user not found")
	ErrNoUpdates          = errors.New("no fields to update")
)

// Service Service结构体
type Service struct {
	repo         *Repository
	tokenManager *auth.Manager
}

// 构造函数，创建Service结构体
func NewService(
	repo *Repository,
	tokenManager *auth.Manager,
) *Service {
	return &Service{
		repo:         repo,
		tokenManager: tokenManager,
	}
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
	result := toUserResponse(&newUser)
	// 返回结果
	return result, nil
}

// Login 登录业务
func (s *Service) Login(req LoginRequest) (*LoginResponse, error) {
	// 参数清洗
	email := strings.ToLower(strings.TrimSpace(req.Email))

	// 查找是否有该用户
	user, err := s.repo.FindByEmail(email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}

	// 密码匹配
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password))
	if err != nil {
		return nil, ErrInvalidCredentials
	}

	// 生成jwt
	accessToken, err := s.tokenManager.GenerateToken(uint64(user.ID))
	if err != nil {
		return nil, err
	}

	// 构造用户响应
	userResponse := *toUserResponse(user)
	// 构造登录响应
	result := &LoginResponse{
		AccessToken: accessToken,
		TokenType:   "Bearer",
		ExpiresIn:   int64(s.tokenManager.TTL().Seconds()),
		User:        userResponse,
	}

	// 返回结果
	return result, nil
}

// GetProfile 获取用户信息
func (s *Service) GetProfile(uid uint64) (*UserResponse, error) {
	// 根据id查询用户
	user, err := s.repo.FindByID(uint(uid))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	// 将查询结果转换成userresponse
	result := toUserResponse(user)

	return result, nil
}

// UpdateProfile 更新用户信息
func (s *Service) UpdateProfile(
	uid uint64,
	req UpdateProfilrRequest,
) (*UserResponse, error) {
	// 查询当前用户id
	currentUser, err := s.repo.FindByID(uint(uid))

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	// 创建更新字段集合
	updates := make(map[string]any)

	// 处理用户名
	if req.Username != nil {
		username := strings.TrimSpace(*req.Username)
		if len([]rune(username)) > 50 {
			return nil, ErrInvalidInput
		}

		// 用户名变化时检查重复
		if username != currentUser.Username {
			_, err := s.repo.FindByUsername(username)
			if err == nil {
				return nil, ErrUsernameTaken
			}
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, err
			}
			updates["username"] = username
		}

	}
	// 处理邮箱
	if req.Email != nil {
		email := strings.ToLower(
			strings.TrimSpace(*req.Email),
		)

		if email == "" || len(email) > 50 {
			return nil, ErrInvalidInput
		}

		// 邮箱名发生变化时
		if email != currentUser.Email {
			_, err := s.repo.FindByEmail(email)
			if err == nil {
				return nil, ErrEmailTaken
			}
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, err
			}

			updates["email"] = email
		}

	}
	// 处理phone和gender
	if req.Gender != nil {
		if currentUser.Gender != *req.Gender {
			updates["gender"] = *req.Gender
		}
	}
	if req.Phone != nil {

		if currentUser.Phone != *req.Phone {
			updates["phone"] = *req.Phone
		}
	}
	// 判断是否提供了修改字段
	if req.Email == nil && req.Gender == nil && req.Phone == nil && req.Username == nil {
		return nil, ErrNoUpdates
	}

	// 提供了字段，但是内容没有变化
	if len(updates) == 0 {
		return toUserResponse(currentUser), nil
	}

	// 执行更新
	if err := s.repo.UpdateProfile(uint(uid), updates); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	// 查询更新之后的用户信息并返回
	return s.GetProfile(uid)

}
