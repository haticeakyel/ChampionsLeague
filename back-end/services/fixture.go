package services

import "league/models"

type FixtureGenerator struct{}

func NewFixtureGenerator() *FixtureGenerator {
	return &FixtureGenerator{}
}

func (fg *FixtureGenerator) GenerateRoundRobin(teamNames []string) []models.WeekFixtures {
	fixtures := make([]models.WeekFixtures, 0)

	fixtures = append(fixtures, models.WeekFixtures{
		Week: 1,
		Matches: []models.Match{
			{Home: teamNames[0], Away: teamNames[1]},
			{Home: teamNames[2], Away: teamNames[3]},
		},
	})

	fixtures = append(fixtures, models.WeekFixtures{
		Week: 2,
		Matches: []models.Match{
			{Home: teamNames[0], Away: teamNames[2]},
			{Home: teamNames[1], Away: teamNames[3]},
		},
	})

	fixtures = append(fixtures, models.WeekFixtures{
		Week: 3,
		Matches: []models.Match{
			{Home: teamNames[0], Away: teamNames[3]},
			{Home: teamNames[1], Away: teamNames[2]},
		},
	})

	fixtures = append(fixtures, models.WeekFixtures{
		Week: 4,
		Matches: []models.Match{
			{Home: teamNames[1], Away: teamNames[0]},
			{Home: teamNames[3], Away: teamNames[2]},
		},
	})

	fixtures = append(fixtures, models.WeekFixtures{
		Week: 5,
		Matches: []models.Match{
			{Home: teamNames[2], Away: teamNames[0]},
			{Home: teamNames[3], Away: teamNames[1]},
		},
	})

	fixtures = append(fixtures, models.WeekFixtures{
		Week: 6,
		Matches: []models.Match{
			{Home: teamNames[3], Away: teamNames[0]},
			{Home: teamNames[2], Away: teamNames[1]},
		},
	})

	return fixtures
}