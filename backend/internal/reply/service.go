package reply

import (
	"errors"
	"log"
	"test/internal/entities"
	"time"

	"gorm.io/gorm"
)

type Service interface {
	CreateReply(req *CreateReplyRequest, authorID uint) (*entities.Reply, error)
	GetReplyByID(id uint) (*ReplyResponse, error)
	GetPostReplies(postID uint) (*PostRepliesResponse, error)
	UpdateReply(id uint, authorID uint, req *UpdateReplyRequest) (*entities.Reply, error)
	DeleteReply(id uint, authorID uint) error
}

type postRepository interface {
	FindByID(id uint) (*entities.Post, error)
	Update(p *entities.Post) error
}

type replyService struct {
	repo     Repository
	postRepo postRepository
}

func NewService(repo Repository, postRepo postRepository) Service {
	return &replyService{
		repo:     repo,
		postRepo: postRepo,
	}
}

func (s *replyService) CreateReply(req *CreateReplyRequest, authorID uint) (*entities.Reply, error) {
	// 如果是嵌套回复，验证父回复存在
	if req.ParentID != nil {
		if !s.repo.ExistsByID(*req.ParentID) {
			return nil, errors.New("父回复不存在")
		}
	}

	reply := &entities.Reply{
		Content:   req.Content,
		PostID:    req.PostID,
		ParentID:  req.ParentID,
		AuthorID:  authorID,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := s.repo.Create(reply); err != nil {
		return nil, errors.New("创建回复失败")
	}

	// 更新帖子的回复计数
	s.updatePostReplyCount(req.PostID, 1)

	// 重新查询以获取关联数据
	return s.repo.FindByID(reply.ID)
}

// updatePostReplyCount 更新帖子的回复计数
func (s *replyService) updatePostReplyCount(postID uint, delta int) {
	post, err := s.postRepo.FindByID(postID)
	if err != nil {
		log.Printf("获取帖子失败: %v", err)
		return
	}

	post.ReplyCount += delta

	if err := s.postRepo.Update(post); err != nil {
		log.Printf("更新帖子回复计数失败: %v", err)
	}

	post, err = s.postRepo.FindByID(postID)
}

func (s *replyService) GetReplyByID(id uint) (*ReplyResponse, error) {
	reply, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("回复不存在")
		}
		return nil, errors.New("获取回复失败")
	}

	return s.convertToReplyResponse(reply), nil
}

func (s *replyService) GetPostReplies(postID uint) (*PostRepliesResponse, error) {
	replies, err := s.repo.GetPostRepliesWithNested(postID)
	if err != nil {
		return nil, errors.New("获取回复失败")
	}

	replyResponses := make([]ReplyResponse, len(replies))
	for i, reply := range replies {
		replyResponses[i] = *s.convertToReplyResponseWithNested(reply)
	}

	return &PostRepliesResponse{
		PostID:  postID,
		Replies: replyResponses,
		Total:   len(replyResponses),
	}, nil
}

func (s *replyService) UpdateReply(id uint, authorID uint, req *UpdateReplyRequest) (*entities.Reply, error) {
	reply, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("回复不存在")
		}
		return nil, errors.New("获取回复失败")
	}

	// 检查权限
	if reply.AuthorID != authorID {
		return nil, errors.New("无权限修改此回复")
	}

	// 更新内容
	reply.Content = req.Content
	reply.UpdatedAt = time.Now()

	if err := s.repo.Update(reply); err != nil {
		return nil, errors.New("更新回复失败")
	}

	return reply, nil
}

func (s *replyService) DeleteReply(id uint, authorID uint) error {
	reply, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("回复不存在")
		}
		return errors.New("获取回复失败")
	}

	// 检查权限
	if reply.AuthorID != authorID {
		return errors.New("无权限删除此回复")
	}

	postID := reply.PostID

	// 删除回复
	if err := s.repo.Delete(id); err != nil {
		return err
	}

	// 更新帖子的回复计数
	s.updatePostReplyCount(postID, -1)

	return nil
}

// convertToReplyResponse 将实体转换为响应格式
func (s *replyService) convertToReplyResponse(reply *entities.Reply) *ReplyResponse {
	response := &ReplyResponse{
		ID:        reply.ID,
		Content:   reply.Content,
		PostID:    reply.PostID,
		ParentID:  reply.ParentID,
		AuthorID:  reply.AuthorID,
		CreatedAt: reply.CreatedAt.Format(time.RFC3339),
		UpdatedAt: reply.UpdatedAt.Format(time.RFC3339),
		UpVotes:   reply.UpVotes,
		DownVotes: reply.DownVotes,
	}

	// 检查Author字段是否有值（通过ID是否为0来判断）
	if reply.Author.ID != 0 {
		author := reply.Author
		author.Password = "" // 隐藏密码
		response.Author = &author
	}

	return response
}

// convertToReplyResponseWithNested 将实体转换为包含嵌套回复的响应格式
func (s *replyService) convertToReplyResponseWithNested(reply *entities.Reply) *ReplyResponse {
	response := s.convertToReplyResponse(reply)

	if len(reply.Replies) > 0 {
		nestedReplies := make([]ReplyResponse, len(reply.Replies))
		for i, child := range reply.Replies {
			nestedReplies[i] = *s.convertToReplyResponseWithNested(&child)
		}
		response.Replies = nestedReplies
	}

	return response
}
