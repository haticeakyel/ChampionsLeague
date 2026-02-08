package services

import (
	"errors"
	"sync"

	"league/models"
)

var (
	ErrInvalidTeamCount = errors.New("tournament requires 4 teams")
	ErrTournamentNotInitialized = errors.New("tournament is not initialized")
	ErrAllMatchesPlayed = errors.New("all matches played")
)

type TournamentService struct {
	state           *models.TournamentState
	fixtureGen      *FixtureGenerator
	matchSimulator  *MatchSimulator
	predictionSvc   *PredictionService
	mu              sync.RWMutex
}

func NewTournamentService(
	fixtureGen *FixtureGenerator,
	matchSimulator *MatchSimulator,
	predictionSvc *PredictionService,
) *TournamentService {
	return &TournamentService{
		state:          &models.TournamentState{},
		fixtureGen:     fixtureGen,
		matchSimulator: matchSimulator,
		predictionSvc:  predictionSvc,
	}
}

func (ts *TournamentService) Initialize(teamNames []string, powers []int) (*models.InitializeResponse, error) {
	ts.mu.Lock()
	defer ts.mu.Unlock()

	if len(teamNames) != 4 || len(powers) != 4 {
		return nil, ErrInvalidTeamCount
	}

	teams := make([]models.Team, len(teamNames))
	for i, name := range teamNames {
		teams[i] = models.Team{
			Name:  name,
			Power: powers[i],
		}
	}

	fixtures := ts.fixtureGen.GenerateRoundRobin(teamNames)

	ts.state.Teams = teams
	ts.state.Fixtures = fixtures
	ts.state.CurrentWeek = 0

	return &models.InitializeResponse{
		Status:   "initialized",
		Teams:    teams,
		Fixtures: fixtures,
	}, nil
}

func (ts *TournamentService) PlayNextWeek() ([]models.Team, error) {
	ts.mu.Lock()
	defer ts.mu.Unlock()

	if len(ts.state.Teams) == 0 {
		return nil, ErrTournamentNotInitialized
	}

	if ts.state.CurrentWeek >= len(ts.state.Fixtures) {
		return ts.state.Teams, nil 
	}

	week := &ts.state.Fixtures[ts.state.CurrentWeek]

	for i := range week.Matches {
		match := &week.Matches[i]
		homeTeam := ts.findTeam(match.Home)
		awayTeam := ts.findTeam(match.Away)

		homeScore, awayScore := ts.matchSimulator.SimulateMatch(homeTeam, awayTeam)

		match.HomeScore = homeScore
		match.AwayScore = awayScore
		match.Played = true

		ts.updateMatchResults(homeTeam, awayTeam, homeScore, awayScore)
	}

	ts.state.CurrentWeek++
	return ts.state.Teams, nil
}

func (ts *TournamentService) PlayAllWeeks() ([]models.Team, error) {
	ts.mu.Lock()
	defer ts.mu.Unlock()

	if len(ts.state.Teams) == 0 {
		return nil, ErrTournamentNotInitialized
	}

	for ts.state.CurrentWeek < len(ts.state.Fixtures) {
		week := &ts.state.Fixtures[ts.state.CurrentWeek]

		for i := range week.Matches {
			match := &week.Matches[i]
			homeTeam := ts.findTeam(match.Home)
			awayTeam := ts.findTeam(match.Away)

			homeScore, awayScore := ts.matchSimulator.SimulateMatch(homeTeam, awayTeam)

			match.HomeScore = homeScore
			match.AwayScore = awayScore
			match.Played = true

			ts.updateMatchResults(homeTeam, awayTeam, homeScore, awayScore)
		}

		ts.state.CurrentWeek++
	}

	return ts.state.Teams, nil
}

func (ts *TournamentService) GetPredictions() (models.PredictionResponse, error) {
	ts.mu.RLock()
	defer ts.mu.RUnlock()

	if len(ts.state.Teams) == 0 {
		return nil, ErrTournamentNotInitialized
	}

	return ts.predictionSvc.PredictChampion(
		ts.state.Teams,
		ts.state.Fixtures,
		ts.state.CurrentWeek,
	), nil
}

func (ts *TournamentService) GetState() (*models.TournamentState, error) {
	ts.mu.RLock()
	defer ts.mu.RUnlock()

	if len(ts.state.Teams) == 0 {
		return nil, ErrTournamentNotInitialized
	}

	return ts.state, nil
}

func (ts *TournamentService) Reset() {
	ts.mu.Lock()
	defer ts.mu.Unlock()

	ts.state = &models.TournamentState{}
}

func (ts *TournamentService) findTeam(name string) *models.Team {
	for i := range ts.state.Teams {
		if ts.state.Teams[i].Name == name {
			return &ts.state.Teams[i]
		}
	}
	return nil
}

func (ts *TournamentService) updateMatchResults(homeTeam, awayTeam *models.Team, homeScore, awayScore int) {
	if homeScore > awayScore {
		ts.matchSimulator.UpdateTeamStats(homeTeam, homeScore, awayScore, true, false)
		ts.matchSimulator.UpdateTeamStats(awayTeam, awayScore, homeScore, false, false)
	} else if homeScore < awayScore {
		ts.matchSimulator.UpdateTeamStats(homeTeam, homeScore, awayScore, false, false)
		ts.matchSimulator.UpdateTeamStats(awayTeam, awayScore, homeScore, true, false)
	} else {
		ts.matchSimulator.UpdateTeamStats(homeTeam, homeScore, awayScore, false, true)
		ts.matchSimulator.UpdateTeamStats(awayTeam, awayScore, homeScore, false, true)
	}
}