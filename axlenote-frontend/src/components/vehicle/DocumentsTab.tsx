import { useState } from 'react'
import { formatDate } from '../../utils'
import { type Document } from '../../types'

interface DocumentsTabProps {
  documents: Document[]
  onAddDocument: () => void
  onDelete?: (docId: number) => void
}

export default function DocumentsTab({ documents, onAddDocument, onDelete }: DocumentsTabProps) {
  const [query, setQuery] = useState('')
  const [activeTag, setActiveTag] = useState<string | null>(null)

  const allTags = Array.from(new Set(
    documents.flatMap(d => d.tags.split(',').map(t => t.trim()).filter(Boolean))
  )).sort()

  const q = query.trim().toLowerCase()
  const filtered = documents.filter(d => {
    if (activeTag && !d.tags.split(',').map(t => t.trim()).includes(activeTag)) return false
    if (!q) return true
    return d.name.toLowerCase().includes(q)
      || d.type.toLowerCase().includes(q)
      || d.tags.toLowerCase().includes(q)
  })

  if (documents.length === 0) {
    return (
      <div className="text-center py-12 text-neutral-500 border-2 border-dashed border-neutral-800 rounded-xl">
        <p className="mb-4">No documents uploaded.</p>
        <button
          className="text-emerald-500 hover:text-emerald-400 font-bold underline underline-offset-4 cursor-pointer"
          onClick={onAddDocument}
        >
          + Add Document
        </button>
      </div>
    )
  }

  return (
    <div>
      <div className="flex items-center justify-between gap-4 mb-4">
        <input
          type="text"
          placeholder="Search by name, type or tag..."
          value={query}
          onChange={e => setQuery(e.target.value)}
          className="w-full max-w-xs bg-white dark:bg-neutral-900 border border-neutral-200 dark:border-white/5 rounded-lg px-3 py-1.5 text-sm text-neutral-900 dark:text-white focus:outline-none focus:ring-2 focus:ring-violet-500/50 placeholder:text-neutral-400 dark:placeholder:text-zinc-600"
        />
        <button
          onClick={onAddDocument}
          className="flex items-center gap-2 bg-white dark:bg-neutral-900 hover:bg-neutral-50 dark:hover:bg-neutral-800 text-neutral-900 dark:text-white px-3 py-1.5 rounded-lg text-sm font-medium border border-neutral-200 dark:border-white/5 transition-colors cursor-pointer shrink-0"
        >
          <span>+</span> Add Document
        </button>
      </div>

      {allTags.length > 0 && (
        <div className="flex flex-wrap gap-2 mb-4">
          {allTags.map(tag => (
            <button
              key={tag}
              onClick={() => setActiveTag(activeTag === tag ? null : tag)}
              className={`px-2.5 py-1 rounded-full text-xs font-medium border transition-colors cursor-pointer ${activeTag === tag
                ? 'bg-violet-500/15 text-violet-600 dark:text-violet-300 border-violet-500/40'
                : 'bg-white dark:bg-neutral-900 text-neutral-500 dark:text-neutral-400 border-neutral-200 dark:border-white/10 hover:border-violet-500/30'}`}
            >
              #{tag}
            </button>
          ))}
        </div>
      )}

      {filtered.length === 0 ? (
        <div className="text-center py-10 text-neutral-500 border-2 border-dashed border-neutral-800 rounded-xl">
          No documents match your filters.
        </div>
      ) : (
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
          {filtered.map(d => (
            <div key={d.id} className="bg-white dark:bg-neutral-900 border border-neutral-200 dark:border-white/5 p-4 rounded-xl flex items-center justify-between group hover:border-violet-500/30 transition-all shadow-sm dark:shadow-none">
              <div className="flex items-start gap-3 min-w-0">
                <div className="w-10 h-10 rounded-lg bg-violet-500/10 text-violet-500 flex items-center justify-center text-xl shrink-0">📄</div>
                <div className="min-w-0">
                  <h4 className="font-bold text-neutral-900 dark:text-white text-sm truncate">{d.name}</h4>
                  <p className="text-neutral-500 text-xs">{d.type} {d.expiry_date && `• Expires ${formatDate(d.expiry_date)}`}</p>
                  {d.tags && (
                    <div className="flex flex-wrap gap-1 mt-1.5">
                      {d.tags.split(',').map(t => t.trim()).filter(Boolean).map((tag, i) => (
                        <span key={i} className="text-[10px] bg-violet-500/10 text-violet-600 dark:text-violet-400 px-1.5 py-0.5 rounded border border-violet-500/20">#{tag}</span>
                      ))}
                    </div>
                  )}
                </div>
              </div>
              <div className="flex items-center gap-1 shrink-0">
                <a href={d.file_url} target="_blank" rel="noopener noreferrer" className="text-violet-500 hover:text-violet-400 text-sm font-medium">View</a>
                {onDelete && (
                  <button
                    onClick={() => onDelete(d.id)}
                    className="p-1 hover:bg-red-500/10 rounded text-neutral-500 hover:text-red-500 transition-colors"
                    title="Delete"
                  >
                    <svg className="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16" /></svg>
                  </button>
                )}
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  )
}
