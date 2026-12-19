import { useEffect, useState } from "react";
import { Link, useParams } from "react-router-dom";
import "./Race.css";

type Stint = {
    season: number;
    constructor_id: string;
    constructor: string;
    races: number;
    points: number;
    wins: number;
};

type Info = {
    given_name: string;
    family_name: string;
    code: string | null;
    permanent_number: number | null;
    nationality: string;
};

export default function Driver() {
    const { driverId } = useParams();
    const [career, setCareer] = useState<Stint[] | null>(null);
    const [error, setError] = useState("");
    const [info, setInfo] = useState<Info | null>(null);

    useEffect(() => {
        fetch(`/api/drivers/${driverId}`)
            .then((res) => {
                if (!res.ok) throw new Error(`HTTP ${res.status}`);
                return res.json();
            })
            .then((data: Info) => setInfo(data))
            .catch((e: Error) => setError(e.message));
    }, [driverId]);

    useEffect(() => {
        fetch(`/api/drivers/${driverId}/career`)
            .then((res) => {
                if (!res.ok) throw new Error(`HTTP ${res.status}`);
                return res.json();
            })
            .then((data: Stint[] | null) => setCareer(data ?? []))
            .catch((e: Error) => setError(e.message));
    }, [driverId]);

    if (error) return <p>Ошибка: {error}</p>;
    if (!career) return <p>Загрузка…</p>;

    return (
        <main className="race">
            <Link to="/drivers" className="race-back">← Все пилоты</Link>
            <h1>{info ? `${info.given_name} ${info.family_name}` : driverId}</h1>
            {info && (
                <p>
                    {[info.code, info.permanent_number && `#${info.permanent_number}`, info.nationality]
                        .filter(Boolean)
                        .join(" · ")}
                </p>
            )}
            <div className="table-wrap">
                <table>
                    <thead>
                        <tr><th>Сезон</th><th>Команда</th><th>Гонки</th><th>Очки</th><th>Победы</th></tr>
                    </thead>
                    <tbody>
                        {career.map((s) => (
                            <tr key={`${s.season}-${s.constructor_id}`}>
                                <td>{s.season}</td>
                                <td>{s.constructor}</td>
                                <td>{s.races}</td>
                                <td>{s.points}</td>
                                <td>{s.wins}</td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>
        </main>
    );
}