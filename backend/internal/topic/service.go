package topic

import (
	"errors"
	"fmt"
	"test/internal/entities"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// CreateTopic 创建话题
func (s *Service) CreateTopic(req *CreateTopicRequest, creatorID uint) (*entities.Topic, error) {
	// 检查话题名称是否已存在
	exists, err := s.repo.ExistsByName(req.Name)
	if err != nil {
		return nil, fmt.Errorf("检查话题名称失败: %w", err)
	}
	if exists {
		return nil, errors.New("话题名称已存在")
	}

	topic := &entities.Topic{
		Name:        req.Name,
		Description: req.Description,
		CreatorID:   creatorID,
	}

	if err := s.repo.Create(topic); err != nil {
		return nil, fmt.Errorf("创建话题失败: %w", err)
	}

	// 重新加载包含创建者信息的话题
	return s.repo.GetByID(topic.ID)
}

// GetTopic 获取话题
func (s *Service) GetTopic(id uint) (*entities.Topic, error) {
	topic, err := s.repo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("获取话题失败: %w", err)
	}
	return topic, nil
}

// GetAllTopics 获取所有话题
func (s *Service) GetAllTopics() ([]entities.Topic, error) {
	topics, err := s.repo.GetAll()
	if err != nil {
		return nil, fmt.Errorf("获取话题列表失败: %w", err)
	}
	return topics, nil
}

// UpdateTopic 更新话题
func (s *Service) UpdateTopic(id uint, req *UpdateTopicRequest) (*entities.Topic, error) {
	topic, err := s.repo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("话题不存在: %w", err)
	}

	// 如果更新名称，检查是否重复
	if req.Name != "" && req.Name != topic.Name {
		exists, err := s.repo.ExistsByName(req.Name)
		if err != nil {
			return nil, fmt.Errorf("检查话题名称失败: %w", err)
		}
		if exists {
			return nil, errors.New("话题名称已存在")
		}
		topic.Name = req.Name
	}

	if req.Description != "" {
		topic.Description = req.Description
	}

	if err := s.repo.Update(topic); err != nil {
		return nil, fmt.Errorf("更新话题失败: %w", err)
	}

	return topic, nil
}

// DeleteTopic 删除话题
func (s *Service) DeleteTopic(id uint) error {
	_, err := s.repo.GetByID(id)
	if err != nil {
		return fmt.Errorf("话题不存在: %w", err)
	}

	if err := s.repo.Delete(id); err != nil {
		return fmt.Errorf("删除话题失败: %w", err)
	}

	return nil
}

// GetTopicWithPosts 获取话题及其帖子
func (s *Service) GetTopicWithPosts(id uint) (*entities.Topic, error) {
	topic, err := s.repo.GetWithPosts(id)
	if err != nil {
		return nil, fmt.Errorf("获取话题详情失败: %w", err)
	}
	return topic, nil
}

// GetTopicsCount 获取话题总数
func (s *Service) GetTopicsCount() (int64, error) {
	count, err := s.repo.Count()
	if err != nil {
		return 0, fmt.Errorf("获取话题总数失败: %w", err)
	}
	return count, nil
}