import { useEffect, useState } from "react";
import { Link } from "react-router-dom";
import "./Season.css";

type Circuit = {
  circuit_id: string;
  name: string;
  locality: string;
  country: string;
};

export default function Circuits() {
  const [items, setItems] = useState<Circuit[]>([]);
  const [query, setQuery] = useState("");
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  useEffect(() => {
    fetch("/api/circuits")
      .then((res) => {
        if (!res.ok) throw new Error(`HTTP ${res.status}`);
        return res.json();
      })
      .then((data: { circuits: Circuit[] | null }) => setItems(data.circuits ?? []))
      .catch((e: Error) => setError(e.message))
      .finally(() => setLoading(false));
  }, []);

  if (loading) return <p>Загрузка…</p>;
  if (error) return <p>Ошибка: {error}</p>;

  const q = query.trim().toLowerCase();
  const filtered = items.filter((c) =>
    `${c.name} ${c.locality} ${c.country}`.toLowerCase().includes(q),
  );

  return (
    <main className="season">
      <h1>Трассы</h1>
      <input
        type="search"
        placeholder="Название, город или страна"
        value={query}
        onChange={(e) => setQuery(e.target.value)}
      />
      <p>Найдено: {filtered.length}</p>
      <ul className="race-list">
        {filtered.map((c) => (
          <li key={c.circuit_id} className="race-row">
            <span />
            <Link to={`/circuits/${c.circuit_id}`} className="race-back">
              {c.name}
            </Link>
            <span>{c.locality}, {c.country}</span>
          </li>
        ))}
      </ul>
    </main>
  );
}