// frontend/src/utils/gameUtils.js
export function extractIdFromPlayer(p) {
  if (!p || typeof p !== "object") return null;
  return p.ID || p.Id || p.id || p.playerId || p.PlayerID || null;
}
export function extractNameFromPlayer(p) {
  if (!p || typeof p !== "object") return null;
  return p.Name || p.name || p.PlayerName || null;
}
export function extractSymbolFromPlayer(p) {
  if (!p || typeof p !== "object") return null;
  return p.Symbol || p.symbol || p.playerSymbol || null;
}
export function extractTypeFromPlayer(p) {
  if (!p || typeof p !== "object") return null;
  if (typeof p.Type !== "undefined") return p.Type;
  if (typeof p.type !== "undefined") return p.type;
  return null;
}

export function determineCurrentPlayerId(game) {
  if (!game) return null;
  if (game.CurrentTurn && typeof game.CurrentTurn === "string" && game.CurrentTurn.trim() !== "") return game.CurrentTurn;
  if (game.currentTurn && typeof game.currentTurn === "string" && game.currentTurn.trim() !== "") return game.currentTurn;
  if (Array.isArray(game.Players) && game.Players.length > 0) {
    for (const p of game.Players) {
      const id = extractIdFromPlayer(p);
      if (id) return id;
    }
  }
  return null;
}

export function isGameOver(game) {
  if (!game) return false;
  if ((game.WinnerID && game.WinnerID !== "") || (game.winnerID && game.winnerID !== "")) return true;
  if (typeof game.Status !== "undefined" && Number(game.Status) !== 1) return true;
  if (typeof game.status !== "undefined" && Number(game.status) !== 1) return true;
  return false;
}

export function buildBoardFromGame(game) {
  const size = game.BoardSize || game.Board?.length || 3;
  const board = Array.from({ length: size }, () => Array.from({ length: size }, () => null));
  const moves = game.MoveHistory || game.Moves || game.moves || [];
  moves.forEach(m => {
    const row = (typeof m.Row !== "undefined") ? m.Row : m.row;
    const col = (typeof m.Col !== "undefined") ? m.Col : m.col;
    const sym = m.Symbol || m.symbol || m.PlayerSymbol || m.playerSymbol;
    if (typeof row === "number" && typeof col === "number") {
      board[row][col] = sym || (m.PlayerID || m.playerId) || "X";
    }
  });
  return board;
}

// returns array of [r,c] coordinates for the winning line or null if none
export function getWinningLine(board) {
  if (!Array.isArray(board) || board.length === 0) return null;
  const n = board.length;

  const same = (a, b) => a !== "" && a !== null && typeof a !== "undefined" && a === b;

  // check rows
  for (let r = 0; r < n; r++) {
    const first = board[r][0];
    let ok = true;
    for (let c = 1; c < n; c++) {
      if (!same(first, board[r][c])) { ok = false; break; }
    }
    if (ok) return Array.from({length: n}, (_, i) => [r, i]);
  }

  // check cols
  for (let c = 0; c < n; c++) {
    const first = board[0][c];
    let ok = true;
    for (let r = 1; r < n; r++) {
      if (!same(first, board[r][c])) { ok = false; break; }
    }
    if (ok) return Array.from({length: n}, (_, i) => [i, c]);
  }

  // diag top-left -> bottom-right
  {
    const first = board[0][0];
    let ok = true;
    for (let i = 1; i < n; i++) {
      if (!same(first, board[i][i])) { ok = false; break; }
    }
    if (ok) return Array.from({length: n}, (_, i) => [i, i]);
  }

  // anti-diag top-right -> bottom-left
  {
    const first = board[0][n-1];
    let ok = true;
    for (let i = 1; i < n; i++) {
      if (!same(first, board[i][n-1-i])) { ok = false; break; }
    }
    if (ok) return Array.from({length: n}, (_, i) => [i, n-1-i]);
  }

  return null;
}
