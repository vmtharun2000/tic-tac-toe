// E:\golang\tictactoe\frontend\src\api\client.js
const API_BASE = import.meta.env.VITE_API_URL || '';

async function request(path, opts = {}) {
  const url = `${API_BASE}/games${path}`;
  const res = await fetch(url, {
    headers: { "Content-Type": "application/json" },
    ...opts,
  });

  const text = await res.text();
  let data;
  try { data = text ? JSON.parse(text) : null; } catch (e) { data = text; }

  if (!res.ok) {
    const err = (data && data.error) || data || res.statusText;
    throw new Error(err);
  }
  return data;
}

export const createGame = (payload) => request("", { method: "POST", body: JSON.stringify(payload) });
export const listGames = () => request("", { method: "GET" });
export const getGame = (id) => request(`/${id}`, { method: "GET" });
export const makeMove = (id, move) => request(`/${id}/move`, { method: "POST", body: JSON.stringify(move) });
export const undoMove = (id, player) => {
  // ensure PascalCase keys in payload for backend
  const playerPayload = {
    ID: player.ID || player.id || player.Id,
    Name: player.Name || player.name,
    Symbol: player.Symbol || player.symbol,
    Type: (typeof player.Type !== 'undefined') ? player.Type : player.type,
    Difficulty: player.Difficulty || player.difficulty || ""
  };
  return request(`/${id}/undo`, { method: "POST", body: JSON.stringify({ player: playerPayload }) });
};


/*
  triggerAIMove: Best-effort function to tell backend to compute+apply AI move.
  Strategy:
    1) Try POST /games/:id/ai with { player } (common pattern)
    2) Try POST /games/:id/ai-move with { player }
    3) Try POST /games/:id/move with only { playerId } (if backend accepts missing coords for AI)
    4) If none worked (e.g., 404), return a rejection so frontend can fallback to polling GET /games/:id
*/
export async function triggerAIMove(gameId, playerObj) {
  // attempt 1: /games/:id/ai
  const candidates = [
    { path: `/${gameId}/ai`, body: { player: playerObj } },
    { path: `/${gameId}/ai-move`, body: { player: playerObj } },
    // Some backends accept a move request without row/col for AI; try that
    { path: `/${gameId}/move`, body: { playerId: playerObj?.ID || playerObj?.id || playerObj?.playerId } },
  ];

  for (const c of candidates) {
    try {
      const url = `${API_BASE}/games${c.path}`;
      const res = await fetch(url, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(c.body),
      });
      // treat success (200/201/204) as applied AI move
      if (res.ok) {
        let text = await res.text();
        try {
          return text ? JSON.parse(text) : null;
        } catch {
          return text;
        }
      } else {
        // If 404, continue to next candidate; for 4xx/5xx, throw to let caller decide
        if (res.status === 404) {
          continue;
        }
        const txt = await res.text();
        let d;
        try { d = txt ? JSON.parse(txt) : txt; } catch { d = txt; }
        throw new Error(d?.error || d || res.statusText);
      }
    } catch (err) {
      // if network error, rethrow to caller to handle
      // But for 404 we already continued; other errors propagate
      if (err && err.message && err.message.includes('404')) {
        continue;
      }
      // rethrow other errors (server returned 400/500 etc.)
      throw err;
    }
  }

  // none of the candidate endpoints worked
  throw new Error("AI endpoint not found (tried /ai, /ai-move, fallback /move).");
}
