import { ref } from 'vue'
import * as api from '../api'

export function useTournament() {
  const initialized = ref(false)
  const simulationStarted = ref(false)
  const teams = ref([])
  const fixtures = ref([])
  const currentWeek = ref(0)
  const prediction = ref(null)

  async function initialize(setupTeams) {
    const data = await api.initializeTournament(
      setupTeams.map(t => t.name),
      setupTeams.map(t => t.power)
    )
    teams.value = data.teams
    fixtures.value = data.fixtures
    initialized.value = true
  }

  async function playNextWeek() {
    teams.value = await api.playWeek()
    await syncState()
  }

  async function playAllWeeks() {
    teams.value = await api.playAll()
    await syncState()
    prediction.value = await api.fetchPrediction()
  }

  async function syncState() {
    const state = await api.fetchState()
    teams.value = state.teams
    fixtures.value = state.fixtures
    currentWeek.value = state.currentWeek

    if (currentWeek.value >= 4) {
      prediction.value = await api.fetchPrediction()
    }
  }

  async function reset() {
    await api.resetTournament()
    initialized.value = false
    simulationStarted.value = false
    teams.value = []
    fixtures.value = []
    currentWeek.value = 0
    prediction.value = null
  }

  return {
    initialized,
    simulationStarted,
    teams,
    fixtures,
    currentWeek,
    prediction,
    initialize,
    playNextWeek,
    playAllWeeks,
    reset,
    syncState
  }
}