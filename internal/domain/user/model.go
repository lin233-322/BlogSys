package user

import (
	"time"

	"gorm.io/gorm"
)

/*	用户表设计
users表
id                      bigint          用户唯一标识，用户查找用户              主键自增
password                varchar          登陆密码                                非空,非明文
username               varchar          用户名                                  非空，唯一
gender                  varchar          性别                                    限定男/女
role                    varchar          身份                                   非空，默认user
email                   varchar          邮箱                                   非空，唯一
phone                   varchar          电话                                    非空
status                  varchaer        账号状态                                封禁/停用/正常
last_login_at              timestamp        上次登录时间
register_at           timestamp        注册时间
create_at
update_at
*/

type User struct {
	gorm.Model        //id 创建/改/删的时间
	Username   string `gorm:"size:50;not null;uniqueIndex" json:"user_name"`
	Password   string `gorm:"size:255;not null;" json:"-"`
	Gender     string `gorm:"size:10;check:gender IN ('男','女')" json:"gender"`
	Role       string `gorm:"size:20;check role IN ('用户','管理员');default:'用户' " json:"role"`
	Email      string `gorm:"size:50;not null;uniqueIndex" json:"email"`
	Phone      string `gorm:"size:50;not null;" json:"phone"`
	Status     int    `gorm:"not null;default:1"`
	LastlogAt  time.Time
}
