// E:\golang\tictactoe\frontend\src\pages\CreateGame.jsx
import React, { useState, useEffect } from "react";
import { createGame } from "../api/client";
import { useLocation, useNavigate } from "react-router-dom";

/*
  Rules implemented:
  - If player type is AI -> set name to "AI" (user cannot type a different name)
  - If player type is HUMAN -> name input required
  - Do not send symbol for AI (leave blank) so backend normalizes it
  - If HUMAN leaves symbol blank, backend will fill default symbol
*/

function PlayerBlock({
  label,
  name,
  setName,
  type,
  setType,
  symbol,
  setSymbol,
  difficulty,
  setDifficulty,
  allowNameInput // boolean: allow typing name (false for AI)
}) {
  return (
    <div style={{ marginBottom: 12, padding: 8, border: "1px solid #eee", borderRadius: 6 }}>
      <div style={{ fontWeight: 600 }}>{label}</div>

      <div style={{ marginTop: 6 }}>
        <label style={{ display: "inline-block", width: 80 }}>Type:</label>
        <select value={type} onChange={(e) => setType(e.target.value)}>
          <option value="HUMAN">Human</option>
          <option value="AI">AI</option>
        </select>
      </div>

      <div style={{ marginTop: 8 }}>
        <label style={{ display: "inline-block", width: 80 }}>Name:</label>
        <input
          value={name}
          onChange={(e) => setName(e.target.value)}
          placeholder={type === "AI" ? "AI" : "Player name"}
          disabled={!allowNameInput}
          required={allowNameInput}
          style={{ width: 200 }}
        />
        {type === "AI" && <small style={{ marginLeft: 8, color: "#666" }}>(auto)</small>}
      </div>

      {type === "HUMAN" && (
        <div style={{ marginTop: 8 }}>
          <label style={{ display: "inline-block", width: 80 }}>Symbol:</label>
          <input
            value={symbol}
            onChange={(e) => setSymbol(e.target.value)}
            placeholder="Optional (e.g. X, O, ★). leave blank for default"
            style={{ width: 200 }}
          />
        </div>
      )}

      {type === "AI" && (
        <div style={{ marginTop: 8 }}>
          <label style={{ display: "inline-block", width: 80 }}>AI level:</label>
          <select value={difficulty} onChange={(e) => setDifficulty(e.target.value)}>
            <option value="easy">easy</option>
            <option value="medium">medium</option>
            <option value="hard">hard</option>
          </select>
        </div>
      )}
    </div>
  );
}

