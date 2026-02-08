package models

type Match struct {
	Home      string `json:"home"`
	Away      string `json:"away"`
	HomeScore int    `json:"homeScore"`
	AwayScore int    `json:"awayScore"`
	Played    bool   `json:"played"`
}

type WeekFixtures struct {
	Week    int     `json:"week"`
	Matches []Match `json:"matches"`
}