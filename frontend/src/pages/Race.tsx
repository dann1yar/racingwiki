import { useEffect, useState } from "react";
import { Link, useParams } from "react-router-dom";
import "./Race.css";

type RaceInfo = { name: string; race_at: string };

type Result = {
    position: number;
    driver_id: string;
    driver_name: string;
    constructor_name: string;
    grid: number;
    points: number;
    status: string;
};

async function getJSON<T>(url: string): Promise<T> {
    const res = await fetch(url);
    if (!res.ok) throw new Error(`HTTP ${res.status}`);
    return res.json();
}

export default function Race() {
    const { year, round } = useParams();
    const [race, setRace] = useState<RaceInfo | null>(null);
    const [results, setResults] = useState<Result[]>([]);
    const [error, setError] = useState("");

    useEffect(() => {
        const url = `/api/seasons/${year}/races/${round}`;
        Promise.all([
            getJSON<RaceInfo>(url),
            getJSON<{ results: Result[] | null }>(`${url}/results`),
        ])
            .then(([info, data]) => {
                setRace(info);
                setResults(data.results ?? []);
            })
            .catch((e: Error) => setError(e.message));
    }, [year, round]);

    if (error) return <p>Ошибка: {error}</p>;
    if (!race) return <p>Загрузка...</p>;

    return (
        <main className="race">
            <Link to={`/seasons/${year}`} className="race-back">← Сезон {year}</Link>
            <h1>{race.name}</h1>
            <p>{new Date(race.race_at).toLocaleString("ru-RU", { dateStyle: "long", timeStyle: "short" })}</p>

            {results.length === 0 ? (
                <p>Результатов пока нет.</p>
            ) : (
                <div className="table-wrap">
                    <table>
                        <thead>
                            <tr>
                                <th>Поз.</th><th>Пилот</th><th>Команда</th>
                                <th>Старт</th><th>Очки</th><th>Статус</th>
                            </tr>
                        </thead>
                        <tbody>
                            {results.map((r) => (
                                <tr key={r.driver_id}>
                                    <td>{r.position}</td>
                                    <td>{r.driver_name}</td>
                                    <td>{r.constructor_name}</td>
                                    <td>{r.grid}</td>
                                    <td>{r.points}</td>
                                    <td>{r.status}</td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>
            )}
        </main>
    );
}