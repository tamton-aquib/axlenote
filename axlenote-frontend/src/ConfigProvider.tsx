import { useEffect, useState, type ReactNode } from 'react'
import { ConfigContext, type AppConfig, defaultConfig } from './config'

export default function ConfigProvider({ children }: { children: ReactNode }) {
    const [config, setConfig] = useState<AppConfig>(defaultConfig)

    useEffect(() => {
        fetch('/api/v1/config')
            .then(r => r.json())
            .then(d => {
                if (d.currency) setConfig({ currency: d.currency, metrics_unit: d.metrics_unit || 'km', auth_enabled: d.auth_enabled || false })
            })
            .catch(() => { /* use defaults */ })
    }, [])

    return <ConfigContext.Provider value={config}>{children}</ConfigContext.Provider>
}
