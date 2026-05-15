import { Routes, Route } from 'react-router-dom'
import { Landing } from './ui/landing'
import { ArrowRight } from 'lucide-react'
import { Button } from './components/ui/button'
import { Routes, Route } from 'react-router-dom'
import ListingDetails from './pages/ListingDetails'

function Home() {
  return (
    <Routes>
      <Route path="/" element={<Landing />} />
    </Routes>
  )
}

function App() {
  return (
    <Routes>
      <Route path="/" element={<Home />} />
      <Route path="/:id" element={<ListingDetails />} />
    </Routes>
  )
}

export default App
