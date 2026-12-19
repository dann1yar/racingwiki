import { useEffect, useState } from "react";
import { Link, useParams } from "react-router-dom";
import "./Race.css";

type Info = { name: string; nationality: string };
type Driver = {
    driver_id: string;
    given_name: string;
    family_name: string;
    nationality: string;
};

const YEARS = Array.from({ length: 2026 - 1950 + 1 }, (_, i) => 2026 - i);

export default function Constructor() {
    const { constructorId } = useParams();
    const [info, setInfo] = useState<Info | null>(null);
    const [season, setSeason] = useState(2026);
    const [drivers, setDrivers] = useState<Driver[]>([]);
    const [error, setError] = useState("");

    useEffect(() => {
        fetch(`/api/constructors/${constructorId}`)
            .then((res) => {
                if (!res.ok) throw new Error(`HTTP ${res.status}`);
                return res.json();
            })
            .then((data: Info) => setInfo(data))
            .catch((e: Error) => setError(e.message));
    }, [constructorId]);

    useEffect(() => {
        fetch(`/api/constructors/${constructorId}/drivers?season=${season}`)
            .then((res) => {
                if (!res.ok) throw new Error(`HTTP ${res.status}`);
                return res.json();
            })
            .then((data: Driver[] | null) => setDrivers(data ?? []))
            .catch((e: Error) => setError(e.message));
    }, [constructorId, season]);

    if (error) return <p>Ошибка: {error}</p>;
    if (!info) return <p>Загрузка…</p>;

    return (
        <main className="race">
            <Link to="/constructors" className="race-back">← Все команды</Link>
            <h1>{info.name}</h1>
            <p>{info.nationality}</p>

            <label>
                Сезон:{" "}
                <select value={season} onChange={(e) => setSeason(Number(e.target.value))}>
                    {YEARS.map((y) => (
                        <option key={y} value={y}>{y}</option>
                    ))}
                </select>
            </label>

            {drivers.length === 0 ? (
                <p>В этом сезоне пилотов нет.</p>
            ) : (
                <ul>
                    {drivers.map((d) => (
                        <li key={d.driver_id}>
                            <Link to={`/drivers/${d.driver_id}`} className="race-back">
                                {d.given_name} {d.family_name}
                            </Link>{" "}
                            ({d.nationality})
                        </li>
                    ))}
                </ul>
            )}
        </main>
    );
}