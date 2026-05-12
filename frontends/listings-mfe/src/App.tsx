import { Routes, Route } from 'react-router-dom'
import { Landing } from './ui/landing'
import { ArrowRight } from 'lucide-react'
import { Button } from './components/ui/button'

function App() {
  return (
    <Routes>
      <Route path="/" element={<Landing />} />
    </Routes>
  )
}

export default App
