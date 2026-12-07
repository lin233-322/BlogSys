package user

import (
	"gorm.io/gorm"
)

var ()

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
		return nil, err
	}

	return &user, nil
}

// FindByID 根据id查找用户
func (r *Repository) FindByID(id uint) (*User, error) {
	// 定义返回结构体
	var user User
	// 查找
	if err := r.DB.Debug().Where("id = ?", id).First(&user).Error; err != nil {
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
		return nil, err
	}

	return &user, nil
}

// UpdateProfile 更新用户信息
func (r *Repository) UpdateProfile(
	id uint,
	updates map[string]any, // 用map更新用户信息

) error {
	// 如果什么都没传，那么直接返回
	if len(updates) == 0 {
		return nil
	}
	// 只更新传入的内容
	result := r.DB.Model(&User{}).Where("id = ?", id).Updates(updates)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// 删除用户
func (r *Repository) Delete(id uint) error {
	return r.DB.Delete(&User{}, id).Error
}
