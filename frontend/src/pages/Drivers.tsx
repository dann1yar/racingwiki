import { useEffect, useState } from "react";
import { Link } from "react-router-dom";
import "./Season.css";

type Driver = {
  driver_id: string;
  given_name: string;
  family_name: string;
  nationality: string;
};

export default function Drivers() {
  const [drivers, setDrivers] = useState<Driver[]>([]);
  const [query, setQuery] = useState("");
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  useEffect(() => {
    fetch("/api/drivers")
      .then((res) => {
        if (!res.ok) throw new Error(`HTTP ${res.status}`);
        return res.json();
      })
      .then((data: { drivers: Driver[] | null }) => setDrivers(data.drivers ?? []))
      .catch((e: Error) => setError(e.message))
      .finally(() => setLoading(false));
  }, []);

  if (loading) return <p>Загрузка...</p>;
  if (error) return <p>Ошибка: {error}</p>;

  const filtered = drivers.filter((d) =>
    `${d.given_name} ${d.family_name}`.toLowerCase().includes(query.trim().toLowerCase()),
  );

  return (
    <main className="season">
      <h1>Пилоты</h1>
      <input
        type="search"
        placeholder="Поиск по имени"
        value={query}
        onChange={(e) => setQuery(e.target.value)}
      />
      <p>Найдено: {filtered.length}</p>
      <ul className="race-list">
        {filtered.slice(0, 50).map((d) => (
          <li key={d.driver_id} className="race-row">
            <span />
            <Link to={`/drivers/${d.driver_id}`} className="race-back">
              {d.given_name} {d.family_name}
            </Link>
            <span>{d.nationality}</span>
          </li>
        ))}
      </ul>
    </main>
  );
}