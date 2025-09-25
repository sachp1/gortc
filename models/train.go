package models

// Train represents a single train's details in the response.
type Train struct {
	SNo           int    `json:"sNo"`
	TrainNumber   string `json:"trainNumber"`
	TrainName     string `json:"trainName"`
	FromStnCode   string `json:"fromStnCode"`
	ToStnCode     string `json:"toStnCode"`
	ArrivalTime   string `json:"arrivalTime"`
	DepartureTime string `json:"departureTime"`
	Distance      int    `json:"distance"`
	Duration      string `json:"duration"`
	TimeDuration  int
	RunningMon    string   `json:"runningMon"`
	RunningTue    string   `json:"runningTue"`
	RunningWed    string   `json:"runningWed"`
	RunningThu    string   `json:"runningThu"`
	RunningFri    string   `json:"runningFri"`
	RunningSat    string   `json:"runningSat"`
	RunningSun    string   `json:"runningSun"`
	AvlClasses    []string `json:"avlClasses"`
	TrainType     []string `json:"trainType"`
	JourneyDate   string   `json:"journeyDate"`
}

// // Compare compares two Train objects based on the TimeDuration field.
// func (t Train) Compare(other Train) int {
// 	if t.TimeDuration < other.TimeDuration {
// 		return -1
// 	} else if t.TimeDuration > other.TimeDuration {
// 		return 1
// 	}
// 	return 0
// }

// GeneratedTimeStamp represents the generated timestamp details.
type GeneratedTimeStamp struct {
	Year   int `json:"year"`
	Month  int `json:"month"`
	Day    int `json:"day"`
	Hour   int `json:"hour"`
	Minute int `json:"minute"`
	Second int `json:"second"`
}

// TrainResponse represents the entire JSON response structure.
type TrainResponse struct {
	TrainBtwnStnsList          []*Train           `json:"trainBtwnStnsList"`
	QuotaList                  []string           `json:"quotaList"`
	TimeStamp                  string             `json:"timeStamp"`
	GeneratedTimeStamp         GeneratedTimeStamp `json:"generatedTimeStamp"`
	AlternateTrainBtwnStnsList []*Train           `json:"alternateTrainBtwnStnsList"`
}
