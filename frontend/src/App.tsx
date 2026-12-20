import './App.css'

import { BrowserRouter, Routes, Route } from 'react-router-dom'

import Home from './pages/Home'
import Seasons from './pages/Seasons'
import Drivers from './pages/Drivers'
import Driver from './pages/Driver'
import Constructors from './pages/Constructors'
import Constructor from './pages/Constructor'
import Circuits from './pages/Circuits'
import Circuit from './pages/Circuit'
import Header from './components/Header'
import Season from './pages/Season'
import Race from './pages/Race'


function App() {
  return (
    <BrowserRouter>
      <Header />

      <Routes>
        <Route path="/" element={<Home />} />
        <Route path="/seasons" element={<Seasons />} />
        <Route path="/drivers" element={<Drivers />} />
        <Route path="/drivers/:driverId" element={<Driver />} />
        <Route path="/constructors" element={<Constructors />} />
        <Route path="/constructors/:constructorId" element={<Constructor />} />        <Route path="/circuits" element={<Circuits />} />
        <Route path="/seasons/:year" element={<Season />} />
        <Route path="/seasons/:year/races/:round" element={<Race />} />
        <Route path="/circuits/:circuitId" element={<Circuit />} />
      </Routes>
    </BrowserRouter>
  )
}

export default App