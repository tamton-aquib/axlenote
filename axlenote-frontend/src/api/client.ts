import { getToken } from '../auth/token'

export class ApiError extends Error {
    status: number

    constructor(status: number, message: string) {
        super(message)
        this.name = 'ApiError'
        this.status = status
    }
}

interface RequestOptions {
    method?: 'GET' | 'POST' | 'PUT' | 'DELETE'
    body?: unknown
}

async function request<T>(path: string, { method = 'GET', body }: RequestOptions = {}): Promise<T> {
    const token = getToken()
    const headers = new Headers({ 'Content-Type': 'application/json' })
    if (token) {
        headers.set('Authorization', `Bearer ${token}`)
    }

    const res = await fetch(path, {
        method,
        headers,
        body: body === undefined ? undefined : JSON.stringify(body),
    })

    if (!res.ok) {
        const data = await res.json().catch(() => ({}))
        throw new ApiError(res.status, data?.error || `Request failed (${res.status})`)
    }

    return res.json() as Promise<T>
}

export const api = {
    get: <T>(path: string) => request<T>(path),
    post: <T>(path: string, body?: unknown) => request<T>(path, { method: 'POST', body }),
    put: <T>(path: string, body?: unknown) => request<T>(path, { method: 'PUT', body }),
    del: <T>(path: string) => request<T>(path, { method: 'DELETE' }),
}
