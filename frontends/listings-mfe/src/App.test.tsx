import { render, screen } from '@testing-library/react'
import App from './App'

describe('App', () => {
  test('renders the listings microfrontend header', () => {
    render(<App />)
    const header = screen.getByText(/listings mfe/i)
    expect(header).toBeInTheDocument()
  })
})
