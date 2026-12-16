import { NavLink } from 'react-router-dom'

function Header() {
    return (
        <header className="site-header">
            <nav className="site-nav">
                <NavLink to="/" className="logo">
                    RacingWiki
                </NavLink>

                <div className="nav-links">
                    <NavLink to="/seasons">Seasons</NavLink>
                    <NavLink to="/drivers">Drivers</NavLink>
                    <NavLink to="/constructors">Constructors</NavLink>
                    <NavLink to="/circuits">Circuits</NavLink>
                </div>
            </nav>
        </header>
    )
}

export default Header