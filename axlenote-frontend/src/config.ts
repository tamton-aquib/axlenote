import { createContext, useContext } from 'react'

export interface AppConfig {
    currency: string
    metrics_unit: string
    auth_enabled: boolean
}

export const defaultConfig: AppConfig = { currency: '₹', metrics_unit: 'km', auth_enabled: false }
export const ConfigContext = createContext<AppConfig>(defaultConfig)

export function useConfig() {
    return useContext(ConfigContext)
}
