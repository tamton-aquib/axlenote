import { getToken, setToken } from './token'

let interceptorActive = false

export function initFetchInterceptor() {
    if (interceptorActive) return
    interceptorActive = true

    const origFetch = window.fetch
    window.fetch = async (input, init) => {
        const token = getToken()
        if (token) {
            init = { ...init }
            init.headers = init.headers
                ? new Headers(init.headers)
                : new Headers()
            ;(init.headers as Headers).set('Authorization', `Bearer ${token}`)
        }

        const res = await origFetch(input, init)

        if (res.status === 401 && token) {
            const body = await res.clone().json().catch(() => ({}))
            if (body?.error !== 'Invalid password') {
                setToken(null)
                window.location.href = '/'
            }
        }

        return res
    }
}
