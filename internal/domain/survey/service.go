package survey

import "errors"

type API interface {
	// CreateSurvey creates a new survey
	CreateSurvey(survey *Survey) error
	// ListSurveys lists all surveys
	ListSurveys() ([]*Survey, error)
	// GetSurvey retrieves a survey by ID
	GetSurvey(id int) (*Survey, error)
	// UpdateSurvey updates an existing survey rating
	UpdateSurveyRating(id int, rating float64) error
}

type Service struct {
	SurveyRepo Repo
}

func NewService(repo Repo) *Service {
	return &Service{
		SurveyRepo: repo,
	}
}

func (s *Service) CreateSurvey(survey *Survey) error {
	err := s.SurveyRepo.CreateSurvey(survey)
	if err != nil {
		return err
	}
	return nil
}

func (s *Service) ListSurveys() ([]*Survey, error) {
	return s.SurveyRepo.ListSurveys()
}

func (s *Service) GetSurvey(id int) (*Survey, error) {
	return s.SurveyRepo.GetSurveyByID(id)
}

func (s *Service) UpdateSurveyRating(id int, rating float64) error {
	survey, err := s.SurveyRepo.GetSurveyByID(id)
	if err != nil {
		return errors.New("survey not found")
	}
	r := rating
	if survey.Rating != 0 {
		r = (rating + survey.Rating) / 2
	}
	return s.SurveyRepo.UpdateSurveyRating(id, r)
}
