package admin

import (
	"fmt"
	"log"
	"test/internal/entities"

	"gorm.io/gorm"
)

type Service interface {
	SyncPostStats() error
}

type adminService struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) Service {
	return &adminService{db: db}
}

// SyncPostStats 同步所有帖子的统计数据
func (s *adminService) SyncPostStats() error {
	const batchSize = 100
	var totalPosts int64
	var offset int = 0
	var updatedCount int = 0

	// 获取帖子总数
	if err := s.db.Model(&entities.Post{}).Count(&totalPosts).Error; err != nil {
		return fmt.Errorf("获取帖子总数失败: %w", err)
	}

	log.Printf("开始同步帖子统计数据，共 %d 个帖子", totalPosts)

	// 分批处理
	for offset < int(totalPosts) {
		var posts []entities.Post

		// 获取一批帖子
		if err := s.db.Order("id asc").Limit(batchSize).Offset(offset).Find(&posts).Error; err != nil {
			return fmt.Errorf("获取帖子失败: %w", err)
		}

		// 处理这一批数据
		for _, post := range posts {
			// 统计投票数
			var upVotes, downVotes int64
			s.db.Model(&entities.Vote{}).
				Where("target_id = ? AND target_type = ? AND vote_type = ?",
					post.ID, entities.TargetTypePost, entities.VoteTypeUp).
				Count(&upVotes)
			s.db.Model(&entities.Vote{}).
				Where("target_id = ? AND target_type = ? AND vote_type = ?",
					post.ID, entities.TargetTypePost, entities.VoteTypeDown).
				Count(&downVotes)

			// 统计回复数
			var replyCount int64
			s.db.Model(&entities.Reply{}).
				Where("post_id = ?", post.ID).
				Count(&replyCount)

			// 检查是否需要更新
			if post.UpVotes != int(upVotes) ||
				post.DownVotes != int(downVotes) ||
				post.ReplyCount != int(replyCount) {

				// 更新帖子统计
				if err := s.db.Model(&post).Updates(map[string]interface{}{
					"up_votes":    upVotes,
					"down_votes":  downVotes,
					"reply_count": replyCount,
				}).Error; err != nil {
					log.Printf("更新帖子 %d 统计失败: %v", post.ID, err)
					continue
				}

				updatedCount++
				log.Printf("帖子 %d 统计已更新: up=%d, down=%d, replies=%d",
					post.ID, upVotes, downVotes, replyCount)
			}
		}

		offset += batchSize
		log.Printf("已处理 %d/%d 个帖子", offset, totalPosts)
	}

	log.Printf("数据同步完成，共更新 %d 个帖子", updatedCount)
	return nil
}