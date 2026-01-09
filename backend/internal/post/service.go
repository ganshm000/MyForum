package post

import (
	"errors"
	"test/internal/entities"
)

type Service interface {
	GetByID(id uint) (*entities.Post, error)
	ListByOwner(ownerID uint, page, size int) ([]*entities.Post, error)
	CreatePost(req *CreatePostRequest, ownerID uint) (*entities.Post, error)
	UpdatePost(id uint, req *UpdatePostRequest) (*entities.Post, error)
	DeletePost(id uint) error
	ListPosts(req *PostListRequest) ([]*entities.Post, int64, error)
	ListByTopic(topicID uint, page, size int, sortBy string) ([]*entities.Post, int64, error)
	UserExistsByID(id uint) bool
}

type postService struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &postService{repo: repo}
}

func (s *postService) GetByID(id uint) (*entities.Post, error) {
	p, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	return p, nil
}

func (s *postService) ListByOwner(ownerID uint, page, size int) ([]*entities.Post, error) {
	if page < 1 {
		page = 1
	}
	if size <= 0 {
		size = 20
	}
	if size > 100 {
		size = 100
	}
	offset := (page - 1) * size
	posts, err := s.repo.ListByOwner(ownerID, size, offset)
	if err != nil {
		return nil, errors.New("无法获取帖子")
	}
	return posts, nil
}

func (s *postService) CreatePost(req *CreatePostRequest, ownerID uint) (*entities.Post, error) {
	post := &entities.Post{
		Title:   req.Title,
		Content: req.Content,
		OwnerID: ownerID,
		TopicID: req.TopicID,
	}
	
	if err := s.repo.Create(post); err != nil {
		return nil, errors.New("创建帖子失败")
	}
	
	// 重新加载包含关联信息的帖子
	return s.repo.FindByID(post.ID)
}

func (s *postService) UpdatePost(id uint, req *UpdatePostRequest) (*entities.Post, error) {
	post, err := s.repo.FindByID(id)
	if err != nil {
		return nil, errors.New("帖子不存在")
	}
	
	if req.Title != "" {
		post.Title = req.Title
	}
	if req.Content != "" {
		post.Content = req.Content
	}
	
	if err := s.repo.Update(post); err != nil {
		return nil, errors.New("更新帖子失败")
	}
	
	return post, nil
}

func (s *postService) DeletePost(id uint) error {
	post, err := s.repo.FindByID(id)
	if err != nil {
		return errors.New("帖子不存在")
	}
	
	return s.repo.Delete(post)
}

func (s *postService) ListPosts(req *PostListRequest) ([]*entities.Post, int64, error) {
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 10
	}
	if req.PageSize > 100 {
		req.PageSize = 100
	}
	
	posts, total, err := s.repo.ListPosts(req)
	if err != nil {
		return nil, 0, errors.New("获取帖子列表失败")
	}
	
	return posts, total, nil
}

func (s *postService) ListByTopic(topicID uint, page, size int, sortBy string) ([]*entities.Post, int64, error) {
	if page < 1 {
		page = 1
	}
	if size <= 0 {
		size = 10
	}
	if size > 100 {
		size = 100
	}
	
	posts, total, err := s.repo.ListByTopic(topicID, page, size, sortBy)
	if err != nil {
		return nil, 0, errors.New("获取话题帖子失败")
	}
	
	return posts, total, nil
}

func (s *postService) UserExistsByID(id uint) bool {
	return s.repo.UserExistsByID(id)
}
