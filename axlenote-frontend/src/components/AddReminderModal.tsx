import { useState, useEffect } from 'react'
import Modal from './Modal'
import { type Reminder } from '../types'

interface AddReminderModalProps {
    isOpen: boolean
    onClose: () => void
    onSuccess: () => void
    vehicleId: number
    initialData?: Reminder | null
}

export default function AddReminderModal({ isOpen, onClose, onSuccess, vehicleId, initialData }: AddReminderModalProps) {
    const defaultForm = {
        title: '',
        type: 'Service',
        due_date: '',
        due_odometer: 0,
        is_recurring: false,
        interval_km: 0,
        interval_months: 0,
        notes: '',
    }

    const [formData, setFormData] = useState(defaultForm)
    const [loading, setLoading] = useState(false)
    const [error, setError] = useState<string | null>(null)

    useEffect(() => {
        if (isOpen && initialData) {
            setFormData({
                title: initialData.title,
                type: initialData.type || 'Service',
                due_date: initialData.due_date || '',
                due_odometer: initialData.due_odometer || 0,
                is_recurring: initialData.is_recurring,
                interval_km: initialData.interval_km || 0,
                interval_months: initialData.interval_months || 0,
                notes: initialData.notes,
            })
        } else if (isOpen && !initialData) {
            setFormData(defaultForm)
        }
        setError(null)
    }, [isOpen, initialData])

    const handleSubmit = async (e: React.FormEvent) => {
        e.preventDefault()
        setLoading(true)
        setError(null)
        try {
            const payload = {
                vehicle_id: vehicleId,
                ...formData,
            }

            const url = initialData ? `/api/v1/reminders/${initialData.id}` : '/api/v1/reminders'
            const method = initialData ? 'PUT' : 'POST'

            const res = await fetch(url, {
                method: method,
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify(payload)
            })
            if (res.ok) {
                onSuccess()
                onClose()
                setFormData(defaultForm)
            } else {
                const body = await res.json().catch(() => ({}))
                setError(body?.error || "Failed to save reminder")
            }
        } catch (error) {
            console.error(error)
            setError("Network error. Please try again.")
        } finally {
            setLoading(false)
        }
    }

    const inputClass = "w-full rounded-xl bg-neutral-50 dark:bg-zinc-950 border border-neutral-200 dark:border-white/5 px-4 py-2 text-neutral-900 dark:text-white focus:outline-none focus:ring-2 focus:ring-violet-500/50 disabled:opacity-50 disabled:cursor-not-allowed"
    const smallInputClass = "w-full rounded-lg bg-neutral-50 dark:bg-zinc-950 border border-neutral-200 dark:border-white/5 px-3 py-1.5 text-neutral-900 dark:text-white text-sm focus:outline-none focus:ring-1 focus:ring-violet-500/50 disabled:opacity-50 disabled:cursor-not-allowed"

    return (
        <Modal isOpen={isOpen} onClose={onClose} title={initialData ? "Edit Reminder" : "Set Reminder"}>
            <form onSubmit={handleSubmit} className="space-y-4">
                <div className="grid grid-cols-3 gap-4">
                    <div className="col-span-2">
                        <label className="block text-sm font-medium text-neutral-500 dark:text-zinc-400 mb-1">Title</label>
                        <input
                            type="text"
                            required
                            placeholder="e.g. Oil Change"
                            className={inputClass}
                            value={formData.title}
                            onChange={e => setFormData({ ...formData, title: e.target.value })}
                            disabled={loading}
                        />
                    </div>
                    <div className="col-span-1">
                        <label className="block text-sm font-medium text-neutral-500 dark:text-zinc-400 mb-1">Type</label>
                        <select
                            className={inputClass + " appearance-none cursor-pointer"}
                            value={formData.type}
                            onChange={e => setFormData({ ...formData, type: e.target.value })}
                            disabled={loading}
                        >
                            <option value="Service">Service</option>
                            <option value="Paperwork">Paperwork</option>
                            <option value="Insurance">Insurance</option>
                            <option value="Other">Other</option>
                        </select>
                    </div>
                </div>

                <div className="grid grid-cols-2 gap-4">
                    <div>
                        <label className="block text-sm font-medium text-neutral-500 dark:text-zinc-400 mb-1">Due Date</label>
                        <input
                            type="date"
                            className={inputClass}
                            value={formData.due_date}
                            onChange={e => setFormData({ ...formData, due_date: e.target.value })}
                            disabled={loading}
                        />
                    </div>
                    <div>
                        <label className="block text-sm font-medium text-neutral-500 dark:text-zinc-400 mb-1">Due Odometer</label>
                        <input
                            type="number"
                            className={inputClass}
                            value={formData.due_odometer}
                            onChange={e => setFormData({ ...formData, due_odometer: parseInt(e.target.value) })}
                            disabled={loading}
                        />
                    </div>
                </div>

                <div className="bg-neutral-50 dark:bg-zinc-900 border border-neutral-200 dark:border-white/5 p-4 rounded-xl">
                    <div className="flex items-center gap-3 mb-3">
                        <input
                            type="checkbox"
                            id="is_recurring"
                            checked={formData.is_recurring}
                            onChange={e => setFormData({ ...formData, is_recurring: e.target.checked })}
                            className="w-5 h-5 rounded border-neutral-300 dark:border-zinc-700 bg-white dark:bg-zinc-800 text-violet-500 focus:ring-violet-500/50 cursor-pointer accent-violet-500 disabled:opacity-50 disabled:cursor-not-allowed"
                            disabled={loading}
                        />
                        <label htmlFor="is_recurring" className="text-sm font-bold text-neutral-900 dark:text-white cursor-pointer select-none">Recurring Reminder</label>
                    </div>

                    {formData.is_recurring && (
                        <div className="grid grid-cols-2 gap-4 animate-in fade-in slide-in-from-top-2 duration-200">
                            <div>
                                <label className="block text-xs text-neutral-500 dark:text-zinc-500 mb-1 font-bold uppercase">Every (km)</label>
                                <input
                                    type="number"
                                    className={smallInputClass}
                                    value={formData.interval_km}
                                    onChange={e => setFormData({ ...formData, interval_km: parseInt(e.target.value) })}
                                    disabled={loading}
                                />
                            </div>
                            <div>
                                <label className="block text-xs text-neutral-500 dark:text-zinc-500 mb-1 font-bold uppercase">Every (months)</label>
                                <input
                                    type="number"
                                    className={smallInputClass}
                                    value={formData.interval_months}
                                    onChange={e => setFormData({ ...formData, interval_months: parseInt(e.target.value) })}
                                    disabled={loading}
                                />
                            </div>
                        </div>
                    )}
                </div>

                {error && <p className="text-red-400 text-sm text-center">{error}</p>}

                <button
                    type="submit"
                    disabled={loading}
                    className="w-full rounded-xl bg-violet-600 px-4 py-3 text-white hover:bg-violet-500 font-bold transition-all shadow-lg shadow-violet-500/20 disabled:opacity-50 cursor-pointer"
                >
                    {loading ? 'Saving...' : (initialData ? 'Update Reminder' : 'Set Reminder')}
                </button>
            </form>
        </Modal>
    )
}
