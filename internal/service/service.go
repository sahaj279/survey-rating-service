package service

import (
	"errors"

	"github.com/sahaj279/ratingService/internal/domain/survey"
	"github.com/sahaj279/ratingService/internal/domain/surveyAttempt"
	user "github.com/sahaj279/ratingService/internal/domain/users"
)

type RatingSystem struct {
	UserSvc          user.API
	SurveySvc        survey.API
	SurveyAttemptSvc surveyAttempt.API
}

// service APIs
type RatingService interface {
	// AddUser adds a new user to the rating system
	CreateUser(user user.User) error
	// GetUser retrieves a user by ID
	GetUser(id int) (user.User, error)
	// List all surveys for on the platform
	ListSurveys() ([]*survey.Survey, error)
	// GetSurvey retrieves a survey by ID
	GetSurvey(id int) (*survey.Survey, error)
	// one user can attempt one survey only once and one cn submit answers to questions
	AttemptSurvey(surveyAttempt surveyAttempt.SurveyAttempt) (surveyAttemptRes *surveyAttempt.SurveyAttempt, rating float64, err error)
	// only admin user can create a survey
	CreateSurvey(userID int, survey *survey.Survey) error
}

var Service RatingService

func NewRatingService(UserSvc user.API, SurveySvc survey.API, SurveyAttempSvc surveyAttempt.API) *RatingService {
	if Service != nil {
		return &Service
	}
	// Initialize the rating system
	Service = &RatingSystem{
		UserSvc:          UserSvc,
		SurveySvc:        SurveySvc,
		SurveyAttemptSvc: SurveyAttempSvc,
	}

	return &Service
}

func (r *RatingSystem) CreateUser(user user.User) error {
	err := r.UserSvc.CreateUser(user)
	if err != nil {
		return err
	}
	return nil
}

func (r *RatingSystem) GetUser(id int) (user.User, error) {
	user, err := r.UserSvc.GetUser(id)
	if err != nil {
		return user, err
	}
	return user, nil
}

func (r *RatingSystem) CreateSurvey(userID int, survey *survey.Survey) error {
	if !r.UserSvc.IsAdmin(userID) {
		return errors.New("only admin users can create surveys")
	}

	survey.UserID = userID
	err := r.SurveySvc.CreateSurvey(survey)
	if err != nil {
		return err
	}
	return nil
}

func (r *RatingSystem) ListSurveys() ([]*survey.Survey, error) {
	surveys, err := r.SurveySvc.ListSurveys()
	if err != nil {
		return nil, err
	}
	return surveys, nil
}

func (r *RatingSystem) GetSurvey(id int) (*survey.Survey, error) {
	survey, err := r.SurveySvc.GetSurvey(id)
	if err != nil {
		return survey, err
	}
	return survey, nil
}

func (r *RatingSystem) AttemptSurvey(surveyAttempt surveyAttempt.SurveyAttempt) (surveyAttemptRes *surveyAttempt.SurveyAttempt, rating float64, err error) {
	// Check if the user has already attempted the survey
	isAttempted := r.SurveyAttemptSvc.IsSurveyAttemptedByUser(surveyAttempt.UserID, surveyAttempt.SurveyID)
	if isAttempted {
		return nil, 0, errors.New("user has already attempted this survey")
	}
	// Get the survey
	survey, err := r.SurveySvc.GetSurvey(surveyAttempt.SurveyID)
	if err != nil {
		return nil, 0, err
	}
	// Check if the survey is valid
	if len(survey.Questions) != len(surveyAttempt.Answers) {
		return nil, 0, errors.New("invalid survey attempt")
	}
	// Calculate the rating based on the answers
	totalRating := 0
	for i, question := range survey.Questions {
		answer := surveyAttempt.Answers[i]
		for _, option := range question.Options {
			if option.ID == answer.OptionID {
				totalRating += option.Weight
			}
		}
	}

	rating = float64(totalRating) / float64(len(survey.Questions))
	surveyAttempt.Rating = rating

	// Add the survey attempt
	err = r.SurveyAttemptSvc.CreateSurveyAttempt(surveyAttempt)
	if err != nil {
		return nil, 0, err
	}

	err = r.SurveySvc.UpdateSurveyRating(survey.ID, rating)
	if err != nil {
		return nil, 0, err
	}

	return &surveyAttempt, rating, nil
}
