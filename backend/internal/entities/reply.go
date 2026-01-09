package entities

import (
	"time"

	"gorm.io/gorm"
)

// Reply 回复实体 - 纯数据结构
type Reply struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	Content   string         `gorm:"not null;size:1000" json:"content"`
	PostID    uint           `gorm:"not null;index" json:"post_id"`
	AuthorID  uint           `gorm:"not null;index" json:"author_id"`
	ParentID  *uint          `gorm:"index" json:"parent_id"` // 支持嵌套回复
	UpVotes   int            `gorm:"default:0" json:"up_votes"`
	DownVotes int            `gorm:"default:0" json:"down_votes"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
	
	// 关联 - 使用entities包中的其他实体
	Author User  `gorm:"foreignKey:AuthorID" json:"author,omitempty"`
	Post   Post  `gorm:"foreignKey:PostID" json:"post,omitempty"`
	Parent *Reply `gorm:"foreignKey:ParentID" json:"parent,omitempty"`
	Replies []Reply `gorm:"foreignKey:ParentID" json:"replies,omitempty"`
}

// TableName 指定表名
func (Reply) TableName() string {
	return "replies"
}

// BeforeCreate 创建前的钩子
func (r *Reply) BeforeCreate(tx *gorm.DB) error {
	return nil
}

// BeforeUpdate 更新前的钩子
func (r *Reply) BeforeUpdate(tx *gorm.DB) error {
	return nil
}