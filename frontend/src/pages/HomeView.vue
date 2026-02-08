<template>
  <div class="content-wrapper">
    
    <section v-if="!initialized" class="setup-section">
      <div class="setup-card">
        <h2>Tournament Teams</h2>
        <p class="section-description">Configure your tournament teams and their strengths</p>
        
        <div class="teams-grid">
          <div v-for="(team, index) in setupTeams" :key="index" class="team-input-row">
            <div class="team-number">{{ index + 1 }}</div>
            <input 
              v-model="team.name" 
              placeholder="Team Name" 
              class="team-input"
              :class="{ 'filled': team.name }"
            />
            <div class="power-control">
              <label>Strength</label>
              <input 
                type="range" 
                v-model.number="team.power" 
                min="50" 
                max="95" 
                class="power-slider"
              />
              <span class="power-value">{{ team.power }}</span>
            </div>
          </div>
        </div>
        
        <button @click="generateFixtures" class="btn btn-primary btn-large">
          Generate Fixtures
        </button>
      </div>
    </section>

    <section v-if="fixtures.length > 0 && !simulationStarted" class="fixtures-section">
      <div class="fixtures-card">
        <h2>Generated Fixtures</h2>
        <p class="section-description">6-week round-robin tournament schedule</p>
        
        <div class="weeks-grid">
          <div v-for="week in fixtures" :key="week.week" class="week-card">
            <div class="week-header">Week {{ week.week }}</div>
            <div class="matches-list">
              <div v-for="(match, idx) in week.matches" :key="idx" class="match-item">
                <span class="team-name">{{ match.home }}</span>
                <span class="vs-divider">vs</span>
                <span class="team-name">{{ match.away }}</span>
              </div>
            </div>
          </div>
        </div>
        
        <button @click="startSimulation" class="btn btn-success btn-large">
          Start Simulation
        </button>
      </div>
    </section>

    <section v-if="simulationStarted" class="simulation-section">
      
      <div class="controls-bar">
        <button 
          @click="playNextWeek" 
          class="btn btn-primary"
          :disabled="currentWeek >= 6"
        >
          Play Next Week
        </button>
        
        <button 
          @click="playAllWeeks" 
          class="btn btn-secondary"
          :disabled="currentWeek >= 6"
        >
          Play All Weeks
        </button>
        
        <button @click="resetSimulation" class="btn btn-danger">
          Reset Data
        </button>
      </div>

      <div class="current-week-display" v-if="currentWeek > 0 && currentWeek <= 6">
        <h3>Week {{ currentWeek }} Results</h3>
        <div class="week-matches">
          <div 
            v-for="(match, idx) in fixtures[currentWeek - 1].matches" 
            :key="idx" 
            class="result-match"
            :class="{ 'played': match.played }"
          >
            <div class="match-team home">{{ match.home }}</div>
            <div class="match-score">
              <span v-if="match.played" class="score">
                {{ match.homeScore }} - {{ match.awayScore }}
              </span>
              <span v-else class="vs">VS</span>
            </div>
            <div class="match-team away">{{ match.away }}</div>
          </div>
        </div>
      </div>

      <div class="table-section">
        <h2>League Table</h2>
        <LeagueTable :teams="teams" />
      </div>

      <div v-if="currentWeek >= 4 && prediction" class="prediction-section">
        <Prediction :data="prediction" />
      </div>

    </section>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { api } from '../api.js'
import Prediction from '../components/Prediction.vue'
import LeagueTable from '../components/LeagueTable.vue'

const initialized = ref(false)
const simulationStarted = ref(false)
const setupTeams = ref([
  { name: 'Liverpool', power: 90 },
  { name: 'Manchester City', power: 88 },
  { name: 'Chelsea', power: 78 },
  { name: 'Arsenal', power: 75 }
])

const teams = ref([])
const fixtures = ref([])
const currentWeek = ref(0)
const prediction = ref(null)

async function generateFixtures() {
  try {
    const data = await api.initialize(
      setupTeams.value.map(t => t.name),
      setupTeams.value.map(t => t.power)
    )
    
    teams.value = data.teams
    fixtures.value = data.fixtures
    initialized.value = true
  } catch (error) {
    console.error('Error:', error)
    alert('Failed to connect to backend. Make sure the Go server is running on port 8080.')
  }
}

async function startSimulation() {
  simulationStarted.value = true
  await fetchState()
}

async function playNextWeek() {
  try {
    teams.value = await api.playWeek()
    await fetchState()
    
    if (currentWeek.value >= 4) {
      await fetchPrediction()
    }
  } catch (error) {
    console.error('Error:', error)
  }
}

async function playAllWeeks() {
  try {
    teams.value = await api.playAll()
    await fetchState()
    await fetchPrediction()
  } catch (error) {
    console.error('Error:', error)
  }
}

