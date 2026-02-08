package services

import (
	"math"
	"math/rand"
	"time"

	"league/models"
)

type MatchSimulator struct {
	random *rand.Rand
}

func NewMatchSimulator() *MatchSimulator {
	return &MatchSimulator{
		random: rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

func (ms *MatchSimulator) SimulateMatch(homeTeam, awayTeam *models.Team) (homeGoals, awayGoals int) {
	homePower := float64(homeTeam.Power) * 1.1 
	awayPower := float64(awayTeam.Power)

	homeExpected := (homePower / 70.0) * (1 + ms.random.Float64()*0.5)
	awayExpected := (awayPower / 70.0) * (1 + ms.random.Float64()*0.5)

	homeGoals = int(math.Round(homeExpected))
	awayGoals = int(math.Round(awayExpected))

	if ms.random.Float64() < 0.3 {
		homeGoals += ms.random.Intn(2)
	}
	if ms.random.Float64() < 0.3 {
		awayGoals += ms.random.Intn(2)
	}

	if homeGoals < 0 {
		homeGoals = 0
	}
	if awayGoals < 0 {
		awayGoals = 0
	}

	return homeGoals, awayGoals
}

func (ms *MatchSimulator) UpdateTeamStats(team *models.Team, goalsFor, goalsAgainst int, isWin, isDraw bool) {
	team.Played++
	team.GoalsFor += goalsFor
	team.GoalsAgainst += goalsAgainst

	if isWin {
		team.Won++
		team.Points += 3
	} else if isDraw {
		team.Draw++
		team.Points += 1
	} else {
		team.Lost++
	}
}