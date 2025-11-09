// frontend/src/components/WinnerBanner.jsx
import React from "react";

export default function WinnerBanner({ resultText, onPlayAgain, onBackToList }) {
  return (
    <div className="winner-banner">
      <div className="winner-content">
        <div className="winner-left">
          <div className="winner-cup">🏆</div>
        </div>
        <div className="winner-right">
          <div className="winner-title">Game finished</div>
          <div className="winner-text">{resultText}</div>
          <div className="winner-actions">
            <button className="btn-outline" onClick={onBackToList}>Back to games</button>
            <button className="btn-primary" onClick={onPlayAgain}>Play again</button>
          </div>
        </div>
      </div>
    </div>
  );
}
