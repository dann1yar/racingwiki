import './App.css'

import { BrowserRouter, Routes, Route } from 'react-router-dom'

import Home from './pages/Home'
import Seasons from './pages/Seasons'
import Drivers from './pages/Drivers'
import Constructors from './pages/Constructors'
import Circuits from './pages/Circuits'
import Header from './components/Header'
import Season from './pages/Season'
import Race from './pages/Race'
import Driver from './pages/Driver'

function App() {
  return (
    <BrowserRouter>
      <Header />

      <Routes>
        <Route path="/" element={<Home />} />
        <Route path="/seasons" element={<Seasons />} />
        <Route path="/drivers" element={<Drivers />} />
        <Route path="/constructors" element={<Constructors />} />
        <Route path="/circuits" element={<Circuits />} />
        <Route path="/seasons/:year" element={<Season />} />
        <Route path="/seasons/:year/races/:round" element={<Race />} />
        <Route path="/drivers/:driverId" element={<Driver />} />
      </Routes>
    </BrowserRouter>
  )
}

export default App