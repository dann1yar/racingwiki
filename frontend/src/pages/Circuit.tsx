import { useEffect, useState } from "react";
import { Link, useParams } from "react-router-dom";
import "./Race.css";

type Info = {
    name: string;
    locality: string;
    country: string;
    wikipedia_url: string;
};

type Stats = {
    first_race_season: number;
    last_race_season: number;
    last_winner: string;
    unique_winners: number;
    total_races: number;
};

async function getJSON<T>(url: string): Promise<T> {
    const res = await fetch(url);
    if (!res.ok) throw new Error(`HTTP ${res.status}`);
    return res.json();
}

export default function Circuit() {
    const { circuitId } = useParams();
    const [info, setInfo] = useState<Info | null>(null);
    const [stats, setStats] = useState<Stats | null>(null);
    const [error, setError] = useState("");

    useEffect(() => {
        const url = `/api/circuits/${circuitId}`;
        Promise.all([getJSON<Info>(url), getJSON<Stats>(`${url}/stats`)])
            .then(([i, s]) => {
                setInfo(i);
                setStats(s);
            })
            .catch((e: Error) => setError(e.message));
    }, [circuitId]);

    if (error) return <p>Ошибка: {error}</p>;
    if (!info || !stats) return <p>Загрузка…</p>;

    return (
        <main className="race">
            <Link to="/circuits" className="race-back">← Все трассы</Link>
            <h1>{info.name}</h1>
            <p>{info.locality}, {info.country}</p>

            <div className="table-wrap">
                <table>
                    <tbody>
                        <tr><td>Первая гонка в базе</td><td>{stats.first_race_season}</td></tr>
                        <tr><td>Последняя гонка</td><td>{stats.last_race_season}</td></tr>
                        <tr><td>Последний победитель</td><td>{stats.last_winner}</td></tr>
                        <tr><td>Разных победителей</td><td>{stats.unique_winners}</td></tr>
                        <tr><td>Гонок в базе</td><td>{stats.total_races}</td></tr>
                    </tbody>
                </table>
            </div>

            <p><a href={info.wikipedia_url} target="_blank" rel="noreferrer">Wikipedia</a></p>
        </main>
    );
}