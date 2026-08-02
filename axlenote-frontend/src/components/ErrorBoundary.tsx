import { Component, type ReactNode } from 'react'

interface ErrorBoundaryProps {
    children: ReactNode
}

interface ErrorBoundaryState {
    hasError: boolean
}

export default class ErrorBoundary extends Component<ErrorBoundaryProps, ErrorBoundaryState> {
    state: ErrorBoundaryState = { hasError: false }

    static getDerivedStateFromError(): ErrorBoundaryState {
        return { hasError: true }
    }

    render() {
        if (this.state.hasError) {
            return (
                <div className="min-h-[60vh] flex flex-col items-center justify-center gap-4 text-center px-4">
                    <p className="text-5xl">😵</p>
                    <h1 className="text-xl font-bold text-neutral-900 dark:text-white">Something went wrong</h1>
                    <p className="text-neutral-500 dark:text-neutral-400 text-sm">An unexpected error occurred while rendering this page.</p>
                    <button
                        onClick={() => window.location.reload()}
                        className="mt-2 px-4 py-2 rounded-lg bg-violet-600 hover:bg-violet-500 text-white text-sm font-semibold transition-colors cursor-pointer"
                    >
                        Reload
                    </button>
                </div>
            )
        }
        return this.props.children
    }
}
