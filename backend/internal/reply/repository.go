package reply

import (
	"test/internal/entities"

	"gorm.io/gorm"
)

type Repository interface {
	Create(reply *entities.Reply) error
	FindByID(id uint) (*entities.Reply, error)
	FindByPostID(postID uint) ([]*entities.Reply, error)
	FindByParentID(parentID uint) ([]*entities.Reply, error)
	Update(reply *entities.Reply) error
	Delete(id uint) error
	ExistsByID(id uint) bool
	GetPostRepliesWithNested(postID uint) ([]*entities.Reply, error)
}

type replyRepository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &replyRepository{db: db}
}

func (r *replyRepository) Create(reply *entities.Reply) error {
	return r.db.Create(reply).Error
}

func (r *replyRepository) FindByID(id uint) (*entities.Reply, error) {
	var reply entities.Reply
	err := r.db.Preload("Author").First(&reply, id).Error
	if err != nil {
		return nil, err
	}
	return &reply, nil
}

func (r *replyRepository) FindByPostID(postID uint) ([]*entities.Reply, error) {
	var replies []*entities.Reply
	err := r.db.Where("post_id = ? AND parent_id IS NULL", postID).
		Preload("Author").
		Order("created_at ASC").
		Find(&replies).Error
	return replies, err
}

func (r *replyRepository) FindByParentID(parentID uint) ([]*entities.Reply, error) {
	var replies []*entities.Reply
	err := r.db.Where("parent_id = ?", parentID).
		Preload("Author").
		Order("created_at ASC").
		Find(&replies).Error
	return replies, err
}

func (r *replyRepository) Update(reply *entities.Reply) error {
	return r.db.Save(reply).Error
}

func (r *replyRepository) Delete(id uint) error {
	return r.db.Delete(&entities.Reply{}, id).Error
}

func (r *replyRepository) ExistsByID(id uint) bool {
	var count int64
	r.db.Model(&entities.Reply{}).Where("id = ?", id).Count(&count)
	return count > 0
}

// GetPostRepliesWithNested 获取帖子的所有回复（包含嵌套结构）
func (r *replyRepository) GetPostRepliesWithNested(postID uint) ([]*entities.Reply, error) {
	var replies []*entities.Reply

	// 获取顶级回复
	err := r.db.Where("post_id = ? AND parent_id IS NULL", postID).
		Preload("Author").
		Order("created_at ASC").
		Find(&replies).Error
	if err != nil {
		return nil, err
	}
	// 递归加载嵌套回复
	for _, reply := range replies {
		r.loadNestedReplies(reply)
	}

	return replies, nil
}

// loadNestedReplies 递归加载嵌套回复
func (r *replyRepository) loadNestedReplies(parent *entities.Reply) error {
	var children []entities.Reply
	err := r.db.Where("parent_id = ?", parent.ID).
		Preload("Author").
		Order("created_at ASC").
		Find(&children).Error
	if err != nil {
		return err
	}

	parent.Replies = children
	for i := range children {
		r.loadNestedReplies(&children[i])
	}

	return nil
}
