import { useState, useEffect, useCallback, lazy, Suspense } from 'react'
import { useParams, Link } from 'react-router-dom'
import { type Vehicle, type ServiceRecord, type FuelLog, type Reminder, type VehicleStats, type Document } from '../types'
import AddServiceModal from '../components/AddServiceModal'
import AddVehicleModal from '../components/AddVehicleModal'
import AddFuelModal from '../components/AddFuelModal'
import AddReminderModal from '../components/AddReminderModal'
import AddDocumentModal from '../components/AddDocumentModal'
import { StatsGrid, ServiceHistoryTab, FuelLogsTab, RemindersTab, DocumentsTab } from '../components/vehicle'
import { api } from '../api/client'
import clsx from 'clsx'

const AnalyticsTab = lazy(() => import('../components/vehicle/AnalyticsTab'))

type TabType = 'service' | 'fuel' | 'reminders' | 'documents' | 'analytics'

export default function VehicleDetails() {
  const { id } = useParams()
  const [vehicle, setVehicle] = useState<Vehicle | null>(null)
  const [services, setServices] = useState<ServiceRecord[]>([])
  const [fuelLogs, setFuelLogs] = useState<FuelLog[]>([])
  const [reminders, setReminders] = useState<Reminder[]>([])
  const [documents, setDocuments] = useState<Document[]>([])
  const [stats, setStats] = useState<VehicleStats | null>(null)
  const [loading, setLoading] = useState(true)
  const [fetchError, setFetchError] = useState<string | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [activeTab, setActiveTab] = useState<TabType>('service')

  const [isServiceModalOpen, setIsServiceModalOpen] = useState(false)
  const [editingService, setEditingService] = useState<ServiceRecord | null>(null)
  const [isEditVehicleModalOpen, setIsEditVehicleModalOpen] = useState(false)
  const [isFuelModalOpen, setIsFuelModalOpen] = useState(false)
  const [editingFuel, setEditingFuel] = useState<FuelLog | null>(null)
  const [isReminderModalOpen, setIsReminderModalOpen] = useState(false)
  const [editingReminder, setEditingReminder] = useState<Reminder | null>(null)
  const [isDocumentModalOpen, setIsDocumentModalOpen] = useState(false)

  const handleDeleteService = async (serviceId: number) => {
    if (!confirm("Delete this service record?")) return
    try {
      await api.del(`/api/v1/services/${serviceId}`)
      fetchData()
    } catch (e) { setError(e instanceof Error ? e.message : "Failed to delete service") }
  }

  const handleDeleteFuel = async (fuelId: number) => {
    if (!confirm("Delete this fuel log?")) return
    try {
      await api.del(`/api/v1/fuel/${fuelId}`)
      fetchData()
    } catch (e) { setError(e instanceof Error ? e.message : "Failed to delete fuel log") }
  }

  const handleDeleteReminder = async (reminderId: number) => {
    if (!confirm("Delete this reminder?")) return
    try {
      await api.del(`/api/v1/reminders/${reminderId}`)
      fetchData()
    } catch (e) { setError(e instanceof Error ? e.message : "Failed to delete reminder") }
  }

  const handleDeleteDocument = async (docId: number) => {
    if (!confirm("Delete this document?")) return
    try {
      await api.del(`/api/v1/documents/${docId}`)
      fetchData()
    } catch (e) { setError(e instanceof Error ? e.message : "Failed to delete document") }
  }

  const handleCompleteReminder = async (reminderId: number) => {
    try {
      await api.put(`/api/v1/reminders/${reminderId}/complete`)
      fetchData()
    } catch (e) { setError(e instanceof Error ? e.message : "Failed to update reminder") }
  }

  const fetchData = useCallback(async () => {
    setLoading(true)
    setFetchError(null)
    setError(null)
    try {
      const [vRes, sRes, fRes, rRes, dRes, stRes] = await Promise.allSettled([
        api.get<{ data: Vehicle }>(`/api/v1/vehicles/${id}`),
        api.get<{ data: ServiceRecord[] }>(`/api/v1/vehicles/${id}/services`),
        api.get<{ data: FuelLog[] }>(`/api/v1/vehicles/${id}/fuel`),
        api.get<{ data: Reminder[] }>(`/api/v1/vehicles/${id}/reminders`),
        api.get<{ data: Document[] }>(`/api/v1/vehicles/${id}/documents`),
        api.get<{ data: VehicleStats }>(`/api/v1/vehicles/${id}/stats`),
      ])

      if (vRes.status === 'fulfilled') setVehicle(vRes.value.data)
      if (sRes.status === 'fulfilled') setServices(sRes.value.data || [])
      if (fRes.status === 'fulfilled') setFuelLogs(fRes.value.data || [])
      if (rRes.status === 'fulfilled') setReminders(rRes.value.data || [])
      if (dRes.status === 'fulfilled') setDocuments(dRes.value.data || [])
      if (stRes.status === 'fulfilled') setStats(stRes.value.data || null)

      if (vRes.status === 'rejected' && sRes.status === 'rejected' && fRes.status === 'rejected'
        && rRes.status === 'rejected' && dRes.status === 'rejected' && stRes.status === 'rejected') {
        setFetchError("Failed to load vehicle data. The API may be unreachable.")
      }
    } catch (error) {
      console.error(error)
      setFetchError("Network error. Check your connection and try again.")
    } finally {
      setLoading(false)
    }
  }, [id])

  useEffect(() => {
    if (id) fetchData()
  }, [id, fetchData])

  if (loading) return <div className="text-center py-12 text-neutral-500">Loading details...</div>
  if (!vehicle) return <div className="text-center py-12 text-neutral-500">Vehicle not found</div>

  const totalServiceCost = services.reduce((sum, s) => sum + Number(s.cost), 0)
  const totalFuelCost = fuelLogs.reduce((sum, f) => sum + Number(f.total_cost), 0)
  const lifetimeCost = totalServiceCost + totalFuelCost
  const currentOdometer = Math.max(
    ...services.map(s => s.odometer),
    ...fuelLogs.map(f => f.odometer),
    0
  )

  let monthlyCost = 0
  const allDates = [...services.map(s => s.date), ...fuelLogs.map(f => f.date)].map(d => new Date(d).getTime())
  if (allDates.length > 0) {
    const minDate = Math.min(...allDates)
    const maxDate = new Date().getTime()
    const diffMonths = Math.max(1, (maxDate - minDate) / (1000 * 60 * 60 * 24 * 30))
    monthlyCost = lifetimeCost / diffMonths
  }

  const tabs: { key: TabType; label: string }[] = [
    { key: 'service', label: 'Service History' },
    { key: 'fuel', label: 'Fuel Logs' },
    { key: 'reminders', label: 'Reminders' },
    { key: 'documents', label: 'Documents' },
    { key: 'analytics', label: 'Analytics' },
  ]

  return (
    <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
      <AddServiceModal
        isOpen={isServiceModalOpen}
        onClose={() => { setIsServiceModalOpen(false); setEditingService(null) }}
        onSuccess={fetchData}
        vehicleId={vehicle.id}
        initialData={editingService}
      />
      <AddVehicleModal
        isOpen={isEditVehicleModalOpen}
        onClose={() => setIsEditVehicleModalOpen(false)}
        onSuccess={fetchData}
        initialData={vehicle}
      />
      <AddFuelModal
        isOpen={isFuelModalOpen}
        onClose={() => { setIsFuelModalOpen(false); setEditingFuel(null) }}
        onSuccess={fetchData}
        vehicleId={vehicle.id}
        initialData={editingFuel}
      />
      <AddReminderModal
        isOpen={isReminderModalOpen}
        onClose={() => { setIsReminderModalOpen(false); setEditingReminder(null) }}
        onSuccess={fetchData}
        vehicleId={vehicle.id}
        initialData={editingReminder}
      />
      <AddDocumentModal
        isOpen={isDocumentModalOpen}
        onClose={() => setIsDocumentModalOpen(false)}
        onSuccess={fetchData}
        vehicleId={vehicle.id}
      />

      {fetchError && (
        <div className="mb-6 bg-red-900/20 border border-red-500/30 rounded-xl px-4 py-3 text-red-400 text-sm flex items-center gap-2">
          <svg className="w-5 h-5 shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M12 8v4m0 4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" /></svg>
          <span>{fetchError}</span>
        </div>
      )}

      {error && (
        <div className="mb-6 bg-red-900/20 border border-red-500/30 rounded-xl px-4 py-3 text-red-400 text-sm flex items-center gap-2">
          <svg className="w-5 h-5 shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M12 8v4m0 4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" /></svg>
          <span>{error}</span>
          <button onClick={() => setError(null)} className="ml-auto text-red-400 hover:text-red-300 text-lg leading-none">&times;</button>
        </div>
      )}

      <div className="flex flex-col md:flex-row md:items-center justify-between gap-4 mb-8">
        <div className="flex items-center gap-4">
          <Link to="/" className="p-2 rounded-lg bg-white dark:bg-neutral-900 border border-neutral-200 dark:border-white/5 text-neutral-500 dark:text-neutral-400 hover:text-neutral-900 dark:hover:text-white transition-colors">
            <svg className="w-5 h-5" viewBox="0 0 20 20" fill="currentColor">
              <path fillRule="evenodd" d="M9.707 16.707a1 1 0 01-1.414 0l-6-6a1 1 0 010-1.414l6-6a1 1 0 011.414 1.414L5.414 9H17a1 1 0 110 2H5.414l4.293 4.293a1 1 0 010 1.414z" clipRule="evenodd" />
            </svg>
          </Link>
          <div>
            <div className="flex items-center gap-3">
              <h1 className="text-3xl font-extrabold text-neutral-900 dark:text-white tracking-tight">{vehicle.name}</h1>
              <button
                onClick={() => setIsEditVehicleModalOpen(true)}
                className="p-1.5 rounded-full hover:bg-neutral-100 dark:hover:bg-zinc-800 text-neutral-400 dark:text-neutral-500 hover:text-neutral-900 dark:hover:text-white transition-colors cursor-pointer"
                title="Edit Vehicle"
              >
                <svg className="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M15.232 5.232l3.536 3.536m-2.036-5.036a2.5 2.5 0 113.536 3.536L6.5 21.036H3v-3.572L16.732 3.732z" />
                </svg>
              </button>
            </div>
            <p className="text-neutral-500 dark:text-neutral-400 font-medium">{vehicle.year} {vehicle.make} {vehicle.model}</p>
          </div>
        </div>

        <div className="flex gap-2">
          <button onClick={() => setIsFuelModalOpen(true)} className="flex items-center gap-2 bg-white dark:bg-neutral-900 hover:bg-neutral-50 dark:hover:bg-neutral-800 text-neutral-900 dark:text-white px-4 py-2 rounded-lg font-medium transition-colors border border-neutral-200 dark:border-white/5 hover:border-emerald-500/20 cursor-pointer shadow-sm dark:shadow-none">
            <span className="text-emerald-500 text-base">⛽</span> Add Fuel
          </button>
          <button onClick={() => setIsServiceModalOpen(true)} className="flex items-center gap-2 bg-emerald-600 hover:bg-emerald-500 text-white px-4 py-2 rounded-lg font-medium transition-colors cursor-pointer shadow-lg shadow-emerald-500/20 hover:shadow-emerald-500/30">
            <span className="text-lg">🔧</span> Log Service
          </button>
          <button onClick={() => setIsReminderModalOpen(true)} className="p-2 bg-white dark:bg-neutral-900 hover:bg-neutral-50 dark:hover:bg-neutral-800 text-neutral-500 dark:text-neutral-300 rounded-lg border border-neutral-200 dark:border-white/5 hover:border-amber-500/20 transition-colors cursor-pointer shadow-sm dark:shadow-none" title="Set Reminder">
            <svg className="w-6 h-6" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M15 17h5l-1.405-1.405A2.032 2.032 0 0118 14.158V11a6.002 6.002 0 00-4-5.659V5a2 2 0 10-4 0v.341C7.67 6.165 6 8.388 6 11v3.159c0 .538-.214 1.055-.595 1.436L4 17h5m6 0v1a3 3 0 11-6 0v-1m6 0H9" />
            </svg>
          </button>
        </div>
      </div>

      <StatsGrid
        lifetimeCost={lifetimeCost}
        totalServiceCost={totalServiceCost}
        totalFuelCost={totalFuelCost}
        monthlyCost={monthlyCost}
        currentOdometer={currentOdometer}
        reminderCount={reminders.length}
      />

      <div className="flex space-x-1 border-b border-neutral-200 dark:border-white/5 mb-6 overflow-x-auto">
        {tabs.map(tab => (
          <button
            key={tab.key}
            className={clsx(
              "px-4 py-3 text-sm font-medium whitespace-nowrap transition-all cursor-pointer",
              activeTab === tab.key
                ? "text-emerald-600 dark:text-emerald-400 border-b-2 border-emerald-500"
                : "text-neutral-500 hover:text-neutral-900 dark:hover:text-white"
            )}
            onClick={() => setActiveTab(tab.key)}
          >
            {tab.label}
          </button>
        ))}
      </div>

      <div className="bg-white dark:bg-neutral-900/50 border border-neutral-200 dark:border-white/5 rounded-2xl p-6 shadow-sm dark:shadow-none">
        {activeTab === 'service' && (
          <ServiceHistoryTab
            services={services}
            onEdit={(s) => { setEditingService(s); setIsServiceModalOpen(true) }}
            onDelete={handleDeleteService}
          />
        )}

        {activeTab === 'fuel' && (
          <FuelLogsTab
            fuelLogs={fuelLogs}
            onEdit={(f) => { setEditingFuel(f); setIsFuelModalOpen(true) }}
            onDelete={handleDeleteFuel}
          />
        )}

        {activeTab === 'reminders' && (
          <RemindersTab
            reminders={reminders}
            currentOdometer={currentOdometer}
            onComplete={handleCompleteReminder}
            onEdit={(r) => { setEditingReminder(r); setIsReminderModalOpen(true) }}
            onDelete={handleDeleteReminder}
          />
        )}

        {activeTab === 'documents' && (
          <DocumentsTab
            documents={documents}
            onAddDocument={() => setIsDocumentModalOpen(true)}
            onDelete={handleDeleteDocument}
          />
        )}

        {activeTab === 'analytics' && stats && (
          <Suspense fallback={<div className="py-12 text-center text-neutral-500">Loading analytics...</div>}>
            <AnalyticsTab
              fuelLogs={fuelLogs}
              services={services}
              stats={stats}
            />
          </Suspense>
        )}
      </div>
    </div>
  )
}
