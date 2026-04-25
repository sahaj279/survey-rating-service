package survey

type Survey struct {
	ID        int
	UserID    int // user who created survey
	Rating    float64
	Questions []Question
}

type Question struct {
	ID      int
	Text    string
	Options []Option
}

type Option struct {
	ID     int
	Text   string
	Weight int
}
