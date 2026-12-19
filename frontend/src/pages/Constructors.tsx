import { useEffect, useState } from "react";
import { Link } from "react-router-dom";
import "./Season.css";

type Constructor = {
  constructor_id: string;
  name: string;
  nationality: string;
};

export default function Constructors() {
  const [items, setItems] = useState<Constructor[]>([]);
  const [query, setQuery] = useState("");
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  useEffect(() => {
    fetch("/api/constructors")
      .then((res) => {
        if (!res.ok) throw new Error(`HTTP ${res.status}`);
        return res.json();
      })
      .then((data: { constructors: Constructor[] | null }) => setItems(data.constructors ?? []))
      .catch((e: Error) => setError(e.message))
      .finally(() => setLoading(false));
  }, []);

  if (loading) return <p>Загрузка...</p>;
  if (error) return <p>Ошибка: {error}</p>;

  const filtered = items.filter((c) =>
    c.name.toLowerCase().includes(query.trim().toLowerCase()),
  );

  return (
    <main className="season">
      <h1>Команды</h1>
      <input
        type="search"
        placeholder="Поиск по названию"
        value={query}
        onChange={(e) => setQuery(e.target.value)}
      />
      <p>Найдено: {filtered.length}</p>
      <ul className="race-list">
        {filtered.map((c) => (
          <li key={c.constructor_id} className="race-row">
            <span />
            <Link to={`/constructors/${c.constructor_id}`} className="race-back">
              {c.name}
            </Link>
            <span>{c.nationality}</span>
          </li>
        ))}
      </ul>
    </main>
  );
}