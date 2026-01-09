package post

import (
	"test/internal/entities"

	"gorm.io/gorm"
)

type Repository interface {
	Create(p *entities.Post) error
	FindByID(id uint) (*entities.Post, error)
	ListByOwner(ownerID uint, limit, offset int) ([]*entities.Post, error)
	Update(p *entities.Post) error
	Delete(p *entities.Post) error
	ListPosts(req *PostListRequest) ([]*entities.Post, int64, error)
	ListByTopic(topicID uint, page, size int, sortBy string) ([]*entities.Post, int64, error)
	UserExistsByID(id uint) bool
	ExistsByID(id uint) bool
}

type postRepository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &postRepository{db: db}
}

func (r *postRepository) Create(p *entities.Post) error {
	return r.db.Create(p).Error
}

func (r *postRepository) FindByID(id uint) (*entities.Post, error) {
	var p entities.Post
	if err := r.db.Preload("Author").Preload("Topic").First(&p, id).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *postRepository) ListByOwner(ownerID uint, limit, offset int) ([]*entities.Post, error) {
	var posts []*entities.Post
	q := r.db.Model(&entities.Post{}).Where("owner_id = ?", ownerID).Order("created_at desc")
	if limit > 0 {
		q = q.Limit(limit)
	}
	if offset > 0 {
		q = q.Offset(offset)
	}
	if err := q.Find(&posts).Error; err != nil {
		return nil, err
	}
	return posts, nil
}

func (r *postRepository) Update(p *entities.Post) error {
	return r.db.Model(&entities.Post{}).Where("id = ?", p.ID).Updates(map[string]interface{}{
		"title":       p.Title,
		"content":     p.Content,
		"up_votes":    p.UpVotes,
		"down_votes":  p.DownVotes,
		"reply_count": p.ReplyCount,
	}).Error
}

func (r *postRepository) Delete(p *entities.Post) error {
	return r.db.Delete(p).Error
}

func (r *postRepository) ListPosts(req *PostListRequest) ([]*entities.Post, int64, error) {
	var posts []*entities.Post
	var total int64

	query := r.db.Model(&entities.Post{}).Preload("Author").Preload("Topic")

	// 添加筛选条件
	if req.TopicID > 0 {
		query = query.Where("topic_id = ?", req.TopicID)
	}
	if req.AuthorID > 0 {
		query = query.Where("owner_id = ?", req.AuthorID)
	}

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 添加排序
	switch req.SortBy {
	case "hot":
		query = query.Order("(up_votes + down_votes + reply_count) desc")
	default:
		query = query.Order("created_at desc")
	}

	// 添加分页
	offset := (req.Page - 1) * req.PageSize
	if err := query.Limit(req.PageSize).Offset(offset).Find(&posts).Error; err != nil {
		return nil, 0, err
	}

	return posts, total, nil
}

func (r *postRepository) ListByTopic(topicID uint, page, size int, sortBy string) ([]*entities.Post, int64, error) {
	var posts []*entities.Post
	var total int64

	query := r.db.Model(&entities.Post{}).Where("topic_id = ?", topicID).Preload("Author").Preload("Topic")

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 添加排序
	switch sortBy {
	case "hot":
		query = query.Order("(up_votes - down_votes) desc")
	default:
		query = query.Order("created_at desc")
	}

	// 添加分页
	offset := (page - 1) * size
	if err := query.Limit(size).Offset(offset).Find(&posts).Error; err != nil {
		return nil, 0, err
	}

	return posts, total, nil
}

func (r *postRepository) UserExistsByID(ID uint) bool {
	var count int64
	r.db.Model(&entities.User{}).Where("ID = ?", ID).Count(&count)
	return count > 0
}

func (r *postRepository) ExistsByID(ID uint) bool {
	var count int64
	r.db.Model(&entities.Post{}).Where("ID = ?", ID).Count(&count)
	return count > 0
}
