package vote

import (
	"test/internal/entities"

	"gorm.io/gorm"
)

type Repository interface {
	Create(vote *entities.Vote) error
	FindByID(id uint) (*entities.Vote, error)
	FindByVoterAndTarget(voterID uint, targetID uint, targetType string) (*entities.Vote, error)
	FindByTarget(targetID uint, targetType string) ([]*entities.Vote, error)
	Update(vote *entities.Vote) error
	Delete(id uint) error
	DeleteByVoterAndTarget(voterID uint, targetID uint, targetType string) error
	ExistsByID(id uint) bool
	GetVoteStats(targetID uint, targetType string) (upVotes int, downVotes int, err error)
	GetUserVote(voterID uint, targetID uint, targetType string) (string, error)

	// 多态关联查询方法
	FindPostVotes(postID uint) ([]*entities.Vote, error)
	FindUserVotes(userID uint) ([]*entities.Vote, error)
	FindReplyVotes(replyID uint) ([]*entities.Vote, error)
}

type voteRepository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &voteRepository{db: db}
}

func (r *voteRepository) Create(vote *entities.Vote) error {
	return r.db.Model(&entities.Vote{}).Create(vote).Error
}

func (r *voteRepository) FindByID(id uint) (*entities.Vote, error) {
	var vote entities.Vote
	err := r.db.Preload("Voter").First(&vote, id).Error
	if err != nil {
		return nil, err
	}
	return &vote, nil
}

func (r *voteRepository) FindByVoterAndTarget(voterID uint, targetID uint, targetType string) (*entities.Vote, error) {
	var vote entities.Vote
	err := r.db.Where("voter_id = ? AND target_id = ? AND target_type = ?",
		voterID, targetID, targetType).
		Preload("Voter").
		First(&vote).Error
	if err != nil {
		return nil, err
	}
	return &vote, nil
}

func (r *voteRepository) FindByTarget(targetID uint, targetType string) ([]*entities.Vote, error) {
	var votes []*entities.Vote
	err := r.db.Where("target_id = ? AND target_type = ?", targetID, targetType).
		Preload("Voter").
		Order("created_at DESC").
		Find(&votes).Error
	return votes, err
}

func (r *voteRepository) Delete(id uint) error {
	return r.db.Delete(&entities.Vote{}, id).Error
}

func (r *voteRepository) Update(vote *entities.Vote) error {
	return r.db.Omit("Voter").Save(vote).Error
}

func (r *voteRepository) DeleteByVoterAndTarget(voterID uint, targetID uint, targetType string) error {
	return r.db.Where("voter_id = ? AND target_id = ? AND target_type = ?",
		voterID, targetID, targetType).
		Delete(&entities.Vote{}).Error
}

func (r *voteRepository) ExistsByID(id uint) bool {
	var count int64
	r.db.Model(&entities.Vote{}).Where("id = ?", id).Count(&count)
	return count > 0
}

func (r *voteRepository) GetVoteStats(targetID uint, targetType string) (upVotes int, downVotes int, err error) {
	var upVotes64, downVotes64 int64

	// 统计赞成票
	err = r.db.Model(&entities.Vote{}).
		Where("target_id = ? AND target_type = ? AND vote_type = ?", targetID, targetType, "up").
		Count(&upVotes64).Error
	if err != nil {
		return 0, 0, err
	}

	// 统计反对票
	err = r.db.Model(&entities.Vote{}).
		Where("target_id = ? AND target_type = ? AND vote_type = ?", targetID, targetType, "down").
		Count(&downVotes64).Error
	return int(upVotes64), int(downVotes64), err
}

func (r *voteRepository) GetUserVote(voterID uint, targetID uint, targetType string) (string, error) {
	var vote entities.Vote
	err := r.db.Where("voter_id = ? AND target_id = ? AND target_type = ?",
		voterID, targetID, targetType).
		First(&vote).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return "", nil // 用户未投票
		}
		return "", err
	}
	return vote.VoteType, nil
}

// FindPostVotes 查找帖子的投票
func (r *voteRepository) FindPostVotes(postID uint) ([]*entities.Vote, error) {
	var votes []*entities.Vote
	err := r.db.Where("target_id = ? AND target_type = ?", postID, entities.TargetTypePost).
		Preload("Voter").
		Order("created_at DESC").
		Find(&votes).Error
	return votes, err
}

// FindUserVotes 查找用户的投票
func (r *voteRepository) FindUserVotes(userID uint) ([]*entities.Vote, error) {
	var votes []*entities.Vote
	err := r.db.Where("target_id = ? AND target_type = ?", userID, entities.TargetTypeUser).
		Preload("Voter").
		Order("created_at DESC").
		Find(&votes).Error
	return votes, err
}

// FindReplyVotes 查找回复的投票
func (r *voteRepository) FindReplyVotes(replyID uint) ([]*entities.Vote, error) {
	var votes []*entities.Vote
	err := r.db.Where("target_id = ? AND target_type = ?", replyID, entities.TargetTypeReply).
		Preload("Voter").
		Order("created_at DESC").
		Find(&votes).Error
	return votes, err
}
