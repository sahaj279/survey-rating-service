package survey

type Repo interface {
	GetSurveyByID(id int) (*Survey, error)
	CreateSurvey(survey *Survey) error
	ListSurveys() ([]*Survey, error)
	UpdateSurveyRating(id int, rating float64) error
}
