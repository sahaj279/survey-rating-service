package inmemory

import (
	"errors"
	"fmt"

	"github.com/sahaj279/ratingService/internal/domain/surveyAttempt"
)

type SurveyAttemptRepo struct {
	surveyAttempts         map[string]*surveyAttempt.SurveyAttempt // map (user+surveyid) to surveyAttempt
	surveyAttemptsByUserID map[int][]*surveyAttempt.SurveyAttempt  // map[userID]surveyID
}

func NewSurveyAttemptRepo() *SurveyAttemptRepo {
	return &SurveyAttemptRepo{
		surveyAttempts:         make(map[string]*surveyAttempt.SurveyAttempt),
		surveyAttemptsByUserID: make(map[int][]*surveyAttempt.SurveyAttempt),
	}
}

func (s *SurveyAttemptRepo) GetSurveyAttemptByUserID(userId int) ([]*surveyAttempt.SurveyAttempt, error) {
	surveyAttempts, exists := s.surveyAttemptsByUserID[userId]
	if !exists {
		return nil, errors.New("survey attempts not found")
	}
	return surveyAttempts, nil
}

func (s *SurveyAttemptRepo) GetSurveyAttempt(userID, surveyID int) (*surveyAttempt.SurveyAttempt, error) {
	hash := s.GenerateHash(userID, surveyID)

	surveyAttempt, exists := s.surveyAttempts[hash]
	if !exists {
		return nil, errors.New("survey attempt not found")
	}
	return surveyAttempt, nil
}

func (s *SurveyAttemptRepo) CreateSurveyAttempt(surveyAttempt *surveyAttempt.SurveyAttempt) error {
	attemptId := s.GenerateHash(surveyAttempt.UserID, surveyAttempt.SurveyID)
	if _, exists := s.surveyAttempts[attemptId]; exists {
		return errors.New("survey attempt already exists")
	}
	s.surveyAttempts[attemptId] = surveyAttempt
	s.surveyAttemptsByUserID[surveyAttempt.UserID] = append(s.surveyAttemptsByUserID[surveyAttempt.UserID], surveyAttempt)
	return nil
}

func (s *SurveyAttemptRepo) GenerateHash(userID, surveyID int) string {
	return fmt.Sprintf("%d_%d", userID, surveyID)
}
