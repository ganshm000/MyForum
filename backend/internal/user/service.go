package user

import (
	"errors"
	"test/internal/entities"
	"test/pkg/utils"

	"gorm.io/gorm"
)

type Service interface {
	Register(req *RegisterRequest) error
	Login(req *LoginRequest) (*LoginResponse, error)
	GetUserProfile(userID uint) (*entities.User, error)
	UpdateProfile(userID uint, req *UpdateProfileRequest) (*entities.User, error)
	GetUserByID(userID uint) (*entities.User, error)
	UploadAvatar(userID uint, avatarURL string) error
	GetUserStats(userID uint) (*UserStatsResponse, error)
}

type userService struct {
	repo      Repository
	jwtSecret string
}

func NewService(repo Repository, jwtSecret string) Service {
	return &userService{
		repo:      repo,
		jwtSecret: jwtSecret,
	}
}

func (s *userService) Register(req *RegisterRequest) error {
	// 检查用户名是否存在
	if s.repo.ExistsByUsername(req.Username) {
		return errors.New("用户名已存在")
	}

	// 检查邮箱是否存在
	if s.repo.ExistsByEmail(req.Email) {
		return errors.New("邮箱已被注册")
	}

	// 加密密码
	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		return errors.New("密码加密失败")
	}

	// 创建用户
	user := &entities.User{
		Username: req.Username,
		Email:    req.Email,
		Password: hashedPassword,
	}

	return s.repo.Create(user)
}

func (s *userService) Login(req *LoginRequest) (*LoginResponse, error) {
	// 查找用户
	user, err := s.repo.FindByUsername(req.Username)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("用户名或密码错误")
		}
		return nil, errors.New("登录失败")
	}

	// 验证密码
	if !utils.CheckPasswordHash(req.Password, user.Password) {
		return nil, errors.New("用户名或密码错误")
	}

	// 生成JWT令牌
	token, err := utils.GenerateJWT(user.ID, user.Username, user.IsAdmin)
	if err != nil {
		return nil, errors.New("令牌生成失败")
	}

	// 隐藏密码
	user.Password = ""

	return &LoginResponse{
		User:  user,
		Token: token,
	}, nil
}

func (s *userService) GetUserProfile(userID uint) (*entities.User, error) {
	user, err := s.repo.FindByID(userID)
	if err != nil {
		return nil, errors.New("用户不存在")
	}

	// 隐藏密码
	user.Password = ""
	return user, nil
}

func (s *userService) UpdateProfile(userID uint, req *UpdateProfileRequest) (*entities.User, error) {
	user, err := s.repo.FindByID(userID)
	if err != nil {
		return nil, errors.New("用户不存在")
	}

	// 更新字段
	if req.Avatar != "" {
		user.Avatar = req.Avatar
	}
	if req.Bio != "" {
		user.Bio = req.Bio
	}

	if err := s.repo.Update(user); err != nil {
		return nil, errors.New("更新用户资料失败")
	}

	// 隐藏密码
	user.Password = ""
	return user, nil
}

func (s *userService) GetUserByID(userID uint) (*entities.User, error) {
	user, err := s.repo.FindByID(userID)
	if err != nil {
		return nil, errors.New("用户不存在")
	}

	// 隐藏密码
	user.Password = ""
	return user, nil
}

func (s *userService) UploadAvatar(userID uint, avatarURL string) error {
	user, err := s.repo.FindByID(userID)
	if err != nil {
		return errors.New("用户不存在")
	}

	user.Avatar = avatarURL
	if err := s.repo.Update(user); err != nil {
		return errors.New("更新头像失败")
	}

	return nil
}

func (s *userService) GetUserStats(userID uint) (*UserStatsResponse, error) {
	user, err := s.repo.FindByID(userID)
	if err != nil {
		return nil, errors.New("用户不存在")
	}

	postCount, replyCount, receivedUp, receivedDown, err := s.repo.GetUserStats(userID)
	if err != nil {
		return nil, errors.New("获取用户统计失败")
	}

	return &UserStatsResponse{
		ID:           user.ID,
		Username:     user.Username,
		PostCount:    postCount,
		ReplyCount:   replyCount,
		UpVotes:      user.UpVotes,
		DownVotes:    user.DownVotes,
		ReceivedUp:   receivedUp,
		ReceivedDown: receivedDown,
	}, nil
}
