import { ArrowRight, Plus } from 'lucide-react'
import { Button } from './components/ui/button'
import { Routes, Route, Link } from 'react-router-dom'
import ListingDetails from './pages/ListingDetails'
import AddEditListing from './pages/AddEditListing'

function Home() {
  return (
    <main className="min-h-screen bg-slate-50 text-slate-900 px-6 py-10">
      <div className="mx-auto flex max-w-3xl flex-col gap-6 rounded-3xl border border-slate-200 bg-white p-10 shadow-lg">
        <div className="flex justify-between items-start">
          <div>
            <p className="text-sm font-semibold uppercase tracking-[0.2em] text-slate-500">Listings MFE</p>
            <h1 className="mt-4 text-4xl font-semibold tracking-tight text-slate-900">TypeScript + Tailwind + shadcn</h1>
            <p className="mt-4 max-w-2xl text-base leading-7 text-slate-600">
              This React microfrontend is now configured with TypeScript, Tailwind CSS, and a shadcn-style button component.
            </p>
          </div>
          <Link to="/add">
            <Button size="lg" className="bg-primary hover:bg-primary/90 text-white">
              <Plus className="w-4 h-4 mr-2" /> Add Listing
            </Button>
          </Link>
        </div>

        <div className="flex flex-wrap items-center gap-3">
          <Link to="/1">
            <Button variant="outline" size="lg">
              View Mock Listing <ArrowRight className="ml-2 h-4 w-4" />
            </Button>
          </Link>
          <Link to="/edit/1">
            <Button variant="outline" size="lg">
              Edit Mock Listing <ArrowRight className="ml-2 h-4 w-4" />
            </Button>
          </Link>
        </div>
      </div>
    </main>
  )
}

function App() {
  return (
    <Routes>
      <Route path="/" element={<Home />} />
      <Route path="/add" element={<AddEditListing />} />
      <Route path="/edit/:id" element={<AddEditListing />} />
      <Route path="/:id" element={<ListingDetails />} />
    </Routes>
  )
}

export default App
