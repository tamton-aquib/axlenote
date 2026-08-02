import { useEffect, useState, type ReactNode } from 'react'
import { ConfigContext, type AppConfig, defaultConfig } from './config'
import { api } from './api/client'

export default function ConfigProvider({ children }: { children: ReactNode }) {
    const [config, setConfig] = useState<AppConfig>(defaultConfig)

    useEffect(() => {
        api.get<AppConfig>('/api/v1/config')
            .then(d => {
                if (d.currency) setConfig({ currency: d.currency, metrics_unit: d.metrics_unit || 'km', auth_enabled: d.auth_enabled || false })
            })
            .catch(() => { /* use defaults */ })
    }, [])

    return <ConfigContext.Provider value={config}>{children}</ConfigContext.Provider>
}
