// frontend/src/hooks/useGame.js
import { useEffect, useState, useRef } from "react";
import { getGame, makeMove, triggerAIMove, undoMove } from "../api/client";
import { determineCurrentPlayerId, isGameOver } from "../utils/gameUtils";

export default function useGame(gameId, pollInterval = 2000) {
  const [game, setGame] = useState(null);
  const [loadingMove, setLoadingMove] = useState(false);
  const [aiThinking, setAiThinking] = useState(false);
  const [err, setErr] = useState(null);
  const pollRef = useRef(null);

  const fetchGame = async () => {
    try {
      const g = await getGame(gameId);
      setGame(g);
    } catch (e) {
      setErr(e.message || String(e));
    }
  };

  useEffect(() => {
    if (!gameId) return;
    fetchGame();
    pollRef.current = setInterval(fetchGame, pollInterval);
    return () => clearInterval(pollRef.current);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [gameId]);

  const doMakeMove = async ({ row, col, playerId }) => {
    if (!game) throw new Error("No game loaded");
    if (loadingMove) return;
    if (isGameOver(game)) throw new Error("Game finished");
    setLoadingMove(true);
    try {
      await makeMove(gameId, { row, col, playerId });
      await fetchGame();
    } finally {
      setLoadingMove(false);
    }
  };

  const doTriggerAI = async (aiPlayer) => {
    if (!game) throw new Error("No game loaded");
    setAiThinking(true);
    try {
      await new Promise(resolve => setTimeout(resolve, 1000));
      await triggerAIMove(gameId, aiPlayer);
      await fetchGame();
    } catch (e) {
      setErr(e.message || String(e));
    } finally {
      setAiThinking(false);
    }
  };

  const doUndo = async (playerObj) => {
    if (!game) throw new Error("No game loaded");
    if (loadingMove) throw new Error("Move in flight");
    setLoadingMove(true);
    try {
      await undoMove(gameId, playerObj);
      await fetchGame();
    } finally {
      setLoadingMove(false);
    }
  };

  return {
    game,
    setGame,
    fetchGame,
    doMakeMove,
    doTriggerAI,
    doUndo,
    loadingMove,
    aiThinking,
    err,
    setErr
  };
}
