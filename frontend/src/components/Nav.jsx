// Nav.jsx
import React from "react";
import { NavLink } from "react-router-dom";

const Nav = () => {
  return (
    <aside className="app-nav">
      <div className="brand">
        <div className="brand-logo">TTT</div>
        <div className="brand-name">Ultimate TicTacToe</div>
      </div>

      <nav className="nav-list" role="navigation" aria-label="Main">
        <NavLink to="/" className="nav-item" exact="true">
          <span className="nav-emoji">🏠</span>
          <span className="nav-text">Home</span>
        </NavLink>
      </nav>

      <div className="nav-footer">Made with ❤️</div>
    </aside>
  );
};

export default Nav;
