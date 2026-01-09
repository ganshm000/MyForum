package user

import (
	"test/internal/entities"
	"gorm.io/gorm"
)

type Repository interface {
	Create(user *entities.User) error
	FindByUsername(username string) (*entities.User, error)
	FindByEmail(email string) (*entities.User, error)
	FindByID(id uint) (*entities.User, error)
	Update(user *entities.User) error
	ExistsByUsername(username string) bool
	ExistsByEmail(email string) bool
	ExistsByID(ID uint) bool
	GetUserStats(userID uint) (postCount int, replyCount int, receivedUp int, receivedDown int, err error)
}

type userRepository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &userRepository{db: db}
}

func (r *userRepository) Create(user *entities.User) error {
	return r.db.Create(user).Error
}

func (r *userRepository) FindByUsername(username string) (*entities.User, error) {
	var user entities.User
	err := r.db.Where("username = ?", username).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) FindByEmail(email string) (*entities.User, error) {
	var user entities.User
	err := r.db.Where("email = ?", email).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) FindByID(id uint) (*entities.User, error) {
	var user entities.User
	err := r.db.First(&user, id).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) Update(user *entities.User) error {
	return r.db.Save(user).Error
}

func (r *userRepository) ExistsByUsername(username string) bool {
	var count int64
	r.db.Model(&entities.User{}).Where("username = ?", username).Count(&count)
	return count > 0
}

func (r *userRepository) ExistsByEmail(email string) bool {
	var count int64
	r.db.Model(&entities.User{}).Where("email = ?", email).Count(&count)
	return count > 0
}

func (r *userRepository) ExistsByID(ID uint) bool {
	var count int64
	r.db.Model(&entities.User{}).Where("ID = ?", ID).Count(&count)
	return count > 0
}

func (r *userRepository) GetUserStats(userID uint) (postCount int, replyCount int, receivedUp int, receivedDown int, err error) {
	var postCount64, replyCount64, receivedUp64, receivedDown64 int64
	
	// 统计用户发帖数
	err = r.db.Model(&entities.Post{}).Where("owner_id = ?", userID).Count(&postCount64).Error
	if err != nil {
		return 0, 0, 0, 0, err
	}

	// 统计用户回复数
	err = r.db.Model(&entities.Reply{}).Where("author_id = ?", userID).Count(&replyCount64).Error
	if err != nil {
		return 0, 0, 0, 0, err
	}

	// 统计用户收到的赞成票（针对帖子和回复）
	err = r.db.Table("votes").
		Joins("LEFT JOIN posts ON votes.target_id = posts.id AND votes.target_type = 'post'").
		Joins("LEFT JOIN replies ON votes.target_id = replies.id AND votes.target_type = 'reply'").
		Where("(posts.owner_id = ? OR replies.author_id = ?) AND votes.vote_type = 'up'", userID, userID).
		Count(&receivedUp64).Error
	if err != nil {
		return 0, 0, 0, 0, err
	}

	// 统计用户收到的反对票（针对帖子和回复）
	err = r.db.Table("votes").
		Joins("LEFT JOIN posts ON votes.target_id = posts.id AND votes.target_type = 'post'").
		Joins("LEFT JOIN replies ON votes.target_id = replies.id AND votes.target_type = 'reply'").
		Where("(posts.owner_id = ? OR replies.author_id = ?) AND votes.vote_type = 'down'", userID, userID).
		Count(&receivedDown64).Error

	return int(postCount64), int(replyCount64), int(receivedUp64), int(receivedDown64), err
}
