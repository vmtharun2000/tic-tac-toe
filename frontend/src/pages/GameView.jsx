import React from "react";
import { useParams, useNavigate } from "react-router-dom";
import Board from "../components/Board";
import WinnerBanner from "../components/WinnerBanner";
// PlayersPanel removed
import useGame from "../hooks/useGame";
import { extractIdFromPlayer, extractNameFromPlayer, extractSymbolFromPlayer, extractTypeFromPlayer, buildBoardFromGame, determineCurrentPlayerId, isGameOver } from "../utils/gameUtils";

export default function GameView() {
  const { id } = useParams();
  const navigate = useNavigate();
  const {
    game, fetchGame, doMakeMove, doTriggerAI, doUndo,
    loadingMove, aiThinking, err, setErr
  } = useGame(id);

  if (!game) return <div>Loading...</div>;

  const board = game.Board || game.board || (game.State && game.State.Board) || buildBoardFromGame(game);
  const finished = isGameOver(game);
  const winningLine = computeWinningLineFromBoard(board);
  const resultText = (() => {
    const wid = game.WinnerID || game.winnerID || "";
    if (wid && wid !== "") {
      const w = Array.isArray(game.Players) ? game.Players.find(p => extractIdFromPlayer(p) === wid) : null;
      const name = w ? (extractNameFromPlayer(w) || "player") : wid;
      const sym = w ? (extractSymbolFromPlayer(w) || "") : "";
      return `${name} wins ${sym ? `(${sym})` : ""}!`;
    }
    if (typeof game.Status !== "undefined" && Number(game.Status) !== 1) return "Draw!";
    if (typeof game.status !== "undefined" && Number(game.status) !== 1) return "Draw!";
    return null;
  })();

  const onCellClick = async (r, c) => {
    try {
      const playerId = determineCurrentPlayerId(game);
      if (!playerId) throw new Error("No player id available");
      const playerObj = Array.isArray(game.Players) ? game.Players.find(p => extractIdFromPlayer(p) === playerId) : null;
      if (playerObj && extractTypeFromPlayer(playerObj) === 1) throw new Error("Current player is AI");

      await doMakeMove({ row: r, col: c, playerId });
      const aiOpp = (Array.isArray(game.Players) ? game.Players.find(p => extractIdFromPlayer(p) !== playerId && extractTypeFromPlayer(p) === 1) : null);
      if (aiOpp) {
        await doTriggerAI({
          ID: extractIdFromPlayer(aiOpp),
          Name: extractNameFromPlayer(aiOpp) || "AI",
          Symbol: extractSymbolFromPlayer(aiOpp) || "",
          Type: extractTypeFromPlayer(aiOpp),
          Difficulty: aiOpp.Difficulty || aiOpp.difficulty || ""
        });
      }
    } catch (e) {
      setErr(e.message || String(e));
    }
  };

  const onUndo = async () => {
    const moves = game.MoveHistory || game.Moves || game.moves || [];
    if (!moves || moves.length === 0) { setErr("No moves to undo"); return; }
    const last = moves[moves.length - 1];
    const lastPlayerID = last.PlayerID || last.playerId || last.PlayerId;
    const playerObj = Array.isArray(game.Players) ? game.Players.find(p => extractIdFromPlayer(p) === lastPlayerID) : null;
    if (!playerObj) { setErr("Player not found"); return; }
    await doUndo({
      ID: extractIdFromPlayer(playerObj),
      Name: extractNameFromPlayer(playerObj),
      Symbol: extractSymbolFromPlayer(playerObj),
      Type: extractTypeFromPlayer(playerObj),
      Difficulty: playerObj.Difficulty || playerObj.difficulty || ""
    });
  };

  const playAgain = () => {
    const playersToSave = (Array.isArray(game.Players) ? game.Players.map(p => ({
      ID: p.ID || p.Id || p.id,
      Name: p.Name || p.name,
      Symbol: p.Symbol || p.symbol,
      Type: typeof p.Type !== 'undefined' ? p.Type : p.type,
      Difficulty: p.Difficulty || p.difficulty || ""
    })) : []);
    try { localStorage.setItem("ttt_last_players", JSON.stringify(playersToSave)); } catch { }
    navigate("/create", { state: { prefillPlayers: playersToSave, prefillBoardSize: game.BoardSize || game.BoardSize } });
  };

  return (
    <div className="page-container">
      <div className="page-card">

        <h3>Game {game.ID || game.id || id}</h3>

        {finished ? (
          <WinnerBanner resultText={resultText} onPlayAgain={playAgain} onBackToList={() => navigate("/games")} />
        ) : (
          <div>Status: {typeof game.Status !== "undefined" ? game.Status : game.status}</div>
        )}

        <div style={{ marginTop: 12 }}>
          <Board board={board} onClick={onCellClick} disabled={finished || loadingMove} winningLine={winningLine} />
        </div>

        <div style={{ marginTop: 12 }}>
          <button onClick={onUndo} disabled={finished || loadingMove || aiThinking}>
            Undo
          </button>
          {aiThinking && <span style={{ marginLeft: 12 }}>AI is thinking...</span>}
        </div>
      </div>
    </div>

  );
}

// return array of coords e.g. [[0,0],[1,1],[2,2]] or null if none
function computeWinningLineFromBoard(board) {
  if (!board || !Array.isArray(board)) return null;
  const n = board.length;
  // rows
  for (let r = 0; r < n; r++) {
    const first = board[r][0];
    if (first === "" || first == null) continue;
    let all = true;
    for (let c = 1; c < n; c++) {
      if (board[r][c] !== first) { all = false; break; }
    }
    if (all) return Array.from({ length: n }, (_, i) => [r, i]);
  }
  // cols
  for (let c = 0; c < n; c++) {
    const first = board[0][c];
    if (first === "" || first == null) continue;
    let all = true;
    for (let r = 1; r < n; r++) {
      if (board[r][c] !== first) { all = false; break; }
    }
    if (all) return Array.from({ length: n }, (_, i) => [i, c]);
  }
  // main diag
  {
    const first = board[0][0];
    if (!(first === "" || first == null)) {
      let all = true;
      for (let i = 1; i < n; i++) if (board[i][i] !== first) { all = false; break; }
      if (all) return Array.from({ length: n }, (_, i) => [i, i]);
    }
  }
  // anti diag
  {
    const first = board[0][n - 1];
    if (!(first === "" || first == null)) {
      let all = true;
      for (let i = 1; i < n; i++) if (board[i][n - 1 - i] !== first) { all = false; break; }
      if (all) return Array.from({ length: n }, (_, i) => [i, n - 1 - i]);
    }
  }
  return null;
}
