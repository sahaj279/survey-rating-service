package app

import (
	"fmt"

	"github.com/sahaj279/ratingService/internal/domain/survey"
	"github.com/sahaj279/ratingService/internal/domain/surveyAttempt"
	user "github.com/sahaj279/ratingService/internal/domain/users"
	inmemory "github.com/sahaj279/ratingService/internal/repository/inMemory"
	"github.com/sahaj279/ratingService/internal/service"
)

func Start() error {
	// initialize the rating system
	userRepo := inmemory.NewUserRepo()
	surveyRepo := inmemory.NewSurveyRepo()
	surveyAttemptRepo := inmemory.NewSurveyAttemptRepo()
	ratingService := *service.NewRatingService(
		user.NewService(userRepo), survey.NewService(surveyRepo), surveyAttempt.NewService(surveyAttemptRepo),
	)

	// create an admin user
	fmt.Println("creating admin user")
	err := ratingService.CreateUser(user.User{
		ID:       1,
		Type:     "admin",
		Username: "sahaj",
	})
	if err != nil {
		return err
	}

	// getting the created user
	fmt.Println("getting admin user")
	u, err := ratingService.GetUser(1)
	if err != nil {
		return err
	}

	// the admin user creates a survey by adding questions and options and weights
	fmt.Println(" admin cretes a survey")
	err = ratingService.CreateSurvey(u.ID, &survey.Survey{
		ID:     1,
		UserID: u.ID,
		Questions: []survey.Question{
			{
				ID:   1,
				Text: "How do you rate our service?",
				Options: []survey.Option{
					{ID: 1, Text: "Excellent", Weight: 5},
					{ID: 2, Text: "Good", Weight: 4},
					{ID: 3, Text: "Average", Weight: 3},
					{ID: 4, Text: "Poor", Weight: 2},
					{ID: 5, Text: "Very Poor", Weight: 1},
				},
			},
			{
				ID:   2,
				Text: "Would you recommend us to others?",
				Options: []survey.Option{
					{ID: 1, Text: "Definitely", Weight: 5},
					{ID: 2, Text: "Probably", Weight: 4},
					{ID: 3, Text: "Not Sure", Weight: 3},
					{ID: 4, Text: "Probably Not", Weight: 2},
					{ID: 5, Text: "Definitely Not", Weight: 1},
				},
			},
		},
	})
	if err != nil {
		return err
	}

	// user opens the created survey
	fmt.Println("checking the survey")
	survey, err := ratingService.GetSurvey(1)
	if err != nil {
		return nil
	}
	fmt.Printf("survey: %+v\n\n", survey)

	// user attempts the survey

	_, rating, err := ratingService.AttemptSurvey(surveyAttempt.SurveyAttempt{
		UserID:   u.ID,
		SurveyID: survey.ID,
		Answers: []surveyAttempt.Answer{
			{QuestionID: 1, OptionID: 1},
			{QuestionID: 2, OptionID: 3},
		},
	})
	if err != nil {
		return err
	}
	// print the rating
	println("User attempted survey and got Rating: ", rating)

	// checking if survey rating updated in survey
	survey, _ = ratingService.GetSurvey(1)
	fmt.Printf("survey: %+v\n\n", survey)

	// user attempts same survey again
	// _, _, err = ratingService.AttemptSurvey(surveyAttempt.SurveyAttempt{
	// 	UserID:   u.ID,
	// 	SurveyID: survey.ID,
	// 	Answers: []surveyAttempt.Answer{
	// 		{QuestionID: 1, OptionID: 1},
	// 		{QuestionID: 2, OptionID: 2},
	// 	},
	// })
	// if err != nil {
	// 	return err
	// }

	// creatign second user
	err = ratingService.CreateUser(user.User{
		ID:       2,
		Type:     "normal",
		Username: "sahaj",
	})
	if err != nil {
		return err
	}

	// attempting same survey with second user
	_, rating, err = ratingService.AttemptSurvey(surveyAttempt.SurveyAttempt{
		UserID:   2,
		SurveyID: survey.ID,
		Answers: []surveyAttempt.Answer{
			{QuestionID: 1, OptionID: 1},
			{QuestionID: 2, OptionID: 2},
		},
	})
	if err != nil {
		return err
	}
	// print the rating
	println("User attempted survey and got Rating: ", rating)

	// checking if survey rating updated in survey
	survey, _ = ratingService.GetSurvey(1)
	fmt.Printf("survey: %+v\n\n", survey)

	return nil
}
