const API_URL = 'http://localhost:8080/api/top-games';

async function fetchTopGames() {
  const loading = document.getElementById('loading');
  const error = document.getElementById('error');
  const table = document.getElementById('table');
  const tbody = document.getElementById('tbody');
  const refresh = document.getElementById('refresh-info');

  loading.classList.remove('hidden');
  error.classList.add('hidden');
  table.classList.add('hidden');
  tbody.innerHTML = '';

  try {
    const res = await fetch(API_URL);
    if (!res.ok) throw new Error(String(res.status));

    const data = await res.json();
    loading.classList.add('hidden');

    if (!data || data.length === 0) {
      error.textContent = 'No data available';
      error.classList.remove('hidden');
      return;
    }

    for (const game of data) {
      const tr = document.createElement('tr');
      tr.innerHTML = `
        <td><img class="thumb" src="${escapeAttr(game.thumbnail)}" alt="" loading="lazy"></td>
        <td><div class="game-name">${escapeHtml(game.name)}</div></td>
        <td class="num score">${game.score.toFixed(1)}</td>
        <td class="num">${game.viewers.toLocaleString('fr')}</td>
        <td class="num">${game.streamers.toLocaleString('fr')}</td>
      `;
      tbody.appendChild(tr);
    }

    table.classList.remove('hidden');

    const now = new Date();
    refresh.textContent = now.toLocaleTimeString('fr');

  } catch (err) {
    loading.classList.add('hidden');
    table.classList.add('hidden');
    error.textContent = 'Cannot reach server.\nMake sure StreamScout is running on http://localhost:8080';
    error.classList.remove('hidden');
  }
}

function escapeHtml(text) {
  const d = document.createElement('div');
  d.textContent = text;
  return d.innerHTML;
}

function escapeAttr(text) {
  return text.replace(/"/g, '&quot;').replace(/'/g, '&#39;');
}

document.addEventListener('DOMContentLoaded', () => {
  fetchTopGames();

  const evtSource = new EventSource('http://localhost:8080/api/top-games/stream');
  evtSource.addEventListener('refresh', () => {
    fetchTopGames();
  });
  evtSource.onerror = () => {
    // will auto-reconnect
  };
});
