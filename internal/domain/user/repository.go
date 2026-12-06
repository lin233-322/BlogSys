package user

import (
	"errors"
	"log/slog"

	"gorm.io/gorm"
)

// Repository Repository结构体
type Repository struct {
	*gorm.DB
}

// NewRepository 构造函数，创建repository
func NewRepository(db *gorm.DB) *Repository {
	return &Repository{DB: db}
}

// 实现各个方法

// Create 创建用户
func (r *Repository) Create(user *User) error {
	return r.DB.Create(user).Error
}

// FindByEmail 根据邮箱查找用户
func (r *Repository) FindByEmail(email string) (*User, error) {
	// 定义返回结构体
	var user User
	// 查找
	if err := r.DB.Debug().Where("email = ?", email).First(&user).Error; err != nil {
		slog.Error("FindByEmail failed", "err", err)
		return nil, err
	}

	return &user, nil
}

// FindByUsername 根据用户名查找用户
func (r *Repository) FindByUsername(username string) (*User, error) {
	// 定义返回结构体
	var user User
	// 查找
	if err := r.DB.Debug().Where("username = ?", username).First(&user).Error; err != nil {
		slog.Error("FindByPhone failed", "err", err)
		return nil, err
	}

	return &user, nil
}

// UpdateProfile 更新用户信息
func (r *Repository) UpdateProfile(
	id uint,
	username string,
	email string,
	phone string,
	gender string,

) error {
	// 用map更新用户信息

	updates := make(map[string]any)
	if username != "" {
		updates["username"] = username
	}
	if email != "" {
		updates["email"] = email
	}
	if phone != "" {
		updates["phone"] = phone
	}
	if gender != "" {
		updates["gender"] = gender
	}
	// 如果什么都没传，那么直接返回
	if len(updates) == 0 {
		return nil
	}
	// 只更新传入的内容
	result := r.DB.Model(&User{}).Where("id = ?", id).Updates(updates)

	if result.Error != nil {
		slog.Error("update message failed", "err:", result.Error)
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errors.New("updateprofile failed")
	}
	return nil
}

// GetRole 获取用户信息
func (r *Repository) GetRole(id uint) (role string, err error) {
	var user User
	err = r.DB.Debug().Where("id = ?", id).First(&user).Error
	if err != nil {
		return "", err
	}
	return user.Role, nil

}

// 删除用户
func (r *Repository) Delete(id uint) error {
	return r.DB.Delete(&User{}, id).Error
}
