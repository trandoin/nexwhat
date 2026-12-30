import React, { createContext, useContext, useState, useEffect } from 'react'
import { User } from '../types'
import { apiClient } from '../services/api'

interface AuthContextType {
  user: User | null
  token: string | null
  requestOtp: (email: string) => Promise<void>
  verifyOtp: (email: string, otp: string) => Promise<boolean>
  logout: () => void
  isLoading: boolean
}

const AuthContext = createContext<AuthContextType | undefined>(undefined)

export const AuthProvider: React.FC<{ children: React.ReactNode }> = ({ children }) => {
  const [user, setUser] = useState<User | null>(null)
  const [token, setToken] = useState<string | null>(localStorage.getItem('nexwhat_admin_token'))
  const [isLoading, setIsLoading] = useState<boolean>(true)

  useEffect(() => {
    const savedUser = localStorage.getItem('nexwhat_admin_user')
    // Clear any legacy insecure mock tokens immediately
    if (token === 'mock_jwt_token_super_admin_nexwhat') {
      localStorage.removeItem('nexwhat_admin_token')
      localStorage.removeItem('nexwhat_admin_user')
      setToken(null)
      setUser(null)
    }

    if (savedUser && token && token !== 'mock_jwt_token_super_admin_nexwhat') {
      try {
        setUser(JSON.parse(savedUser))
        setIsLoading(false)
        return
      } catch (e) {
        console.error('Failed to parse saved user', e)
      }
    }

    // Seamless SSO: verify if the browser already holds a valid Super Admin HttpOnly JWT cookie
    apiClient.get('/me')
      .then((resp) => {
        const me = resp.data?.data || resp.data
        if (me && me.is_super_admin === true) {
          const ssoUser: User = {
            id: me.id || '',
            email: me.email || '',
            name: me.full_name || me.name || 'Super Admin',
            role: me.role?.name || 'super_admin',
            is_super_admin: true,
            organization_id: me.organization_id || ''
          }
          localStorage.setItem('nexwhat_admin_token', 'cookie_session')
          localStorage.setItem('nexwhat_admin_user', JSON.stringify(ssoUser))
          setToken('cookie_session')
          setUser(ssoUser)
        }
      })
      .catch(() => {
        // Not authenticated via cookie — will redirect to Email OTP login
      })
      .finally(() => {
        setIsLoading(false)
      })
  }, [])

  const requestOtp = async (email: string): Promise<void> => {
    await apiClient.post('/admin/auth/request-otp', { email: email.trim() })
  }

  const verifyOtp = async (email: string, otp: string): Promise<boolean> => {
    const resp = await apiClient.post('/admin/auth/verify-otp', {
      email: email.trim(),
      otp: otp.trim()
    })

    const data = resp.data?.data || resp.data
    const receivedToken = data.token
    if (!receivedToken) {
      throw new Error('Authentication token missing from response')
    }

    const receivedUser: User = {
      id: data.user?.id || '',
      email: data.user?.email || email,
      name: data.user?.full_name || data.user?.name || 'Super Admin',
      role: data.user?.role?.name || 'super_admin',
      is_super_admin: !!data.user?.is_super_admin,
      organization_id: data.user?.organization_id || ''
    }

    localStorage.setItem('nexwhat_admin_token', receivedToken)
    localStorage.setItem('nexwhat_admin_user', JSON.stringify(receivedUser))
    setToken(receivedToken)
    setUser(receivedUser)
    return true
  }

  const logout = () => {
    apiClient.post('/auth/logout', {}).catch(() => {})
    localStorage.removeItem('nexwhat_admin_token')
    localStorage.removeItem('nexwhat_admin_user')
    sessionStorage.removeItem('nexwhat_master_unlocked')
    setToken(null)
    setUser(null)
  }

  return (
    <AuthContext.Provider value={{ user, token, requestOtp, verifyOtp, logout, isLoading }}>
      {children}
    </AuthContext.Provider>
  )
}

export const useAuth = () => {
  const ctx = useContext(AuthContext)
  if (!ctx) throw new Error('useAuth must be used within an AuthProvider')
  return ctx
}
