package vote

import "test/internal/entities"

// CreateVoteRequest 创建投票请求
type CreateVoteRequest struct {
	TargetID   uint   `json:"target_id" binding:"required"`
	TargetType string `json:"target_type" binding:"required,oneof=post user reply"`
	VoteType   string `json:"vote_type" binding:"required,oneof=up down"`
}

// VoteResponse 投票响应
type VoteResponse struct {
	ID         uint            `json:"id"`
	TargetID   uint            `json:"target_id"`
	TargetType string          `json:"target_type"`
	VoteType   string          `json:"vote_type"`
	VoterID    uint            `json:"voter_id"`
	CreatedAt  string          `json:"created_at"`
	Voter      *entities.User  `json:"voter,omitempty"`
	Target     interface{}     `json:"target,omitempty"` // 可能是Post、User或Reply
}

// VoteStatsResponse 投票统计响应
type VoteStatsResponse struct {
	TargetID   uint   `json:"target_id"`
	TargetType string `json:"target_type"`
	UpVotes    int    `json:"up_votes"`
	DownVotes  int    `json:"down_votes"`
	UserVote   string `json:"user_vote,omitempty"` // "up", "down", 或空字符串表示未投票
}

// VoteListResponse 投票列表响应
type VoteListResponse struct {
	Votes []VoteResponse `json:"votes"`
	Total int            `json:"total"`
}