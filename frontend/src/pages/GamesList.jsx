// frontend/src/pages/GamesList.jsx
import React, { useEffect, useState, useRef } from "react";
import { listGames } from "../api/client";
import { Link } from "react-router-dom";

function statusLabel(g) {
  if (typeof g.Status !== "undefined") return Number(g.Status) === 1 ? "ongoing" : "finished";
  if (typeof g.status !== "undefined") return Number(g.status) === 1 ? "ongoing" : "finished";
  return "unknown";
}
function extractId(g) { return g.id || g.ID || g.GameID || ""; }
function extractWinnerName(g) {
  const wid = g.WinnerID || g.winnerID || "";
  if (!wid) return "";
  if (!Array.isArray(g.Players)) return wid;
  const p = g.Players.find(pl => (pl.ID === wid || pl.id === wid || pl.Id === wid));
  return p ? (p.Name || p.name || wid) : wid;
}

export default function GamesList() {
  const [games, setGames] = useState([]);
  const [err, setErr] = useState(null);
  const [loading, setLoading] = useState(false);
  const inFlight = useRef(false);

  const load = async () => {
    if (inFlight.current) return; // guard concurrent fetches
    inFlight.current = true;
    setLoading(true);
    try {
      const list = await listGames();
      const normalized = (Array.isArray(list) ? list : []).map(g => ({
        ...g,
        __id: extractId(g),
        __status: statusLabel(g),
        __winnerName: extractWinnerName(g),
      }));
      normalized.sort((a, b) => (a.__status === b.__status ? 0 : (a.__status === "ongoing" ? -1 : 1)));
      setGames(normalized);
    } catch (e) {
      setErr(e.message || String(e));
    } finally {
      setLoading(false);
      inFlight.current = false;
    }
  };

  useEffect(() => {
    load();
    const iv = setInterval(load, 8000); // poll every 8 seconds (less aggressive)
    return () => clearInterval(iv);
  }, []);

  return (
    <div style={{ display: "flex", flexDirection: "column", gap: 12 }}>
      <h2>Games</h2>

      <div style={{
        width: "100%",      /* FULL width now */
        borderRadius: 12,
        border: "1px solid rgba(255,255,255,0.04)",
        padding: 12,
        maxHeight: "70vh",
        overflowY: "auto",
        background: "rgba(255,255,255,0.02)"
      }}>
        {loading && <div style={{marginBottom:8}}>Refreshing…</div>}
        {games.length === 0 && !loading && <div className="small">No games found</div>}
        {games.map((g, idx) => {
          const id = g.__id || `game-${idx}`;
          const status = g.__status || "unknown";
          const winner = g.__winnerName || "";
          const subtitle = status === "ongoing" ? "Ongoing" : (winner ? `Winner: ${winner}` : "Finished");
          return (
            <div key={id} style={{
              display: "flex",
              gap: 12,
              alignItems: "center",
              justifyContent: "space-between",
              padding: "10px 12px",
              borderRadius: 8,
              marginBottom: 10,
              background: status === "ongoing" ? "linear-gradient(90deg, rgba(99,102,241,0.03), transparent)" : "transparent"
            }}>
              <div style={{ display: "flex", flexDirection: "column" }}>
                <Link to={`/games/${id}`} style={{ fontWeight: 700, color: "var(--muted-text)" }}>{id}</Link>
                <small style={{ color: "var(--muted-muted)" }}>{subtitle}</small>
              </div>
              <div style={{ display: "flex", gap: 8, alignItems: "center" }}>
                <div style={{ fontSize: 12, color: "var(--muted-muted)" }}>{g.BoardSize ? `${g.BoardSize}×${g.BoardSize}` : ""}</div>
                <Link to={`/games/${id}`} className="btn-outline" style={{ fontSize: 13 }}>Open</Link>
              </div>
            </div>
          );
        })}
      </div>
    </div>
  );
}
