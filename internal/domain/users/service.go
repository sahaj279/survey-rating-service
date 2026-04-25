package user

import "errors"

type API interface {
	// CreateUser adds a new user to the rating system
	CreateUser(user User) error
	GetUser(id int) (User, error)
	IsAdmin(id int) bool
}

type Service struct {
	userRepo Repo
}

func NewService(repo Repo) *Service {
	return &Service{
		userRepo: repo,
	}
}

func (s *Service) CreateUser(user User) error {
	_, err := s.userRepo.GetUserByID(user.ID)
	if err == nil {
		return errors.New("user already exists") // User already exists
	}

	err = s.userRepo.CreateUser(user)
	if err != nil {
		return errors.New("failed to create user")
	}
	return nil
}

func (s *Service) GetUser(id int) (User, error) {
	user, err := s.userRepo.GetUserByID(id)
	if err != nil {
		return User{}, errors.New("failed to get user")
	}
	return user, nil
}

func (s *Service) IsAdmin(id int) bool {
	user, err := s.userRepo.GetUserByID(id)
	if err != nil {
		return false
	}
	return user.Type == admin
}
