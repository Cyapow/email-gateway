import { render, screen, waitFor, act } from '@testing-library/react'
import { AuthProvider, useAuth } from './AuthContext'
import Cookies from 'js-cookie'
import { vi, describe, it, expect, beforeEach } from 'vitest'

// Mock js-cookie
vi.mock('js-cookie', () => ({
  default: {
    get: vi.fn(),
    set: vi.fn(),
    remove: vi.fn(),
  },
}))

const TestComponent = () => {
  const { token, user, login, logout, loading } = useAuth()
  return (
    <div>
      <div data-testid="token">{token}</div>
      <div data-testid="user">{user?.email}</div>
      <div data-testid="loading">{loading.toString()}</div>
      <button onClick={() => login('test-token')}>Login</button>
      <button onClick={logout}>Logout</button>
    </div>
  )
}

describe('AuthContext', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    fetchMock.resetMocks()
  })

  it('initializes with no token', async () => {
    vi.mocked(Cookies.get).mockReturnValue(undefined)

    render(
      <AuthProvider>
        <TestComponent />
      </AuthProvider>
    )

    expect(screen.getByTestId('loading')).toHaveTextContent('false')
    expect(screen.getByTestId('token')).toHaveTextContent('')
  })

  it('initializes with token from cookies', async () => {
    vi.mocked(Cookies.get).mockReturnValue('saved-token')
    fetchMock.mockResponse(JSON.stringify({ email: 'test@example.com' }))

    render(
      <AuthProvider>
        <TestComponent />
      </AuthProvider>
    )

    await waitFor(() => {
      expect(screen.getByTestId('token')).toHaveTextContent('saved-token')
      expect(screen.getByTestId('user')).toHaveTextContent('test@example.com')
    })
  })

  it('handles login', async () => {
    fetchMock.mockResponse(JSON.stringify({ email: 'new@example.com' }))

    render(
      <AuthProvider>
        <TestComponent />
      </AuthProvider>
    )

    await act(async () => {
      screen.getByText('Login').click()
    })

    expect(Cookies.set).toHaveBeenCalledWith('token', 'test-token', { expires: 1 })
    await waitFor(() => {
      expect(screen.getByTestId('token')).toHaveTextContent('test-token')
      expect(screen.getByTestId('user')).toHaveTextContent('new@example.com')
    })
  })

  it('handles logout', async () => {
    vi.mocked(Cookies.get).mockReturnValue('some-token')
    fetchMock.mockResponse(JSON.stringify({ email: 'test@example.com' }))

    render(
      <AuthProvider>
        <TestComponent />
      </AuthProvider>
    )

    await waitFor(() => {
      expect(screen.getByTestId('token')).toHaveTextContent('some-token')
    })

    await act(async () => {
      screen.getByText('Logout').click()
    })

    expect(Cookies.remove).toHaveBeenCalledWith('token')
    expect(screen.getByTestId('token')).toHaveTextContent('')
    expect(screen.getByTestId('user')).toHaveTextContent('')
  })
})
