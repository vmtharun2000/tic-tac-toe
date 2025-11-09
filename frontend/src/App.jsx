import React from "react";
import { HashRouter, Routes, Route } from "react-router-dom";
import CreateGame from "./pages/CreateGame";
import GamesList from "./pages/GamesList";
import GameView from "./pages/GameView";
import Home from "./pages/Home"; // create a tiny Home if not present
import Nav from "./components/Nav";

export default function App() {
  return (
    <HashRouter>
      <div className="app-shell">
        <Nav />
        <main className="app-main">
          <Routes>
            <Route path="/" element={<Home />} />
            <Route path="/create" element={<CreateGame />} />
            <Route path="/games" element={<GamesList />} />
            <Route path="/games/:id" element={<GameView />} />
          </Routes>
        </main>
      </div>
    </HashRouter>
  );
}
