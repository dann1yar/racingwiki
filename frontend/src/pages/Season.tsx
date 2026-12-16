import { useEffect, useState } from "react";
import { Link, useParams } from "react-router-dom";
import "./Season.css";

type Race = {
    round: number;
    name: string;
    circuit_id: string;
    race_at: string;
};

const formatDate = (iso: string) =>
    new Date(iso).toLocaleDateString("ru-RU", { day: "numeric", month: "long" });

export default function Season() {
    const { year } = useParams();
    const [races, setRaces] = useState<Race[]>([]);
    const [loading, setLoading] = useState(true);
    const [error, setError] = useState("");

    useEffect(() => {
        fetch(`/api/seasons/${year}/races`)
            .then((res) => {
                if (!res.ok) throw new Error(`HTTP ${res.status}`);
                return res.json();
            })
            .then((data: { races: Race[] | null }) => setRaces(data.races ?? []))
            .catch((e: Error) => setError(e.message))
            .finally(() => setLoading(false));
    }, [year]);

    if (loading) return <p>Загрузка…</p>;
    if (error) return <p>Ошибка: {error}</p>;

    return (
        <main className="season">
            <Link to="/seasons" className="back-link">← Все сезоны</Link>
            <h1>Сезон {year}</h1>
            {races.length === 0 && <p>Нет данных о гонках.</p>}
            <ul className="race-list">
                {races.map((r) => (
                    <li key={r.round} className="race-row">
                        <span className="race-round">{r.round}</span>
                        <Link to={`/seasons/${year}/races/${r.round}`} className="race-back">
                            {r.name}
                        </Link>
                        <span className="race-date">{formatDate(r.race_at)}</span>
                    </li>
                ))}
            </ul>
        </main>
    );
}