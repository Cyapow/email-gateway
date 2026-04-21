import { render, screen, waitFor } from '@testing-library/react'
import Dashboard from './page'
import { useAuth } from '@/context/AuthContext'
import { vi, describe, it, expect, beforeEach } from 'vitest'

// Mock useAuth
vi.mock('@/context/AuthContext', () => ({
  useAuth: vi.fn(),
}))

describe('Dashboard Page', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    fetchMock.resetMocks()
  })

  it('shows loading state initially', async () => {
    vi.mocked(useAuth).mockReturnValue({
      token: 'test-token',
      user: { email: 'test@example.com' },
      loading: false,
      login: vi.fn(),
      logout: vi.fn(),
    })

    fetchMock.mockResponse(async () => {
      return new Promise(resolve => setTimeout(() => resolve(JSON.stringify([])), 100))
    })

    render(<Dashboard />)

    expect(screen.getByText(/Loading emails.../i)).toBeInTheDocument()
  })

  it('renders a list of emails', async () => {
    vi.mocked(useAuth).mockReturnValue({
      token: 'test-token',
      user: { email: 'test@example.com' },
      loading: false,
      login: vi.fn(),
      logout: vi.fn(),
    })

    const mockEmails = [
      {
        ID: 1,
        Subject: 'Test Email',
        From: 'from@example.com',
        To: 'to@example.com',
        Status: 'Sent',
        CreatedAt: new Date().toISOString(),
      }
    ]

    fetchMock.mockResponse(JSON.stringify(mockEmails))

    render(<Dashboard />)

    await waitFor(() => {
      expect(screen.getByText('Test Email')).toBeInTheDocument()
      expect(screen.getByText('Sent')).toBeInTheDocument()
    })
  })

  it('shows empty state when no emails are returned', async () => {
    vi.mocked(useAuth).mockReturnValue({
      token: 'test-token',
      user: { email: 'test@example.com' },
      loading: false,
      login: vi.fn(),
      logout: vi.fn(),
    })

    fetchMock.mockResponse(JSON.stringify([]))

    render(<Dashboard />)

    await waitFor(() => {
      expect(screen.getByText(/No emails found/i)).toBeInTheDocument()
    })
  })
})
