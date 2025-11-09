// frontend/src/components/Board.jsx
import React, { useMemo } from "react";

function coordKey(r, c) { return `${r}:${c}`; }

// Consider empty if null/undefined/"" OR a string that is only whitespace
function isCellEmpty(cell) {
  if (cell === null || typeof cell === "undefined") return true;
  if (typeof cell === "string") return cell.trim() === "";
  // other primitives (numbers etc) are considered non-empty
  return false;
}

export default function Board({ board, onClick, disabled, winningLine = null }) {
  if (!board || !Array.isArray(board)) return <div>No board</div>;
  const size = board.length || 3;

  const winSet = useMemo(() => {
    const s = new Set();
    if (Array.isArray(winningLine) && winningLine.length) {
      winningLine.forEach(([r, c]) => s.add(coordKey(r, c)));
    }
    return s;
  }, [winningLine]);

  // DEBUG: log cells that are non-empty but render visually blank
  // Useful to paste the console output here if you still see stuck cells.
  try {
    board.forEach((row, r) => {
      row.forEach((cell, c) => {
        if (!isCellEmpty(cell) && (typeof cell === "string" && cell.trim() === "")) {
          // string that's whitespace — report
          console.warn("Board: whitespace cell detected at", r, c, "value:", JSON.stringify(cell));
        }
      });
    });
  } catch (e) {
    // ignore
  }

  const gridStyle = {
    display: "grid",
    gridTemplateColumns: `repeat(${size}, var(--board-cell-size, 72px))`,
    gridAutoRows: `var(--board-cell-size, 72px)`,
    gap: 'var(--board-gap, 10px)',
    justifyContent: "center",
  };

  return (
    <div className="game-scene" aria-live="polite">
      <div className="game-bg" aria-hidden />
      <div className="game-card">
        <div className="game-board-wrapper">
          <div className="ttt-board" style={gridStyle}>
            {board.flatMap((row, r) =>
              row.map((cell, c) => {
                const key = `${r}-${c}`;
                const isWinner = winSet.has(coordKey(r, c));
                const occupied = !isCellEmpty(cell);
                const disabledCell = Boolean(disabled) || occupied;

                // If a cell is visually blank but occupied (whitespace), that will be caught by the debug above.
                return (
                  <button
                    key={key}
                    className={[
                      "ttt-cell",
                      isWinner ? "ttt-cell--winner" : "",
                      disabledCell ? "ttt-cell--disabled" : "",
                    ].join(" ")}
                    onClick={() => {
                      if (disabled || disabledCell) return;
                      onClick(r, c);
                    }}
                    aria-label={`cell-${r}-${c}`}
                    disabled={disabledCell}
                    data-row={r}
                    data-col={c}
                    data-occupied={String(occupied)}
                    data-disabled={String(disabledCell)}
                    title={isWinner ? "Winning cell" : ""}
                  >
                    <span className="ttt-cell-content">{isCellEmpty(cell) ? "" : String(cell)}</span>
                  </button>
                );
              })
            )}
          </div>
        </div>
      </div>
    </div>
  );
}
