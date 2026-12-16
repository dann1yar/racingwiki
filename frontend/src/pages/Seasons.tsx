import { useEffect, useState } from "react";
import "./Seasons.css";
import { Link } from "react-router-dom";

type Season = { year: number };

export default function Seasons() {
  const [seasons, setSeasons] = useState<Season[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  useEffect(() => {
    fetch("/api/seasons")
      .then((res) => {
        if (!res.ok) throw new Error(`HTTP ${res.status}`);
        return res.json();
      })
      .then((data: { seasons: Season[] }) =>
        setSeasons([...data.seasons].reverse()),
      )
      .catch((e: Error) => setError(e.message))
      .finally(() => setLoading(false));
  }, []);

  if (loading) return <p>Загрузка...</p>
  if (error) return <p>Ошибка: {error}</p>

  return (
    <main className="seasons">
      <h1>Сезоны</h1>
      <ul className="seasons-grid">
        {seasons.map((s) => (
          <li key={s.year} >
            <Link to={`/seasons/${s.year}`} className="season-card">{s.year}</Link>
          </li>
        ))}
      </ul>
    </main>
  );
}