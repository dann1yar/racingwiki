import { useEffect, useState } from "react";
import { Link, useParams } from "react-router-dom";
import "./Race.css";

type RaceInfo = { name: string; race_at: string };

type Summary = {
    total_drivers: number;
    winner_name: string;
    winner_constructor: string;
};

type Result = {
    position: number;
    driver_id: string;
    driver_name: string;
    constructor_name: string;
    grid: number;
    points: number;
    status: string;
};

type DriverStanding = {
    position: number;
    driver_id: string;
    driver_name: string;
    points: number;
    wins: number;
};

type ConstructorStanding = {
    position: number;
    constructor_id: string;
    constructor_name: string;
    points: number;
    wins: number;
};

type Tab = "results" | "drivers" | "constructors";

async function getJSON<T>(url: string): Promise<T> {
    const res = await fetch(url);
    if (!res.ok) throw new Error(`HTTP ${res.status}`);
    return res.json();
}

export default function Race() {
    const { year, round } = useParams();
    const [race, setRace] = useState<RaceInfo | null>(null);
    const [summary, setSummary] = useState<Summary | null>(null);
    const [results, setResults] = useState<Result[]>([]);
    const [driverStandings, setDriverStandings] = useState<DriverStanding[]>([]);
    const [constructorStandings, setConstructorStandings] = useState<ConstructorStanding[]>([]);
    const [tab, setTab] = useState<Tab>("results");
    const [error, setError] = useState("");

    useEffect(() => {
        const base = `/api/seasons/${year}`;
        const url = `${base}/races/${round}`;
        Promise.all([
            getJSON<RaceInfo>(url),
            getJSON<Summary>(`${url}/summary`),
            getJSON<{ results: Result[] | null }>(`${url}/results`),
            getJSON<{ standings: DriverStanding[] | null }>(`${base}/standings/drivers/${round}`),
            getJSON<{ standings: ConstructorStanding[] | null }>(`${base}/standings/constructors/${round}`),
        ])
            .then(([info, sum, res, ds, cs]) => {
                setRace(info);
                setSummary(sum);
                setResults(res.results ?? []);
                setDriverStandings(ds.standings ?? []);
                setConstructorStandings(cs.standings ?? []);
            })
            .catch((e: Error) => setError(e.message));
    }, [year, round]);

    if (error) return <p>Ошибка: {error}</p>;
    if (!race) return <p>Загрузка…</p>;

    return (
        <main className="race">
            <Link to={`/seasons/${year}`} className="race-back">← Сезон {year}</Link>
            <h1>{race.name}</h1>
            <p>
                {new Date(race.race_at).toLocaleString("ru-RU", { dateStyle: "long", timeStyle: "short" })}
            </p>
            {summary && summary.winner_name && (
                <p>
                    Победитель: <strong>{summary.winner_name}</strong> ({summary.winner_constructor}) ·
                    участников: {summary.total_drivers}
                </p>
            )}

            <div className="tabs">
                <button className={tab === "results" ? "active" : ""} onClick={() => setTab("results")}>
                    Результаты
                </button>
                <button className={tab === "drivers" ? "active" : ""} onClick={() => setTab("drivers")}>
                    Пилоты
                </button>
                <button className={tab === "constructors" ? "active" : ""} onClick={() => setTab("constructors")}>
                    Команды
                </button>
            </div>

            <div className="table-wrap">
                {tab === "results" && (
                    results.length === 0 ? (
                        <p>Результатов пока нет.</p>
                    ) : (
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
                                        <td>
                                            <Link to={`/drivers/${r.driver_id}`} className="race-back">{r.driver_name}</Link>
                                        </td>
                                        <td>{r.constructor_name}</td>
                                        <td>{r.grid}</td>
                                        <td>{r.points}</td>
                                        <td>{r.status}</td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    )
                )}

                {tab === "drivers" && (
                    driverStandings.length === 0 ? (
                        <p>Нет данных.</p>
                    ) : (
                        <table>
                            <thead>
                                <tr><th>Поз.</th><th>Пилот</th><th>Очки</th><th>Победы</th></tr>
                            </thead>
                            <tbody>
                                {driverStandings.map((s) => (
                                    <tr key={s.driver_id}>
                                        <td>{s.position}</td>
                                        <td>
                                            <Link to={`/drivers/${s.driver_id}`} className="race-back">{s.driver_name}</Link>
                                        </td>
                                        <td>{s.points}</td>
                                        <td>{s.wins}</td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    )
                )}

                {tab === "constructors" && (
                    constructorStandings.length === 0 ? (
                        <p>Нет данных.</p>
                    ) : (
                        <table>
                            <thead>
                                <tr><th>Поз.</th><th>Команда</th><th>Очки</th><th>Победы</th></tr>
                            </thead>
                            <tbody>
                                {constructorStandings.map((s) => (
                                    <tr key={s.constructor_id}>
                                        <td>{s.position}</td>
                                        <td>
                                            <Link to={`/constructors/${s.constructor_id}`} className="race-back">{s.constructor_name}</Link>
                                        </td>
                                        <td>{s.points}</td>
                                        <td>{s.wins}</td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    )
                )}
            </div>
        </main>
    );
}