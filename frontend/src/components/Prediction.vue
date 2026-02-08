<template>
  <div class="prediction-panel">
    
    <div class="predictions-grid">
      <div 
        v-for="(percentage, team) in sortedPredictions" 
        :key="team"
        class="prediction-card"
        :style="{ animationDelay: `${getIndex(team) * 0.1}s` }"
      >
        <div class="team-info">
          <span class="team-name">{{ team }}</span>
          <span class="percentage" :class="getPercentageClass(percentage)">
            {{ percentage.toFixed(1) }}%
          </span>
        </div>
        
        <div class="probability-bar-container">
          <div 
            class="probability-bar" 
            :style="{ width: `${percentage}%` }"
            :class="getBarClass(percentage)"
          ></div>
        </div>
        
        <div class="likelihood-label">
          {{ getLikelihoodLabel(percentage) }}
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'

const props = defineProps({
  data: {
    type: Object,
    required: true
  }
})

const sortedPredictions = computed(() => {
  const entries = Object.entries(props.data)
  entries.sort((a, b) => b[1] - a[1])
  return Object.fromEntries(entries)
})

function getIndex(team) {
  return Object.keys(sortedPredictions.value).indexOf(team)
}

function getPercentageClass(percentage) {
  if (percentage >= 50) return 'very-high'
  if (percentage >= 30) return 'high'
  if (percentage >= 15) return 'medium'
  return 'low'
}

function getBarClass(percentage) {
  if (percentage >= 50) return 'bar-very-high'
  if (percentage >= 30) return 'bar-high'
  if (percentage >= 15) return 'bar-medium'
  return 'bar-low'
}

function getLikelihoodLabel(percentage) {
  if (percentage >= 60) return 'Very Likely'
  if (percentage >= 40) return 'Likely'
  if (percentage >= 20) return 'Possible'
  if (percentage >= 5) return 'Unlikely'
  return 'Very Unlikely'
}
</script>

<style scoped>

@keyframes slideUp {
  from {
    opacity: 0;
    transform: translateY(30px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}


.predictions-grid {
  display: grid;
  gap: 1.5rem;
  margin-bottom: 2rem;
}

.prediction-card {
  background: rgba(15, 23, 42, 0.6);
  border: 1px solid var(--border);
  border-radius: 12px;
  padding: 1.5rem;
  transition: all 0.3s ease;
  animation: fadeInCard 0.6s ease-out both;
}

@keyframes fadeInCard {
  from {
    opacity: 0;
    transform: scale(0.95);
  }
  to {
    opacity: 1;
    transform: scale(1);
  }
}

.prediction-card:hover {
  transform: translateX(5px);
  border-color: var(--accent);
  box-shadow: 0 10px 30px rgba(34, 197, 94, 0.2);
}

.team-info {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 1rem;
}

.team-name {
  font-size: 1.2rem;
  font-weight: 700;
  color: var(--text-primary);
}

.percentage {
  font-size: 1.8rem;
  font-weight: 700;
  font-family: 'Bebas Neue', sans-serif;
  letter-spacing: 1px;
}

.percentage.very-high {
  color: #22c55e;
  text-shadow: 0 0 20px rgba(34, 197, 94, 0.5);
}

.percentage.high {
  color: #3b82f6;
  text-shadow: 0 0 20px rgba(59, 130, 246, 0.5);
}

.percentage.medium {
  color: #f59e0b;
  text-shadow: 0 0 20px rgba(245, 158, 11, 0.5);
}

.percentage.low {
  color: #94a3b8;
}

.probability-bar-container {
  height: 12px;
  background: var(--primary);
  border-radius: 6px;
  overflow: hidden;
  margin-bottom: 0.75rem;
  box-shadow: inset 0 2px 4px rgba(0, 0, 0, 0.3);
}

.probability-bar {
  height: 100%;
  border-radius: 6px;
  transition: all 1s cubic-bezier(0.4, 0, 0.2, 1);
  position: relative;
  overflow: hidden;
}

.probability-bar::after {
  content: '';
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: linear-gradient(
    90deg,
    transparent,
    rgba(255, 255, 255, 0.3),
    transparent
  );
  animation: shimmer 2s infinite;
}

@keyframes shimmer {
  0% {
    transform: translateX(-100%);
  }
  100% {
    transform: translateX(100%);
  }
}

.bar-very-high {
  background: linear-gradient(90deg, #22c55e 0%, #16a34a 100%);
  box-shadow: 0 0 20px rgba(34, 197, 94, 0.6);
}

.bar-high {
  background: linear-gradient(90deg, #3b82f6 0%, #2563eb 100%);
  box-shadow: 0 0 20px rgba(59, 130, 246, 0.6);
}

.bar-medium {
  background: linear-gradient(90deg, #f59e0b 0%, #d97706 100%);
  box-shadow: 0 0 20px rgba(245, 158, 11, 0.6);
}

.bar-low {
  background: linear-gradient(90deg, #64748b 0%, #475569 100%);
}

.likelihood-label {
  text-align: center;
  font-size: 0.9rem;
  font-weight: 600;
  color: var(--text-secondary);
  text-transform: uppercase;
  letter-spacing: 1px;
}

.info-box {
  display: flex;
  align-items: center;
  gap: 0.75rem;
  padding: 1rem;
  background: rgba(59, 130, 246, 0.1);
  border-left: 3px solid #3b82f6;
  border-radius: 8px;
  color: var(--text-secondary);
  font-size: 0.9rem;
  line-height: 1.5;
}

@media (max-width: 768px) {

  
  .team-name {
    font-size: 1rem;
  }
  
  .percentage {
    font-size: 1.5rem;
  }
}
</style>