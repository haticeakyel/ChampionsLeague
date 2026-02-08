package services

import (
	"sort"

	"league/models"
)

type PredictionService struct {
	simulator *MatchSimulator
}

func NewPredictionService(simulator *MatchSimulator) *PredictionService {
	return &PredictionService{
		simulator: simulator,
	}
}

func (ps *PredictionService) PredictChampion(
	teams []models.Team,
	fixtures []models.WeekFixtures,
	currentWeek int,
) models.PredictionResponse {
	predictions := make(models.PredictionResponse)

	if currentWeek < 4 {
		for _, team := range teams {
			predictions[team.Name] = 25.0
		}
		return predictions
	}

	const simulations = 10000
	wins := make(map[string]int)

	for _, team := range teams {
		wins[team.Name] = 0
	}

	for i := 0; i < simulations; i++ {
		winner := ps.simulateRemainingMatches(teams, fixtures, currentWeek)
		wins[winner]++
	}

	for team, count := range wins {
		predictions[team] = float64(count) / float64(simulations) * 100.0
	}

	return predictions
}

func (ps *PredictionService) simulateRemainingMatches(
	teams []models.Team,
	fixtures []models.WeekFixtures,
	currentWeek int,
) string {
	simTeams := make([]models.Team, len(teams))
	copy(simTeams, teams)

	for week := currentWeek; week < len(fixtures); week++ {
		for _, match := range fixtures[week].Matches {
			homeTeam := ps.findTeam(&simTeams, match.Home)
			awayTeam := ps.findTeam(&simTeams, match.Away)

			homeScore, awayScore := ps.simulator.SimulateMatch(homeTeam, awayTeam)

			if homeScore > awayScore {
				ps.simulator.UpdateTeamStats(homeTeam, homeScore, awayScore, true, false)
				ps.simulator.UpdateTeamStats(awayTeam, awayScore, homeScore, false, false)
			} else if homeScore < awayScore {
				ps.simulator.UpdateTeamStats(homeTeam, homeScore, awayScore, false, false)
				ps.simulator.UpdateTeamStats(awayTeam, awayScore, homeScore, true, false)
			} else {
				ps.simulator.UpdateTeamStats(homeTeam, homeScore, awayScore, false, true)
				ps.simulator.UpdateTeamStats(awayTeam, awayScore, homeScore, false, true)
			}
		}
	}

	sort.Slice(simTeams, func(i, j int) bool {
		if simTeams[i].Points != simTeams[j].Points {
			return simTeams[i].Points > simTeams[j].Points
		}
		if simTeams[i].GoalDifference() != simTeams[j].GoalDifference() {
			return simTeams[i].GoalDifference() > simTeams[j].GoalDifference()
		}
		return simTeams[i].GoalsFor > simTeams[j].GoalsFor
	})

	return simTeams[0].Name
}

func (ps *PredictionService) findTeam(teams *[]models.Team, name string) *models.Team {
	for i := range *teams {
		if (*teams)[i].Name == name {
			return &(*teams)[i]
		}
	}
	return nil
}