export default function CreateGame() {
  const location = useLocation();
  const navigate = useNavigate();

  const [boardSize, setBoardSize] = useState(3);

  // Player 1
  const [p1Type, setP1Type] = useState("HUMAN");
  const [p1Name, setP1Name] = useState("");
  const [p1Symbol, setP1Symbol] = useState("");
  const [p1Difficulty, setP1Difficulty] = useState("medium");

  // Player 2
  const [p2Type, setP2Type] = useState("HUMAN");
  const [p2Name, setP2Name] = useState("");
  const [p2Symbol, setP2Symbol] = useState("");
  const [p2Difficulty, setP2Difficulty] = useState("medium");

  const [error, setError] = useState(null);
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    const routeState = location?.state?.prefillPlayers;
    const routeBoardSize = location?.state?.prefillBoardSize;

    if (Array.isArray(routeState) && routeState.length) {
      // map routeState into your form state variables for player1/player2
      const p1 = routeState[0];
      const p2 = routeState[1] || null;

      if (p1) {
        setP1Type(p1.Type === 1 ? "AI" : "HUMAN");
        setP1Name(p1.Name || "");
        setP1Symbol(p1.Symbol || "");
        setP1Difficulty(p1.Difficulty || "medium");
      }
      if (p2) {
        setP2Type(p2.Type === 1 ? "AI" : "HUMAN");
        setP2Name(p2.Name || "");
        setP2Symbol(p2.Symbol || "");
        setP2Difficulty(p2.Difficulty || "medium");
      }
      if (routeBoardSize) setBoardSize(routeBoardSize);
      return;
    }

    // fallback to last saved players in localStorage
    try {
      const raw = localStorage.getItem("ttt_last_players");
      if (raw) {
        const saved = JSON.parse(raw);
        if (Array.isArray(saved) && saved.length) {
          const p1 = saved[0];
          const p2 = saved[1] || null;
          if (p1) {
            setP1Type(p1.Type === 1 ? "AI" : "HUMAN");
            setP1Name(p1.Name || "");
            setP1Symbol(p1.Symbol || "");
            setP1Difficulty(p1.Difficulty || "medium");
          }
          if (p2) {
            setP2Type(p2.Type === 1 ? "AI" : "HUMAN");
            setP2Name(p2.Name || "");
            setP2Symbol(p2.Symbol || "");
            setP2Difficulty(p2.Difficulty || "medium");
          }
        }
      }
    } catch (e) {
      // ignore parse errors
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []); // run once on mount

  // ensure AI shows name "AI" and user cannot edit it
  const effectiveP1Name = p1Type === "AI" ? "AI" : p1Name;
  const effectiveP2Name = p2Type === "AI" ? "AI" : p2Name;

  // Optional quick button block: Use previous players (renders only if stored)
  const renderUsePrevious = () => {
    try {
      const raw = localStorage.getItem("ttt_last_players");
      const lastPlayers = raw ? JSON.parse(raw) : null;
      if (lastPlayers && Array.isArray(lastPlayers) && lastPlayers.length > 0) {
        return (
          <div style={{ marginBottom: 12 }}>
            <button
              type="button"
              className="btn-outline"
              onClick={() => {
                const p1 = lastPlayers[0];
                const p2 = lastPlayers[1] || null;

                if (p1) {
                  setP1Type(p1.Type === 1 ? "AI" : "HUMAN");
                  setP1Name(p1.Name || "");
                  setP1Symbol(p1.Symbol || "");
                  setP1Difficulty(p1.Difficulty || "medium");
                }

                if (p2) {
                  setP2Type(p2.Type === 1 ? "AI" : "HUMAN");
                  setP2Name(p2.Name || "");
                  setP2Symbol(p2.Symbol || "");
                  setP2Difficulty(p2.Difficulty || "medium");
                }
              }}
            >
              Use Previous Players
            </button>
          </div>
        );
      }
    } catch {
      // ignore
    }
    return null;
  };

  const submit = async (e) => {
    e.preventDefault();
    setError(null);

    // Validation: backend requires both players to have a name (non-empty)
    if (p1Type === "HUMAN" && (!p1Name || !p1Name.trim())) {
      setError("Player 1 name is required.");
      return;
    }
    if (p2Type === "HUMAN" && (!p2Name || !p2Name.trim())) {
      setError("Player 2 name is required.");
      return;
    }
    if (!boardSize || boardSize <= 0) {
      setError("Board size must be > 0");
      return;
    }

    setLoading(true);

    // Build payload exactly as backend expects: player objects using fields backend reads.
    // IMPORTANT: for AI players we set name "AI", type "AI", leave symbol empty and set difficulty.
    const player1 = {
      name: effectiveP1Name,
      type: p1Type,
      symbol: p1Type === "HUMAN" ? (p1Symbol || "") : "",
      difficulty: p1Type === "AI" ? p1Difficulty : ""
      // omit ID so backend will generate one (normalizePlayer handles it)
    };

    const player2 = {
      name: effectiveP2Name,
      type: p2Type,
      symbol: p2Type === "HUMAN" ? (p2Symbol || "") : "",
      difficulty: p2Type === "AI" ? p2Difficulty : ""
    };

    const payload = {
      boardSize,
      player1,
      player2
    };

    try {
      const game = await createGame(payload);
      // backend returns game - extract id robustly
      const id = game.id || game.ID || game.GameID;
      if (!id) {
        // still navigate to GET by returned object if needed
        setError("Game created but response missing id. Inspect server response in console.");
        console.log("createGame response:", game);
        setLoading(false);
        return;
      }

      // Save players to localStorage so Play again can reuse them (preserve PascalCase-ish minimal shape)
      try {
        // store minimal info in PascalCase keys (Type default handling kept)
        const p1Saved = {
          ID: undefined,
          Name: effectiveP1Name,
          Symbol: p1Type === "HUMAN" ? (p1Symbol || "") : "",
          Type: p1Type === "AI" ? 1 : 0,
          Difficulty: p1Type === "AI" ? p1Difficulty : ""
        };
        const p2Saved = {
          ID: undefined,
          Name: effectiveP2Name,
          Symbol: p2Type === "HUMAN" ? (p2Symbol || "") : "",
          Type: p2Type === "AI" ? 1 : 0,
          Difficulty: p2Type === "AI" ? p2Difficulty : ""
        };
        localStorage.setItem("ttt_last_players", JSON.stringify([p1Saved, p2Saved]));
      } catch (e) {
        // ignore storage errors
        console.warn("Failed to save last players:", e);
      }

      navigate(`/games/${id}`);
    } catch (err) {
      setError(err.message);
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="page-container">
      <div className="page-card">

        <form onSubmit={submit}>
          <h2>Create Game</h2>

          {/* Use previous players quick button (if available) */}
          {renderUsePrevious()}

          <div style={{ marginBottom: 12 }}>
            <label style={{ display: "inline-block", width: 120 }}>Board size:</label>
            <input type="number" min={3} value={boardSize} onChange={(e) => setBoardSize(parseInt(e.target.value || "3", 10))} />
          </div>

          <PlayerBlock
            label="Player 1"
            name={effectiveP1Name}
            setName={setP1Name}
            type={p1Type}
            setType={setP1Type}
            symbol={p1Symbol}
            setSymbol={setP1Symbol}
            difficulty={p1Difficulty}
            setDifficulty={setP1Difficulty}
            allowNameInput={p1Type === "HUMAN"}
          />

          <PlayerBlock
            label="Player 2"
            name={effectiveP2Name}
            setName={setP2Name}
            type={p2Type}
            setType={setP2Type}
            symbol={p2Symbol}
            setSymbol={setP2Symbol}
            difficulty={p2Difficulty}
            setDifficulty={setP2Difficulty}
            allowNameInput={p2Type === "HUMAN"}
          />

          <div style={{ marginTop: 12 }}>
            <button type="submit" disabled={loading}>{loading ? "Creating..." : "Create Game"}</button>
          </div>

          {error && <div style={{ color: "red", marginTop: 8 }}>{error}</div>}
        </form>
      </div>
    </div>
  );
}
