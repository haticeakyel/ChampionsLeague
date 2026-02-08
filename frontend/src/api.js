const API_BASE = 'http://localhost:8080/league';

export const api = {
  async initialize(teams, powers) {
    const res = await fetch(`${API_BASE}/initialize`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ teams, powers })
    });
    return res.json();
  },

  async playWeek() {
    const res = await fetch(`${API_BASE}/play-week`, { method: 'POST' });
    return res.json();
  },

  async playAll() {
    const res = await fetch(`${API_BASE}/play-all`, { method: 'POST' });
    return res.json();
  },

  async getState() {
    const res = await fetch(`${API_BASE}/state`);
    return res.json();
  },

  async getPredictions() {
    const res = await fetch(`${API_BASE}/predict`);
    return res.json();
  },

  async reset() {
    const res = await fetch(`${API_BASE}/reset`, { method: 'POST' });
    return res.json();
  }
};