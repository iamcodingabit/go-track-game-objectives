import { useEffect, useState } from 'react'
import heroImg from './assets/hero.png'
import reactLogo from './assets/react.svg'
import viteLogo from './assets/vite.svg'
import './App.css'
import type { Game } from './models/game'

async function loadGames(): Promise<Game[]>{
  const response = await fetch("http://localhost:8080/api/games");

  if(!response.ok) {
    throw new Error(`Request failed: ${response.status}`);
  }

  const games: Game[] = await response.json();
  return games;
}

const games = await loadGames();

function App() {
  //const [count, setCount] = useState(0)
  const [games, setGames] = useState<Game[]>([]);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    loadGames().then(setGames).catch((err: unknown) => {
      setError(err instanceof Error ? err.message : "Could not load games");
    })
  }

  )

  return (
    <>
      <section id="center">
        <ul>
      {games.map((game) => (
        <li key={game.id}>
          {game.title}
          {game.genre}
        </li>
      ))}
    </ul>
      </section>
    </>
  )
}

export default App
