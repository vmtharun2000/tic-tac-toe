// frontend/src/pages/Home.jsx
import React from "react";
import { useNavigate } from "react-router-dom";
import "./Home.css";

export default function Home() {
  const nav = useNavigate();

  return (
    <div className="home-root">
      <div className="home-content page-container">
        <div className="hero-left">
          <h1 className="hero-title">
            Ultimate <span className="accent">Tic-Tac-Toe</span>
          </h1>
          <p className="hero-sub">
            Fast local fun — play vs friends or challenge the AI. Elegant UX,
            instant feedback and smart opponents.
          </p>

          <div className="hero-ctas">
            <button className="btn-primary" onClick={() => nav("/create")}>
              Create Game
            </button>
            <button className="btn-outline" onClick={() => nav("/games")}>
              Browse Games
            </button>
          </div>

          <ul className="hero-features">
            <li>Human vs Human & Human vs AI</li>
            <li>Easy / Medium / Hard AI</li>
            <li>One-time Undo per player</li>
          </ul>
        </div>

        <div className="hero-right" aria-hidden>
          <div className="scene">
            <div className="cube" role="img" aria-label="Animated cube with X and O">
              <div className="face face-front">X</div>
              <div className="face face-back">O</div>
              <div className="face face-right">X</div>
              <div className="face face-left">O</div>
              <div className="face face-top">X</div>
              <div className="face face-bottom">O</div>
            </div>
            <div className="glow-ring" />
          </div>
        </div>
      </div>

      <footer className="home-footer">
        <small>Built with ❤️ • Golang backend + React frontend</small>
      </footer>
    </div>
  );
}