async function fetchState() {
  try {
    const data = await api.getState()
    teams.value = data.teams
    fixtures.value = data.fixtures
    currentWeek.value = data.currentWeek
  } catch (error) {
    console.error('Error:', error)
  }
}

async function fetchPrediction() {
  try {
    prediction.value = await api.getPredictions()
  } catch (error) {
    console.error('Error:', error)
  }
}

async function resetSimulation() {
  if (!confirm('Are you sure you want to reset all data?')) return
  
  try {
    await api.reset()
    initialized.value = false
    simulationStarted.value = false
    teams.value = []
    fixtures.value = []
    currentWeek.value = 0
    prediction.value = null
  } catch (error) {
    console.error('Error:', error)
  }
}
</script>

<style scoped>
.content-wrapper {
  max-width: 1400px;
  margin: 0 auto;
  padding: 2rem 1rem;
}

.setup-section {
  animation: fadeInUp 0.6s ease-out;
}

@keyframes fadeInUp {
  from {
    opacity: 0;
    transform: translateY(20px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

.setup-card, .fixtures-card {
  background: var(--card-bg);
  border-radius: 16px;
  padding: 2.5rem;
  border: 1px solid var(--border);
  box-shadow: 0 20px 60px rgba(0, 0, 0, 0.3);
}

.setup-card h2, .fixtures-card h2 {
  font-family: 'Bebas Neue', sans-serif;
  font-size: 2rem;
  margin-bottom: 0.5rem;
  letter-spacing: 1px;
  color: var(--accent);
}

.section-description {
  color: var(--text-secondary);
  margin-bottom: 2rem;
  font-size: 0.95rem;
}

.teams-grid {
  display: grid;
  gap: 1.5rem;
  margin-bottom: 2rem;
}

.team-input-row {
  display: grid;
  grid-template-columns: 40px 1fr 200px;
  gap: 1rem;
  align-items: center;
  padding: 1rem;
  background: rgba(15, 23, 42, 0.5);
  border-radius: 12px;
  border: 1px solid transparent;
  transition: all 0.3s ease;
}

.team-input-row:hover {
  border-color: var(--accent);
  transform: translateX(5px);
}

.team-number {
  width: 40px;
  height: 40px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--accent);
  color: var(--primary);
  border-radius: 50%;
  font-weight: 700;
  font-size: 1.1rem;
}

.team-input {
  background: var(--primary-light);
  border: 2px solid var(--border);
  border-radius: 8px;
  padding: 0.75rem 1rem;
  color: var(--text-primary);
  font-size: 1rem;
  font-family: 'Outfit', sans-serif;
  transition: all 0.3s ease;
}

.team-input:focus {
  outline: none;
  border-color: var(--accent);
  background: var(--primary);
}

.team-input.filled {
  border-color: var(--accent);
}

.power-control {
  display: flex;
  align-items: center;
  gap: 0.75rem;
}

.power-control label {
  font-size: 0.85rem;
  color: var(--text-secondary);
  font-weight: 600;
  min-width: 60px;
}

.power-slider {
  flex: 1;
  height: 6px;
  border-radius: 3px;
  background: var(--border);
  outline: none;
  -webkit-appearance: none;
}

.power-slider::-webkit-slider-thumb {
  -webkit-appearance: none;
  width: 18px;
  height: 18px;
  border-radius: 50%;
  background: var(--accent);
  cursor: pointer;
  transition: all 0.2s ease;
}

.power-slider::-webkit-slider-thumb:hover {
  transform: scale(1.2);
  background: var(--accent-hover);
}

.power-value {
  min-width: 35px;
  text-align: right;
  font-weight: 700;
  color: var(--accent);
  font-size: 1.1rem;
}

.btn {
  padding: 0.75rem 1.5rem;
  border: none;
  border-radius: 8px;
  font-size: 1rem;
  font-weight: 600;
  font-family: 'Outfit', sans-serif;
  cursor: pointer;
  transition: all 0.3s ease;
  display: inline-flex;
  align-items: center;
  gap: 0.5rem;
  text-transform: uppercase;
  letter-spacing: 0.5px;
}

.btn-large {
  padding: 1rem 2rem;
  font-size: 1.1rem;
  width: 100%;
  justify-content: center;
}

.btn-primary {
  background: var(--accent);
  color: var(--primary);
}

.btn-primary:hover:not(:disabled) {
  background: var(--accent-hover);
  transform: translateY(-2px);
  box-shadow: 0 10px 30px rgba(34, 197, 94, 0.3);
}

.btn-secondary {
  background: #3b82f6;
  color: white;
}

.btn-secondary:hover:not(:disabled) {
  background: #2563eb;
  transform: translateY(-2px);
  box-shadow: 0 10px 30px rgba(59, 130, 246, 0.3);
}

.btn-success {
  background: linear-gradient(135deg, #22c55e 0%, #16a34a 100%);
  color: white;
}

.btn-success:hover {
  transform: translateY(-2px);
  box-shadow: 0 10px 40px rgba(34, 197, 94, 0.4);
}

.btn-danger {
  background: var(--danger);
  color: white;
}

.btn-danger:hover {
  background: #dc2626;
  transform: translateY(-2px);
  box-shadow: 0 10px 30px rgba(239, 68, 68, 0.3);
}

.btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
  transform: none !important;
}

.fixtures-section {
  animation: fadeInUp 0.6s ease-out;
}

.weeks-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(280px, 1fr));
  gap: 1.5rem;
  margin-bottom: 2rem;
}

