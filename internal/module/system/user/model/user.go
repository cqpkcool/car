package model

import (
	"mbs/internal/database"
	"time"

	"gorm.io/gorm"
)

// User 用户模型
type User struct {
	ID        uint      `json:"id" gorm:"column:id;primaryKey;comment:用户ID"`
	TenantID  uint      `json:"tenant_id" gorm:"column:tenant_id;not null;comment:租户ID"`
	Username  string    `json:"username" gorm:"column:username;uniqueIndex;not null;comment:用户名"`
	Password  string    `json:"-" gorm:"column:password;not null;comment:密码"` // json:"-" 表示不序列化该字段
	RealName  string    `json:"real_name" gorm:"column:real_name;comment:真实姓名"`
	Email     string    `json:"email" gorm:"column:email;comment:邮箱"`
	Mobile    string    `json:"mobile" gorm:"column:mobile;comment:手机号"`
	Status    int       `json:"status" gorm:"column:status;default:1;comment:状态(0:禁用,1:启用)"`
	DiskQuota int64     `json:"disk_quota" gorm:"column:disk_quota;default:1073741824;comment:磁盘配额(字节)，默认1GB"`
	CreatedAt time.Time `json:"create_time" gorm:"column:create_time;autoCreateTime;comment:创建时间"`
	UpdatedAt time.Time `json:"update_time" gorm:"column:update_time;autoUpdateTime;comment:更新时间"`
	RoleIDs   []uint    `json:"role_ids" gorm:"-"` // 用于存储用户角色ID，不映射到数据库
}

// UserQuery 用户查询参数
type UserQuery struct {
	Username string `form:"username" json:"username"`
	RealName string `form:"realname" json:"realname"`
	Mobile   string `form:"mobile" json:"mobile"`
	Status   *int   `form:"status" json:"status"`
	Page     int    `form:"page,default=1" json:"page"`
	PageSize int    `form:"page_size,default=10" json:"page_size"`
}

// UserCreate 创建用户参数
type UserCreate struct {
	Username  string `json:"username" binding:"required"`
	Password  string `json:"password" binding:"required"`
	RealName  string `json:"real_name"`
	Email     string `json:"email"`
	Mobile    string `json:"mobile"`
	Status    int    `json:"status"`
	DiskQuota int64  `json:"disk_quota"` // 磁盘配额(字节)
	RoleIDs   []uint `json:"role_ids"`
}

// UserUpdate 用户更新结构体
type UserUpdate struct {
	ID        uint   `json:"id" binding:"required"`
	RealName  string `json:"real_name"`
	Email     string `json:"email"`
	Mobile    string `json:"mobile"`
	Status    int    `json:"status"`
	DiskQuota int64  `json:"disk_quota"` // 磁盘配额(字节)
	RoleIDs   []uint `json:"role_ids"`
}

// UserRole 用户角色关系模型
type UserRole struct {
	ID     uint `json:"id" gorm:"primaryKey"`
	UserID uint `json:"user_id" gorm:"not null"`
	RoleID uint `json:"role_id" gorm:"not null"`
}

// TableName 指定表名
func (User) TableName() string {
	return "sys_user"
}

// TableName 设置UserRole表名
func (UserRole) TableName() string {
	return "sys_user_role"
}

// GetUserByUsername 根据用户名获取用户信息
func GetUserByUsername(username string) (*User, error) {
	var user User
	result := database.GetDB().Where("username = ?", username).First(&user)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, result.Error
	}
	return &user, nil
}

// GetUserById 根据ID获取用户信息
func GetUserById(id uint) (*User, error) {
	var user User
	result := database.GetDB().First(&user, id)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, result.Error
	}
	return &user, nil
}
