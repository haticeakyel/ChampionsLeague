<template>
  <div class="app-container">
    <Header />
    <HomeView />
  </div>
</template>

<script setup>
import Header from './components/Header.vue';
import HomeView from './pages/HomeView.vue';

</script>

<style>
@import url('https://fonts.googleapis.com/css2?family=Bebas+Neue&family=Outfit:wght@300;400;600;700&display=swap');

:root {
  --primary: #0f172a;
  --primary-light: #1e293b;
  --accent: #22c55e;
  --accent-hover: #16a34a;
  --danger: #ef4444;
  --text-primary: #f8fafc;
  --text-secondary: #94a3b8;
  --border: #334155;
  --card-bg: #1e293b;
}

* {
  margin: 0;
  padding: 0;
  box-sizing: border-box;
}

body {
  font-family: 'Outfit', sans-serif;
  background: var(--primary);
  color: var(--text-primary);
  min-height: 100vh;
  line-height: 1.6;
}

.app-container {
  min-height: 100vh;
  padding-bottom: 4rem;
}
</style>

<style>
@import url('https://fonts.googleapis.com/css2?family=Bebas+Neue&family=Outfit:wght@300;400;600;700&display=swap');

:root {
  --primary: #0f172a;
  --primary-light: #1e293b;
  --accent: #22c55e;
  --accent-hover: #16a34a;
  --danger: #ef4444;
  --text-primary: #f8fafc;
  --text-secondary: #94a3b8;
  --border: #334155;
  --card-bg: #1e293b;
}

* {
  margin: 0;
  padding: 0;
  box-sizing: border-box;
}

body {
  font-family: 'Outfit', sans-serif;
  background: var(--primary);
  color: var(--text-primary);
  min-height: 100vh;
  line-height: 1.6;
}

.app-container {
  min-height: 100vh;
  padding-bottom: 4rem;
}

.header-section {
  position: relative;
  text-align: center;
  padding: 3rem 1rem;
  overflow: hidden;
  background: linear-gradient(135deg, #1e293b 0%, #0f172a 100%);
  border-bottom: 2px solid var(--accent);
}

.animated-bg {
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: 
    radial-gradient(circle at 20% 50%, rgba(34, 197, 94, 0.1) 0%, transparent 50%),
    radial-gradient(circle at 80% 80%, rgba(59, 130, 246, 0.1) 0%, transparent 50%);
  animation: pulse 8s ease-in-out infinite;
}

@keyframes pulse {
  0%, 100% { opacity: 0.5; }
  50% { opacity: 1; }
}

.main-title {
  position: relative;
  font-family: 'Bebas Neue', sans-serif;
  font-size: 3.5rem;
  margin-bottom: 0.5rem;
  letter-spacing: 2px;
  text-transform: uppercase;
  background: linear-gradient(135deg, #22c55e 0%, #3b82f6 100%);
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
  background-clip: text;
  animation: slideDown 0.8s ease-out;
}

.trophy-icon {
  display: inline-block;
  font-size: 3rem;
  margin-right: 1rem;
  animation: bounce 2s infinite;
}

@keyframes bounce {
  0%, 100% { transform: translateY(0); }
  50% { transform: translateY(-10px); }
}

@keyframes slideDown {
  from {
    opacity: 0;
    transform: translateY(-30px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

.subtitle {
  position: relative;
  color: var(--text-secondary);
  font-size: 1.1rem;
  font-weight: 300;
  letter-spacing: 1px;
  animation: fadeIn 1s ease-out 0.3s both;
}

@keyframes fadeIn {
  from { opacity: 0; }
  to { opacity: 1; }
}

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

.btn-icon {
  font-size: 1.2rem;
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
  .main-title {
    font-size: 2.5rem;
  }
  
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