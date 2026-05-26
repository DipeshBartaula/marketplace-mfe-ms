import { Routes, Route, Link } from 'react-router-dom'
import ListingDetails from './pages/ListingDetails'
import AddEditListing from './pages/AddEditListing'
import { LandingPage } from './pages/LandingPage'

function App() {
  return (
    <Routes>
      <Route path="/" element={<LandingPage />} />
      <Route path="/add" element={<AddEditListing />} />
      <Route path="/edit/:id" element={<AddEditListing />} />
      <Route path="/:id" element={<ListingDetails />} />
    </Routes>
  )
}

export default App