.week-card {
  background: rgba(15, 23, 42, 0.6);
  border: 1px solid var(--border);
  border-radius: 12px;
  overflow: hidden;
  transition: all 0.3s ease;
}

.week-card:hover {
  transform: translateY(-5px);
  border-color: var(--accent);
  box-shadow: 0 10px 30px rgba(34, 197, 94, 0.2);
}

.week-header {
  background: var(--accent);
  color: var(--primary);
  padding: 0.75rem 1rem;
  font-weight: 700;
  font-size: 1.1rem;
  text-align: center;
  text-transform: uppercase;
  letter-spacing: 1px;
}

.matches-list {
  padding: 1rem;
}

.match-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0.75rem;
  margin-bottom: 0.5rem;
  background: var(--primary-light);
  border-radius: 8px;
  font-size: 0.9rem;
}

.match-item:last-child {
  margin-bottom: 0;
}

.vs-divider {
  color: var(--text-secondary);
  font-weight: 700;
  font-size: 0.8rem;
}

.simulation-section {
  animation: fadeInUp 0.6s ease-out;
}

.controls-bar {
  display: flex;
  gap: 1rem;
  margin-bottom: 2rem;
  flex-wrap: wrap;
}

.controls-bar .btn {
  flex: 1;
  min-width: 150px;
}

.current-week-display {
  background: var(--card-bg);
  border: 2px solid var(--accent);
  border-radius: 16px;
  padding: 2rem;
  margin-bottom: 2rem;
  animation: slideIn 0.5s ease-out;
}

@keyframes slideIn {
  from {
    opacity: 0;
    transform: scale(0.95);
  }
  to {
    opacity: 1;
    transform: scale(1);
  }
}

.current-week-display h3 {
  font-family: 'Bebas Neue', sans-serif;
  font-size: 1.8rem;
  color: var(--accent);
  margin-bottom: 1.5rem;
  text-align: center;
  letter-spacing: 1px;
}

.week-matches {
  display: grid;
  gap: 1rem;
}

.result-match {
  display: grid;
  grid-template-columns: 1fr auto 1fr;
  align-items: center;
  gap: 1rem;
  padding: 1.5rem;
  background: rgba(15, 23, 42, 0.5);
  border-radius: 12px;
  border: 2px solid var(--border);
  transition: all 0.3s ease;
}

.result-match.played {
  border-color: var(--accent);
  background: rgba(34, 197, 94, 0.1);
}

.match-team {
  font-weight: 600;
  font-size: 1.1rem;
}

.match-team.home {
  text-align: right;
}

.match-team.away {
  text-align: left;
}

.match-score {
  display: flex;
  align-items: center;
  justify-content: center;
  min-width: 100px;
}

.score {
  background: var(--accent);
  color: var(--primary);
  padding: 0.5rem 1rem;
  border-radius: 8px;
  font-weight: 700;
  font-size: 1.3rem;
  letter-spacing: 2px;
}

.vs {
  color: var(--text-secondary);
  font-weight: 700;
  font-size: 0.9rem;
}

.table-section {
  background: var(--card-bg);
  border-radius: 16px;
  padding: 2rem;
  margin-bottom: 2rem;
  border: 1px solid var(--border);
}

.table-section h2 {
  font-family: 'Bebas Neue', sans-serif;
  font-size: 2rem;
  margin-bottom: 1.5rem;
  letter-spacing: 1px;
  color: var(--accent);
}

@media (max-width: 768px) {
  .team-input-row {
    grid-template-columns: 1fr;
    gap: 0.75rem;
  }
  
  .controls-bar {
    flex-direction: column;
  }
  
  .controls-bar .btn {
    width: 100%;
  }
  
  .result-match {
    grid-template-columns: 1fr;
    text-align: center;
  }
  
  .match-team.home,
  .match-team.away {
    text-align: center;
  }
  
  .weeks-grid {
    grid-template-columns: 1fr;
  }
}
</style>