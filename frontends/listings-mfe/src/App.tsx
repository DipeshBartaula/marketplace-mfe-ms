import { Routes, Route } from 'react-router-dom'
import ListingDetails from './pages/ListingDetails'
import AddEditListing from './pages/AddEditListing'
import { LandingPage } from './pages/LandingPage'
import MyListings from './pages/MyListings'
import type { ShellProps } from './lib/shellAuth'

interface AppProps {
  shellProps?: ShellProps
}

function App({ shellProps }: AppProps) {
  return (
    <Routes>
      <Route path="/" element={<LandingPage shellProps={shellProps} />} />
      <Route path="/add" element={<AddEditListing shellProps={shellProps} />} />
      <Route path="/edit/:id" element={<AddEditListing shellProps={shellProps} />} />
      <Route path="/:id" element={<ListingDetails />} />
      <Route path="/my-listings" element={<MyListings shellProps={shellProps} />} />
    </Routes>
  )
}

export default App
