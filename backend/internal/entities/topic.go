package entities

import (
	"time"

	"gorm.io/gorm"
)

// Topic 话题实体 - 纯数据结构
type Topic struct {
	ID          uint           `gorm:"primarykey" json:"id"`
	Name        string         `gorm:"uniqueIndex;size:100;not null" json:"name"`
	Description string         `gorm:"size:500" json:"description"`
	CreatorID   uint           `gorm:"not null" json:"creator_id"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
	
	// 关联 - 使用entities包中的其他实体
	Creator User   `gorm:"foreignKey:CreatorID" json:"creator,omitempty"`
	Posts  []Post `gorm:"foreignKey:TopicID" json:"posts,omitempty"`
}

// TableName 指定表名
func (Topic) TableName() string {
	return "topics"
}

// BeforeCreate 创建前的钩子
func (t *Topic) BeforeCreate(tx *gorm.DB) error {
	return nil
}

// BeforeUpdate 更新前的钩子
func (t *Topic) BeforeUpdate(tx *gorm.DB) error {
	return nil
}