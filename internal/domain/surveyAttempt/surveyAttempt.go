package surveyAttempt

type SurveyAttempt struct {
	UserID   int
	SurveyID int
	Rating   float64
	Answers  []Answer
}

type Answer struct {
	QuestionID int
	OptionID   int
}

// problem: find number of surveys attempted by a user
