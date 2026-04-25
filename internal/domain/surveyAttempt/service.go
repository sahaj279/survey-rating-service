package surveyAttempt

type API interface {
	// CreateSurveyAttempt creates a new survey attempt
	CreateSurveyAttempt(surveyAttempt SurveyAttempt) error

	// GetSurveyAttempt retrieves a survey attempt by user ID and survey ID
	GetSurveyAttempt(userID int, surveyID int) (*SurveyAttempt, error)

	// Has Attempted survey
	IsSurveyAttemptedByUser(userID int, surveyID int) bool
}
type Service struct {
	SurveyAttemptRepo Repo
}

func NewService(repo Repo) *Service {
	return &Service{
		SurveyAttemptRepo: repo,
	}
}

func (s *Service) CreateSurveyAttempt(surveyAttempt SurveyAttempt) error {
	return s.SurveyAttemptRepo.CreateSurveyAttempt(&surveyAttempt)
}

func (s *Service) GetSurveyAttempt(userID int, surveyID int) (*SurveyAttempt, error) {
	return s.SurveyAttemptRepo.GetSurveyAttempt(userID, surveyID)
}

func (s *Service) IsSurveyAttemptedByUser(userID int, surveyID int) bool {
	_, err := s.SurveyAttemptRepo.GetSurveyAttempt(userID, surveyID)
	if err != nil {
		return false
	}
	return true
}
