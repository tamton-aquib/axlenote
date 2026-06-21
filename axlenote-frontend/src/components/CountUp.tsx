import { useEffect, useRef, useState } from 'react'

interface CountUpProps {
    end: number
    duration?: number
    decimals?: number
    prefix?: string
    suffix?: string
}

export default function CountUp({ end, duration = 1000, decimals = 0, prefix = '', suffix = '' }: CountUpProps) {
    const [count, setCount] = useState(0)
    const rafRef = useRef<number>(0)

    useEffect(() => {
        if (rafRef.current) cancelAnimationFrame(rafRef.current)

        let startTime: number | null = null

        const animate = (timestamp: number) => {
            if (!startTime) startTime = timestamp
            const progress = timestamp - startTime
            const percentage = Math.min(progress / duration, 1)
            const ease = 1 - Math.pow(1 - percentage, 4)
            const currentCount = ease * end
            setCount(currentCount)

            if (progress < duration) {
                rafRef.current = requestAnimationFrame(animate)
            } else {
                setCount(end)
            }
        }

        rafRef.current = requestAnimationFrame(animate)

        return () => {
            if (rafRef.current) cancelAnimationFrame(rafRef.current)
        }
    }, [end, duration])

    return (
        <span>
            {prefix}
            {count.toLocaleString(undefined, {
                minimumFractionDigits: decimals,
                maximumFractionDigits: decimals,
            })}
            {suffix}
        </span>
    )
}
