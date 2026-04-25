package inmemory

import (
	"errors"

	user "github.com/sahaj279/ratingService/internal/domain/users"
)

type UserRepo struct {
	UserIDToUserMap map[int]user.User
}

func NewUserRepo() *UserRepo {
	return &UserRepo{
		UserIDToUserMap: make(map[int]user.User),
	}
}

func (u *UserRepo) GetUserByID(id int) (user.User, error) {
	if user, exists := u.UserIDToUserMap[id]; exists {
		return user, nil
	}
	return user.User{}, errors.New("user not found")
}

func (u *UserRepo) CreateUser(user user.User) error {
	if _, exists := u.UserIDToUserMap[user.ID]; exists {
		return nil
	}
	u.UserIDToUserMap[user.ID] = user
	return nil
}
