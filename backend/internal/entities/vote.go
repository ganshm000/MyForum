package entities

import (
	"time"

	"gorm.io/gorm"
)

// Vote 投票实体 - 纯数据结构
type Vote struct {
	ID         uint           `gorm:"primarykey" json:"id"`
	VoterID    uint           `gorm:"not null;index" json:"voter_id"`
	TargetID   uint           `gorm:"not null;index" json:"target_id"`
	TargetType string         `gorm:"not null;size:20" json:"target_type"` // "post", "user", "reply"
	VoteType   string         `gorm:"not null;size:10" json:"vote_type"`   // "up", "down"
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"`
	
	// 关联 - 使用entities包中的其他实体
	Voter User `gorm:"foreignKey:VoterID" json:"voter,omitempty"`
	
	// 多态关联 - 兼容openGauss的方式
	// 注意：在查询时需要根据TargetType手动关联对应的表
	// TargetPost *Post  `gorm:"-" json:"target_post,omitempty"`
	// TargetUser *User  `gorm:"-" json:"target_user,omitempty"`  
	// TargetReply *Reply `gorm:"-" json:"target_reply,omitempty"`
}

// TableName 指定表名
func (Vote) TableName() string {
	return "votes"
}

// BeforeCreate 创建前的钩子
func (v *Vote) BeforeCreate(tx *gorm.DB) error {
	return nil
}

// BeforeUpdate 更新前的钩子
func (v *Vote) BeforeUpdate(tx *gorm.DB) error {
	return nil
}