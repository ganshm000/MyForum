package entities

import (
	"time"

	"gorm.io/gorm"
)

// User 用户实体 - 纯数据结构
type User struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	Username  string         `gorm:"uniqueIndex;size:50;not null" json:"username"`
	Email     string         `gorm:"uniqueIndex;size:100;not null" json:"email"`
	Password  string         `gorm:"not null" json:"-"`
	IsAdmin   bool           `gorm:"default:false" json:"is_admin"`
	Avatar    string         `gorm:"size:255" json:"avatar"`
	Bio       string         `gorm:"size:500" json:"bio"`
	UpVotes   int            `gorm:"default:0" json:"up_votes"`
	DownVotes int            `gorm:"default:0" json:"down_votes"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	// 关联 - 使用entities包中的其他实体
	Posts []Post `gorm:"foreignKey:OwnerID" json:"posts,omitempty"`
}

// TableName 指定表名
func (User) TableName() string {
	return "users"
}

// BeforeCreate 创建前的钩子
func (u *User) BeforeCreate(tx *gorm.DB) error {
	return nil
}

// BeforeUpdate 更新前的钩子
func (u *User) BeforeUpdate(tx *gorm.DB) error {
	return nil
}