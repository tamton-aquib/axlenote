import { useState } from 'react'

interface LoginPageProps {
    onLogin: (password: string) => Promise<void>
    error: string | null
    loading: boolean
}

export default function LoginPage({ onLogin, error, loading }: LoginPageProps) {
    const [password, setPassword] = useState('')

    const handleSubmit = (e: React.FormEvent) => {
        e.preventDefault()
        onLogin(password)
    }

    return (
        <div className="min-h-screen bg-zinc-950 flex items-center justify-center px-4">
            <div className="w-full max-w-md">
                <div className="text-center mb-8">
                    <img src="/axlenote-favicon.png" alt="AxleNote" className="w-16 h-16 mx-auto mb-4 rounded-2xl shadow-lg shadow-violet-500/20" />
                    <h1 className="text-3xl font-black text-white tracking-tight">AxleNote</h1>
                    <p className="text-zinc-500 mt-2">Enter your password to continue</p>
                </div>

                <form onSubmit={handleSubmit} className="bg-zinc-900 border border-white/5 rounded-2xl p-8 shadow-xl">
                    <div className="mb-6">
                        <label className="block text-sm font-medium text-zinc-400 mb-2">Password</label>
                        <input
                            type="password"
                            required
                            autoFocus
                            placeholder="••••••••"
                            className="w-full rounded-xl bg-zinc-950 border border-white/5 px-4 py-3 text-white focus:outline-none focus:ring-2 focus:ring-violet-500/50 placeholder:text-zinc-700 disabled:opacity-50 disabled:cursor-not-allowed"
                            value={password}
                            onChange={e => setPassword(e.target.value)}
                            disabled={loading}
                        />
                    </div>

                    {error && (
                        <p className="text-red-400 text-sm text-center mb-4">{error}</p>
                    )}

                    <button
                        type="submit"
                        disabled={loading || !password}
                        className="w-full rounded-xl bg-violet-600 px-4 py-3 text-white hover:bg-violet-500 font-bold transition-all shadow-lg shadow-violet-500/20 disabled:opacity-50 disabled:hover:bg-violet-600"
                    >
                        {loading ? 'Signing in...' : 'Sign In'}
                    </button>
                </form>
            </div>
        </div>
    )
}
