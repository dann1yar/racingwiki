import { useEffect, useState } from "react";
import { Link } from "react-router-dom";
import "./Home.css";

type Race = { round: number; name: string; race_at: string };
type Summary = { winner_name: string; winner_constructor: string };
type DriverStanding = {
    position: number;
    driver_id: string;
    driver_name: string;
    points: number;
    wins: number;
};

type Latest = {
    year: number;
    race: Race;
    summary: Summary;
    standings: DriverStanding[];
};

async function getJSON<T>(url: string): Promise<T> {
    const res = await fetch(url);
    if (!res.ok) throw new Error(`HTTP ${res.status}`);
    return res.json();
}

function Home() {
    const [latest, setLatest] = useState<Latest | null>(null);

    useEffect(() => {
        async function load() {
            const { seasons } = await getJSON<{ seasons: { year: number }[] }>("/api/seasons");
            const year = Math.max(...seasons.map((s) => s.year));

            const { races } = await getJSON<{ races: Race[] | null }>(`/api/seasons/${year}/races`);
            const past = (races ?? []).filter((r) => new Date(r.race_at) <= new Date());
            const race = past[past.length - 1];
            if (!race) return;

            const base = `/api/seasons/${year}`;
            const [summary, st] = await Promise.all([
                getJSON<Summary>(`${base}/races/${race.round}/summary`),
                getJSON<{ standings: DriverStanding[] | null }>(`${base}/standings/drivers/${race.round}`),
            ]);

            setLatest({ year, race, summary, standings: (st.standings ?? []).slice(0, 5) });
        }

        // Блок на главной необязательный: при ошибке просто не показываем его
        load().catch(() => { });
    }, []);

    return (
        <main className="home">
            <section className="hero">
                <div className="hero-content">
                    <span className="hero-label">THE WORLD OF FORMULA 1</span>

                    <h1>
                        RACING
                        <span>WIKI</span>
                    </h1>

                    <p>
                        Your ultimate encyclopedia of Formula 1.
                        Explore drivers, teams, circuits and racing history.
                    </p>

                    <Link to="/seasons" className="hero-button">
                        EXPLORE SEASONS →
                    </Link>
                </div>
            </section>

            {latest && (
                <section className="home-latest">
                    <span className="section-label">LATEST RACE</span>
                    <h2>
                        <Link to={`/seasons/${latest.year}/races/${latest.race.round}`}>
                            {latest.race.name} {latest.year}
                        </Link>
                    </h2>
                    <p>
                        Победитель: <strong>{latest.summary.winner_name}</strong> (
                        {latest.summary.winner_constructor})
                    </p>

                    <h3>Зачёт пилотов после этапа {latest.race.round}</h3>
                    <ol className="home-standings">
                        {latest.standings.map((s) => (
                            <li key={s.driver_id}>
                                <span>{s.position}</span>
                                <Link to={`/drivers/${s.driver_id}`}>{s.driver_name}</Link>
                                <span>{s.points} очк.</span>
                            </li>
                        ))}
                    </ol>
                </section>
            )}

            <section className="home-intro">
                <span className="section-label">WELCOME TO RACINGWIKI</span>
                <h2>Everything about Formula 1.</h2>
                <p>
                    Discover the history, people and machines
                    behind the pinnacle of motorsport.
                </p>
            </section>
        </main>
    )
}

export default Home