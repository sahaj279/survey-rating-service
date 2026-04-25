package surveyAttempt

type Repo interface {
	GetSurveyAttemptByUserID(userID int) ([]*SurveyAttempt, error)
	GetSurveyAttempt(userID, surveyID int) (*SurveyAttempt, error)
	CreateSurveyAttempt(surveyAttempt *SurveyAttempt) error
}
