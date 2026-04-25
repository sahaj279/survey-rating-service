package inmemory

import (
	"errors"

	"github.com/sahaj279/ratingService/internal/domain/survey"
)

type SurveyRepo struct {
	SurveyIDToSurveyMap map[int]*survey.Survey
}

func NewSurveyRepo() *SurveyRepo {
	return &SurveyRepo{
		SurveyIDToSurveyMap: make(map[int]*survey.Survey),
	}
}

func (s *SurveyRepo) GetSurveyByID(id int) (*survey.Survey, error) {
	if survey, exists := s.SurveyIDToSurveyMap[id]; exists {
		return survey, nil
	}
	return nil, errors.New("survey not found")
}

func (s *SurveyRepo) CreateSurvey(survey *survey.Survey) error {
	if _, exists := s.SurveyIDToSurveyMap[survey.ID]; exists {
		return errors.New("survey already exists")
	}
	s.SurveyIDToSurveyMap[survey.ID] = survey
	return nil
}

func (s *SurveyRepo) ListSurveys() ([]*survey.Survey, error) {
	surveys := []*survey.Survey{}
	for _, survey := range s.SurveyIDToSurveyMap {
		surveys = append(surveys, survey)
	}
	return surveys, nil
}

func (s *SurveyRepo) UpdateSurveyRating(id int, rating float64) error {
	survey, exists := s.SurveyIDToSurveyMap[id]
	if !exists {
		return nil
	}
	survey.Rating = rating
	return nil
}
