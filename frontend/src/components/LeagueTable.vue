<template>
  <div class="league-table-container">
    <table class="league-table">
      <thead>
        <tr>
          <th class="pos-col">#</th>
          <th class="team-col">Team</th>
          <th>P</th>
          <th>W</th>
          <th>D</th>
          <th>L</th>
          <th>GF</th>
          <th>GA</th>
          <th>GD</th>
          <th class="pts-col">Pts</th>
        </tr>
      </thead>
      <tbody>
        <tr 
          v-for="(team, index) in sortedTeams" 
          :key="team.name"
          :class="getRowClass(index)"
          class="team-row"
        >
          <td class="pos-col">
            <span class="position-badge" :class="getPositionClass(index)">
              {{ index + 1 }}
            </span>
          </td>
          <td class="team-col">
            <span class="team-name">{{ team.name }}</span>
          </td>
          <td>{{ team.played }}</td>
          <td>{{ team.won }}</td>
          <td>{{ team.draw }}</td>
          <td>{{ team.lost }}</td>
          <td>{{ team.goalsFor }}</td>
          <td>{{ team.goalsAgainst }}</td>
          <td :class="getGDClass(team)">
            {{ getGoalDifference(team) }}
          </td>
          <td class="pts-col">
            <span class="points-badge">{{ team.points }}</span>
          </td>
        </tr>
      </tbody>
    </table>
  </div>
</template>

<script setup>
import { computed } from 'vue'

const props = defineProps({
  teams: {
    type: Array,
    required: true
  }
})

const sortedTeams = computed(() => {
  return [...props.teams].sort((a, b) => {
    if (b.Points !== a.Points) return b.Points - a.Points
    const gdA = a.GoalsFor - a.GoalsAgainst
    const gdB = b.GoalsFor - b.GoalsAgainst
    if (gdB !== gdA) return gdB - gdA
    if (b.GoalsFor !== a.GoalsFor) return b.GoalsFor - a.GoalsFor
    return a.Name.localeCompare(b.Name)
  })
})

function getGoalDifference(team) {
  const gd = team.goalsFor - team.goalsAgainst
  return gd > 0 ? `+${gd}` : gd.toString()
}

function getGDClass(team) {
  const gd = team.GoalsFor - team.GoalsAgainst
  if (gd > 0) return 'gd-positive'
  if (gd < 0) return 'gd-negative'
  return 'gd-neutral'
}

function getRowClass(index) {
  if (index === 0) return 'first-place'
  if (index === 1) return 'second-place'
  return ''
}

function getPositionClass(index) {
  if (index === 0) return 'gold'
  if (index === 1) return 'silver'
  if (index === 2) return 'bronze'
  return ''
}
</script>

<style scoped>
.league-table-container {
  overflow-x: auto;
  border-radius: 12px;
  box-shadow: 0 10px 40px rgba(0, 0, 0, 0.2);
}

.league-table {
  width: 100%;
  border-collapse: collapse;
  background: var(--primary-light);
  font-size: 0.95rem;
}

.league-table thead {
  background: linear-gradient(135deg, #1e293b 0%, #0f172a 100%);
  border-bottom: 2px solid var(--accent);
}

.league-table th {
  padding: 1rem 0.75rem;
  text-align: center;
  font-weight: 700;
  text-transform: uppercase;
  letter-spacing: 0.5px;
  font-size: 0.85rem;
  color: var(--text-secondary);
}

.league-table th.team-col {
  text-align: left;
  padding-left: 1.5rem;
}

.league-table th.pts-col {
  color: var(--accent);
}

.team-row {
  border-bottom: 1px solid var(--border);
  transition: all 0.3s ease;
  animation: fadeInRow 0.5s ease-out both;
}

.team-row:nth-child(1) { animation-delay: 0.1s; }
.team-row:nth-child(2) { animation-delay: 0.2s; }
.team-row:nth-child(3) { animation-delay: 0.3s; }
.team-row:nth-child(4) { animation-delay: 0.4s; }

@keyframes fadeInRow {
  from {
    opacity: 0;
    transform: translateX(-20px);
  }
  to {
    opacity: 1;
    transform: translateX(0);
  }
}

.team-row:hover {
  background: rgba(34, 197, 94, 0.1);
  transform: translateX(5px);
}

.team-row.first-place {
  background: rgba(34, 197, 94, 0.15);
  border-left: 4px solid #22c55e;
}

.team-row.second-place {
  background: rgba(59, 130, 246, 0.1);
  border-left: 4px solid #3b82f6;
}

.league-table td {
  padding: 1rem 0.75rem;
  text-align: center;
  color: var(--text-primary);
  font-weight: 500;
}

.pos-col {
  width: 60px;
}

.team-col {
  text-align: left !important;
  padding-left: 1.5rem !important;
  font-weight: 600;
  min-width: 180px;
}

.position-badge {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 32px;
  height: 32px;
  border-radius: 8px;
  background: var(--border);
  color: var(--text-primary);
  font-weight: 700;
  font-size: 0.9rem;
}

.position-badge.gold {
  background: linear-gradient(135deg, #fbbf24 0%, #f59e0b 100%);
  color: #0f172a;
  box-shadow: 0 4px 12px rgba(251, 191, 36, 0.4);
}

.position-badge.silver {
  background: linear-gradient(135deg, #e5e7eb 0%, #9ca3af 100%);
  color: #0f172a;
  box-shadow: 0 4px 12px rgba(156, 163, 175, 0.4);
}

.position-badge.bronze {
  background: linear-gradient(135deg, #f97316 0%, #ea580c 100%);
  color: white;
  box-shadow: 0 4px 12px rgba(249, 115, 22, 0.4);
}

.team-name {
  font-size: 1rem;
}

.gd-positive {
  color: #22c55e;
  font-weight: 700;
}

.gd-negative {
  color: #ef4444;
  font-weight: 700;
}

.gd-neutral {
  color: var(--text-secondary);
}

.points-badge {
  display: inline-block;
  background: var(--accent);
  color: var(--primary);
  padding: 0.35rem 0.75rem;
  border-radius: 6px;
  font-weight: 700;
  font-size: 1rem;
  min-width: 40px;
}

.pts-col {
  width: 80px;
}

@media (max-width: 768px) {
  .league-table {
    font-size: 0.85rem;
  }
  
  .league-table th,
  .league-table td {
    padding: 0.75rem 0.5rem;
  }
  
  .team-col {
    min-width: 140px;
  }
  
  .position-badge {
    width: 28px;
    height: 28px;
    font-size: 0.8rem;
  }
}
</style>