
function Home() {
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

                    <a href="/seasons" className="hero-button">
                        EXPLORE SEASONS →
                    </a>
                </div>
            </section>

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
