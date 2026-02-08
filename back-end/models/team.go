package models

type Team struct {
	Name         string  `json:"name"`
	Power        int     `json:"power"`
	Played       int     `json:"played"`
	Won          int     `json:"won"`
	Draw         int     `json:"draw"`
	Lost         int     `json:"lost"`
	GoalsFor     int     `json:"goalsFor"`
	GoalsAgainst int     `json:"goalsAgainst"`
	Points       int     `json:"points"`
}

type TournamentState struct {
	Teams       []Team         `json:"teams"`
	Fixtures    []WeekFixtures `json:"fixtures"`
	CurrentWeek int            `json:"currentWeek"`
}

type InitializeRequest struct {
	Teams  []string `json:"teams"`
	Powers []int    `json:"powers"`
}

type InitializeResponse struct {
	Status   string         `json:"status"`
	Teams    []Team         `json:"teams"`
	Fixtures []WeekFixtures `json:"fixtures"`
}

type PredictionResponse map[string]float64

func (t *Team) GoalDifference() int {
	return t.GoalsFor - t.GoalsAgainst
}

func (t *Team) PointsPerGame() float64 {
	if t.Played == 0 {
		return 0
	}
	return float64(t.Points) / float64(t.Played)
}