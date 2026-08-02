import { useState } from 'react'
import Modal from './Modal'
import { api } from '../api/client'

interface AddDocumentModalProps {
    isOpen: boolean
    onClose: () => void
    onSuccess: () => void
    vehicleId: number
}

export default function AddDocumentModal({ isOpen, onClose, onSuccess, vehicleId }: AddDocumentModalProps) {
    const [formData, setFormData] = useState({
        name: '',
        type: 'General',
        file_url: '',
        expiry_date: '',
        notes: '',
        tags: ''
    })
    const [loading, setLoading] = useState(false)
    const [error, setError] = useState<string | null>(null)

    const handleSubmit = async (e: React.FormEvent) => {
        e.preventDefault()
        setLoading(true)
        setError(null)
        try {
            const payload = {
                vehicle_id: vehicleId,
                ...formData,
                tags: formData.tags.split(',').map(t => t.trim()).filter(Boolean).join(', ')
            }

            await api.post('/api/v1/documents', payload)
            onSuccess()
            onClose()
            setFormData({
                name: '',
                type: 'General',
                file_url: '',
                expiry_date: '',
                notes: '',
                tags: ''
            })
        } catch (error) {
            console.error(error)
            setError(error instanceof Error ? error.message : "Network error. Please try again.")
        } finally {
            setLoading(false)
        }
    }

    const inputClass = "w-full rounded-xl bg-neutral-50 dark:bg-zinc-950 border border-neutral-200 dark:border-white/5 px-4 py-2 text-neutral-900 dark:text-white focus:outline-none focus:ring-2 focus:ring-violet-500/50 placeholder:text-neutral-400 dark:placeholder:text-zinc-700 disabled:opacity-50 disabled:cursor-not-allowed"

    return (
        <Modal isOpen={isOpen} onClose={onClose} title="Add Document">
            <form onSubmit={handleSubmit} className="space-y-4">
                <div>
                    <label className="block text-sm font-medium text-neutral-500 dark:text-zinc-400 mb-1">Document Name</label>
                    <input
                        type="text"
                        required
                        placeholder="e.g. Vehicle Registration"
                        className={inputClass}
                        value={formData.name}
                        onChange={e => setFormData({ ...formData, name: e.target.value })}
                        disabled={loading}
                    />
                </div>

                <div className="grid grid-cols-2 gap-4">
                    <div>
                        <label className="block text-sm font-medium text-neutral-500 dark:text-zinc-400 mb-1">Type</label>
                        <select
                            className={inputClass + " appearance-none cursor-pointer"}
                            value={formData.type}
                            onChange={e => setFormData({ ...formData, type: e.target.value })}
                            disabled={loading}
                        >
                            <option value="General">General</option>
                            <option value="Registration">Registration</option>
                            <option value="Insurance">Insurance</option>
                            <option value="License">License</option>
                            <option value="Other">Other</option>
                        </select>
                    </div>
                    <div>
                        <label className="block text-sm font-medium text-neutral-500 dark:text-zinc-400 mb-1">Expiry Date <span className="text-neutral-500 dark:text-zinc-600 text-xs">(Optional)</span></label>
                        <input
                            type="date"
                            className={inputClass}
                            value={formData.expiry_date}
                            onChange={e => setFormData({ ...formData, expiry_date: e.target.value })}
                            disabled={loading}
                        />
                    </div>
                </div>

                <div>
                    <label className="block text-sm font-medium text-neutral-500 dark:text-zinc-400 mb-1">File URL</label>
                    <input
                        type="url"
                        required
                        placeholder="https://..."
                        className={inputClass}
                        value={formData.file_url}
                        onChange={e => setFormData({ ...formData, file_url: e.target.value })}
                        disabled={loading}
                    />
                </div>

                <div>
                    <label className="block text-sm font-medium text-neutral-500 dark:text-zinc-400 mb-1">Tags <span className="text-neutral-500 dark:text-zinc-600 text-xs">(comma-separated, optional)</span></label>
                    <input
                        type="text"
                        placeholder="e.g. warranty, paid, important"
                        className={inputClass}
                        value={formData.tags}
                        onChange={e => setFormData({ ...formData, tags: e.target.value })}
                        disabled={loading}
                    />
                </div>

                <div>
                    <label className="block text-sm font-medium text-neutral-500 dark:text-zinc-400 mb-1">Notes</label>
                    <textarea
                        className={inputClass + " min-h-[80px]"}
                        value={formData.notes}
                        onChange={e => setFormData({ ...formData, notes: e.target.value })}
                        disabled={loading}
                    />
                </div>

                {error && <p className="text-red-400 text-sm text-center">{error}</p>}

                <button
                    type="submit"
                    disabled={loading}
                    className="w-full rounded-xl bg-violet-600 px-4 py-3 text-white hover:bg-violet-500 font-bold transition-all shadow-lg shadow-violet-500/20 disabled:opacity-50 cursor-pointer"
                >
                    {loading ? 'Adding...' : 'Add Document'}
                </button>
            </form>
        </Modal>
    )
}
