import { Routes, Route } from 'react-router-dom'
import ListingDetails from './pages/ListingDetails'
import { LandingPage } from './pages/LandingPage'

function App() {
  return (
    <Routes>
      <Route path="/" element={<LandingPage />} />
      <Route path="/:id" element={<ListingDetails />} />
    </Routes>
  )
}

export default App
