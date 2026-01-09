package topic

import (
	"test/internal/entities"
	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

// Create 创建话题
func (r *Repository) Create(topic *entities.Topic) error {
	return r.db.Create(topic).Error
}

// GetByID 根据ID获取话题
func (r *Repository) GetByID(id uint) (*entities.Topic, error) {
	var topic entities.Topic
	err := r.db.Preload("Creator").First(&topic, id).Error
	if err != nil {
		return nil, err
	}
	return &topic, nil
}

// GetAll 获取所有话题
func (r *Repository) GetAll() ([]entities.Topic, error) {
	var topics []entities.Topic
	err := r.db.Preload("Creator").Preload("Posts").Find(&topics).Error
	return topics, err
}

// Update 更新话题
func (r *Repository) Update(topic *entities.Topic) error {
	return r.db.Save(topic).Error
}

// Delete 删除话题
func (r *Repository) Delete(id uint) error {
	return r.db.Delete(&entities.Topic{}, id).Error
}

// GetByName 根据名称获取话题
func (r *Repository) GetByName(name string) (*entities.Topic, error) {
	var topic entities.Topic
	err := r.db.Where("name = ?", name).First(&topic).Error
	if err != nil {
		return nil, err
	}
	return &topic, nil
}

// ExistsByName 检查话题名称是否存在
func (r *Repository) ExistsByName(name string) (bool, error) {
	var count int64
	err := r.db.Model(&entities.Topic{}).Where("name = ?", name).Count(&count).Error
	return count > 0, err
}

// GetWithPosts 获取话题及其帖子
func (r *Repository) GetWithPosts(id uint) (*entities.Topic, error) {
	var topic entities.Topic
	err := r.db.Preload("Creator").Preload("Posts.Author").First(&topic, id).Error
	if err != nil {
		return nil, err
	}
	return &topic, nil
}

// Count 统计话题总数
func (r *Repository) Count() (int64, error) {
	var count int64
	err := r.db.Model(&entities.Topic{}).Count(&count).Error
	return count, err
}