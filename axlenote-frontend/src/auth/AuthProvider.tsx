/* eslint-disable react-refresh/only-export-components */
import { createContext, useContext, useState, useEffect, type ReactNode } from 'react'
import { getToken, setToken as storeToken } from './token'
import LoginPage from '../components/LoginPage'

interface AuthContextType {
    token: string | null
    authEnabled: boolean
    login: (password: string) => Promise<void>
    logout: () => void
}

const AuthContext = createContext<AuthContextType>({
    token: null,
    authEnabled: false,
    login: async () => {},
    logout: () => {},
})

export function useAuth() {
    return useContext(AuthContext)
}

export function AuthProvider({ children }: { children: ReactNode }) {
    const [token, setTokenState] = useState<string | null>(getToken)
    const [authEnabled, setAuthEnabled] = useState<boolean | null>(null)
    const [loginError, setLoginError] = useState<string | null>(null)
    const [loginLoading, setLoginLoading] = useState(false)

    useEffect(() => {
        fetch('/api/v1/config')
            .then(r => r.json())
            .then(data => setAuthEnabled(data.auth_enabled || false))
            .catch(() => setAuthEnabled(false))
    }, [])

    const login = async (password: string) => {
        setLoginLoading(true)
        setLoginError(null)
        try {
            const res = await fetch('/api/v1/login', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ password }),
            })
            if (!res.ok) {
                const body = await res.json().catch(() => ({}))
                throw new Error(body?.error || 'Login failed')
            }
            const data = await res.json()
            storeToken(data.data.token)
            setTokenState(data.data.token)
        } catch (err) {
            setLoginError(err instanceof Error ? err.message : 'Login failed')
        } finally {
            setLoginLoading(false)
        }
    }

    const logout = () => {
        storeToken(null)
        setTokenState(null)
    }

    if (authEnabled === null) {
        return (
            <div className="min-h-screen bg-zinc-950 flex items-center justify-center">
                <div className="inline-block animate-spin rounded-full h-8 w-8 border-t-2 border-b-2 border-violet-500"></div>
            </div>
        )
    }

    if (authEnabled && !token) {
        return <LoginPage onLogin={login} error={loginError} loading={loginLoading} />
    }

    return (
        <AuthContext.Provider value={{ token, authEnabled, login, logout }}>
            {children}
        </AuthContext.Provider>
    )
}
