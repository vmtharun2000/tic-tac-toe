# 🕹️ Ultimate Tic Tac Toe (Go + React)

A full-stack **Tic Tac Toe** web application built using **Golang** for backend logic and **React** for the frontend.  
It supports **AI opponents**, **Undo moves**, and a clean modern UI with animated win screens.

---

## 🚀 Features

✅ **Play vs Human or AI (easy / medium / hard)**  
✅ **Undo last move** (per player, one-time)  
✅ **AI automatic moves using backend service**  
✅ **Dynamic React frontend** with modern UI and animations  
✅ **Persistent player memory** (“Play Again” reuses previous players)  
✅ **Full RESTful APIs built in Go (Gin framework)**  
✅ **Modular and clean project structure (split into domain, service, infrastructure, frontend)**  

---

## 🧩 Tech Stack

| Layer | Technology |
|:------|:------------|
| **Frontend** | React (Vite), JavaScript, Tailwind (for styling) |
| **Backend** | Go (Gin framework) |
| **Architecture** | Clean architecture (Usecase → Domain → Infrastructure) |
| **AI Engine** | Simple algorithmic logic (difficulty-based decision making) |
| **Storage** | In-memory repository (no database needed) |

---

## 🗂️ Project Structure

```
ultimate-tic-tac-toe/
│
├── backend/
│   ├── main.go
│   ├── internal/
│   │   ├── application/
│   │   │   └── service/             # Game usecases
│   │   ├── domain/
│   │   │   ├── entity/              # Core structs: Game, Player, Move
│   │   │   └── service/             # Core logic: validation, AI, etc.
│   │   ├── infrastructure/
│   │   │   ├── adapterIn/http/      # Handlers (Gin)
│   │   │   └── adapterOut/inMemory/ # In-memory repo
│   └── go.mod / go.sum
│
└── frontend/
    ├── src/
    │   ├── api/                     # Axios client for Go APIs
    │   ├── components/              # Reusable UI components (Board, WinnerBanner)
    │   ├── hooks/                   # Custom React hooks (useGame)
    │   ├── pages/                   # App pages (Home, CreateGame, GameView, GamesList)
    │   ├── utils/                   # Utility helpers for player/game logic
    │   └── App.jsx                  # Main route configuration
    ├── public/
    ├── package.json
    └── vite.config.js
```

---

## ⚙️ Setup Instructions

### 1️⃣ Clone the repository
```bash
git clone https://github.com/<your-username>/ultimate-tic-tac-toe.git
cd ultimate-tic-tac-toe
```

---

### 2️⃣ Run the Backend (Go)
```bash
cd backend
go mod tidy
go run main.go
```

> The backend starts at **http://localhost:8080**

---

### 3️⃣ Run the Frontend (React)
In a new terminal:
```bash
cd frontend
npm install
npm run dev
```

> The frontend runs on **http://localhost:5173**

---

## 🔗 API Endpoints (Backend)

| Method | Endpoint | Description |
|:--------|:----------|:-------------|
| **POST** | `/games` | Create new game |
| **GET** | `/games` | List all games |
| **GET** | `/games/:id` | Fetch game state |
| **POST** | `/games/:id/move` | Make a move |
| **POST** | `/games/:id/undo` | Undo last move |
| **POST** | `/games/:id/ai` | Trigger AI move (for AI players) |

---

## 🎮 Gameplay Rules

- Two players can play:  
  - Human vs Human  
  - Human vs AI  
- Game auto-switches turns between players.  
- Undo is allowed **once per player** per game.  
- When a player wins:
  - A beautiful winner banner is displayed 🎉  
  - “Play Again” button allows starting a new game with same player settings.  

---

## 🧠 AI Modes

| Difficulty | Behavior |
|-------------|-----------|
| **Easy** | Random valid move |
| **Medium** | Random + basic block detection |
| **Hard** | Optimal move strategy (minimax-based or smart lookahead) |

---

## 🔄 Undo Logic

Each player can undo once per game.  
The backend tracks usage in:
```json
"UndoUsed": {
  "player-1-id": false,
  "player-2-id": true
}
```
Undo skips if the last move belongs to the opponent or the player already used it.

---

## 🪄 Frontend Highlights

- **Winner Animation:** When the game ends, a golden trophy banner appears.  
- **Play Again Button:** Uses previous player info (from localStorage).  
- **Responsive Layout:** Works on desktop & tablet.  
- **Clean Separation:** React hooks manage game state; UI components stay lean.

---

## 📦 Scripts (Frontend)

| Command | Description |
|----------|--------------|
| `npm run dev` | Run dev server |
| `npm run build` | Build production app |
| `npm run preview` | Preview built app |

---

## 🧪 Future Enhancements

- 🎨 Improved leaderboard & scores history  
- 🌐 WebSocket-based real-time play  
- 🧍 Multi-room / multiplayer setup  
- 💾 Persistent storage (Postgres or MongoDB)  
- 🎭 Dark mode and better animations  

---

## 🧑‍💻 Author

**Tharun V M**  
Golang Developer • React • Scaler Student  
💼 Passionate about clean architecture and full-stack product building.

---

## 📜 License
MIT License © 2025 Tharun V M
