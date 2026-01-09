package vote

import (
	"errors"
	"log"
	"test/internal/entities"
	"time"

	"gorm.io/gorm"
)

type Service interface {
	CreateVote(req *CreateVoteRequest, voterID uint) (*entities.Vote, error)
	GetVoteByID(id uint) (*VoteResponse, error)
	GetVotesByTarget(targetID uint, targetType string) ([]VoteResponse, error)
	CancelVote(voterID uint, targetID uint, targetType string) error
	GetVoteStats(targetID uint, targetType string, voterID *uint) (*VoteStatsResponse, error)

	// 多态关联方法
	GetPostVotes(postID uint) ([]VoteResponse, error)
	GetUserVotes(userID uint) ([]VoteResponse, error)
	GetReplyVotes(replyID uint) ([]VoteResponse, error)
}

type postRepository interface {
	FindByID(id uint) (*entities.Post, error)
	Update(p *entities.Post) error
}

type voteService struct {
	repo     Repository
	postRepo postRepository
}

func NewService(repo Repository, postRepo postRepository) Service {
	return &voteService{
		repo:     repo,
		postRepo: postRepo,
	}
}

func (s *voteService) CreateVote(req *CreateVoteRequest, voterID uint) (*entities.Vote, error) {
	// 检查用户是否已经投票
	existingVote, err := s.repo.FindByVoterAndTarget(voterID, req.TargetID, req.TargetType)
	if err == nil && existingVote != nil {
		// 用户已投票，更新投票类型
		oldVoteType := existingVote.VoteType
		existingVote.VoteType = req.VoteType
		existingVote.UpdatedAt = time.Now()
		if err := s.repo.Update(existingVote); err != nil {
			log.Print("尝试更新失败 %w", err)
			return nil, errors.New("更新投票失败")
		}

		// 如果是帖子投票，更新 Post 表
		if req.TargetType == entities.TargetTypePost {
			s.updatePostVoteStats(req.TargetID, oldVoteType, req.VoteType)
		}

		return existingVote, nil
	}

	// 创建新投票
	vote := &entities.Vote{
		TargetID:   req.TargetID,
		TargetType: req.TargetType,
		VoteType:   req.VoteType,
		VoterID:    voterID,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	if err := s.repo.Create(vote); err != nil {
		return nil, errors.New("创建投票失败")
	}

	// 如果是帖子投票，更新 Post 表
	if req.TargetType == entities.TargetTypePost {
		s.updatePostVoteStats(req.TargetID, "", req.VoteType)
	}

	// 重新查询以获取关联数据
	return s.repo.FindByID(vote.ID)
}

// updatePostVoteStats 更新帖子的投票统计
func (s *voteService) updatePostVoteStats(postID uint, oldVoteType, newVoteType string) {
	post, err := s.postRepo.FindByID(postID)
	if err != nil {
		log.Printf("获取帖子失败: %v", err)
		return
	}

	// 减少旧类型的投票数
	if oldVoteType == "up" {
		post.UpVotes--
	} else if oldVoteType == "down" {
		post.DownVotes--
	}

	// 增加新类型的投票数
	if newVoteType == "up" {
		post.UpVotes++
	} else if newVoteType == "down" {
		post.DownVotes++
	}

	if err := s.postRepo.Update(post); err != nil {
		log.Printf("更新帖子投票统计失败: %v", err)
	}
}

func (s *voteService) GetVoteByID(id uint) (*VoteResponse, error) {
	vote, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("投票不存在")
		}
		return nil, errors.New("获取投票失败")
	}

	return s.convertToVoteResponse(vote), nil
}

func (s *voteService) GetVotesByTarget(targetID uint, targetType string) ([]VoteResponse, error) {
	votes, err := s.repo.FindByTarget(targetID, targetType)
	if err != nil {
		return nil, errors.New("获取投票失败")
	}

	responses := make([]VoteResponse, len(votes))
	for i, vote := range votes {
		responses[i] = *s.convertToVoteResponse(vote)
	}

	return responses, nil
}

func (s *voteService) CancelVote(voterID uint, targetID uint, targetType string) error {
	// 检查投票是否存在
	vote, err := s.repo.FindByVoterAndTarget(voterID, targetID, targetType)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("投票不存在")
		}
		return errors.New("获取投票失败")
	}

	// 如果是帖子投票，记录投票类型以便更新 Post 表
	var voteType string
	if targetType == entities.TargetTypePost {
		voteType = vote.VoteType
	}

	// 删除投票
	if err := s.repo.DeleteByVoterAndTarget(voterID, targetID, targetType); err != nil {
		return err
	}

	// 如果是帖子投票，更新 Post 表
	if targetType == entities.TargetTypePost {
		s.updatePostVoteStats(targetID, voteType, "")
	}

	return nil
}

func (s *voteService) GetVoteStats(targetID uint, targetType string, voterID *uint) (*VoteStatsResponse, error) {
	upVotes, downVotes, err := s.repo.GetVoteStats(targetID, targetType)
	if err != nil {
		return nil, errors.New("获取投票统计失败")
	}

	response := &VoteStatsResponse{
		TargetID:   targetID,
		TargetType: targetType,
		UpVotes:    upVotes,
		DownVotes:  downVotes,
	}

	// 如果提供了voterID，获取用户的投票状态
	if voterID != nil {
		userVote, err := s.repo.GetUserVote(*voterID, targetID, targetType)
		if err != nil {
			return nil, errors.New("获取用户投票状态失败")
		}
		response.UserVote = userVote
	}

	return response, nil
}

// convertToVoteResponse 将实体转换为响应格式
func (s *voteService) convertToVoteResponse(vote *entities.Vote) *VoteResponse {
	response := &VoteResponse{
		ID:         vote.ID,
		TargetID:   vote.TargetID,
		TargetType: vote.TargetType,
		VoteType:   vote.VoteType,
		VoterID:    vote.VoterID,
		CreatedAt:  vote.CreatedAt.Format(time.RFC3339),
	}

	// 检查Voter字段是否有值（通过ID是否为0来判断）
	if vote.Voter.ID != 0 {
		author := vote.Voter
		author.Password = "" // 隐藏密码
		response.Voter = &author
	}

	return response
}

// GetPostVotes 获取帖子的投票
func (s *voteService) GetPostVotes(postID uint) ([]VoteResponse, error) {
	votes, err := s.repo.FindPostVotes(postID)
	if err != nil {
		return nil, errors.New("获取帖子投票失败")
	}

	responses := make([]VoteResponse, len(votes))
	for i, vote := range votes {
		responses[i] = *s.convertToVoteResponse(vote)
	}

	return responses, nil
}

// GetUserVotes 获取用户的投票
func (s *voteService) GetUserVotes(userID uint) ([]VoteResponse, error) {
	votes, err := s.repo.FindUserVotes(userID)
	if err != nil {
		return nil, errors.New("获取用户投票失败")
	}

	responses := make([]VoteResponse, len(votes))
	for i, vote := range votes {
		responses[i] = *s.convertToVoteResponse(vote)
	}

	return responses, nil
}

// GetReplyVotes 获取回复的投票
func (s *voteService) GetReplyVotes(replyID uint) ([]VoteResponse, error) {
	votes, err := s.repo.FindReplyVotes(replyID)
	if err != nil {
		return nil, errors.New("获取回复投票失败")
	}

	responses := make([]VoteResponse, len(votes))
	for i, vote := range votes {
		responses[i] = *s.convertToVoteResponse(vote)
	}

	return responses, nil
}
