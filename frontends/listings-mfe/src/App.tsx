import { Routes, Route } from 'react-router-dom'
import ListingDetails from './pages/ListingDetails'
import AddEditListing from './pages/AddEditListing'
import { LandingPage } from './pages/LandingPage'
import MyListings from './pages/MyListings'

interface ShellProps {
  getAuthSnapshot?: () => { isAuthenticated: boolean }
  login?: () => Promise<void> | void
}

interface AppProps {
  shellProps?: ShellProps
}

function App({ shellProps }: AppProps) {
  return (
    <Routes>
      <Route path="/" element={<LandingPage shellProps={shellProps} />} />
      <Route path="/add" element={<AddEditListing />} />
      <Route path="/edit/:id" element={<AddEditListing />} />
      <Route path="/:id" element={<ListingDetails />} />
      <Route path="/my-listings" element={<MyListings />} />
    </Routes>
  )
}

export default App
