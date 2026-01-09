package entities

import (
	"time"

	"gorm.io/gorm"
)

// Post 帖子实体 - 纯数据结构
type Post struct {
	ID         uint           `gorm:"primarykey" json:"id"`
	Title      string         `gorm:"not null;size:1024" json:"title"`
	Content    string         `gorm:"size:1024;not null" json:"content"`
	OwnerID    uint           `gorm:"not null;index" json:"owner_id"`
	TopicID    uint           `gorm:"index" json:"topic_id"`
	ReplyCount int            `gorm:"default:0" json:"reply_count"`
	UpVotes    int            `gorm:"default:0" json:"up_votes"`
	DownVotes  int            `gorm:"default:0" json:"down_votes"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"`
	
	// 关联 - 使用entities包中的实体
	Author  User   `gorm:"foreignKey:OwnerID" json:"author,omitempty"`
	Topic   Topic  `gorm:"foreignKey:TopicID" json:"topic,omitempty"`
	Replies []Reply `gorm:"foreignKey:PostID" json:"replies,omitempty"`
}

// TableName 指定表名
func (Post) TableName() string {
	return "posts"
}

// BeforeCreate 创建前的钩子
func (p *Post) BeforeCreate(tx *gorm.DB) error {
	return nil
}

// BeforeUpdate 更新前的钩子
func (p *Post) BeforeUpdate(tx *gorm.DB) error {
	return nil
}