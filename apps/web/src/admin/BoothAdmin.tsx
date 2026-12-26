import { useCallback, useEffect, useState } from 'react'
import s from './BoothAdmin.module.css'
import { localTime } from './format'
import { useAction } from './use-action'
import type { Page } from './types'
import { A } from '@/components/A'
import { api } from '@/lib/api'

export interface BoothLead {
  id: number
  createdAt: string
  firstName: string
  lastName: string
  email: string
  phone: string
  partner1Name: string | null
  partner2Name: string | null
  eventDate: string | null
  venue: string | null
  setting: string | null
  collections: Array<string>
  notes: string | null
  syncedAt: string | null
}

interface SyncStatus {
  mode: string
  pending: number
  synced: number
  total: number
  target: string | null
  intervalMs: number
  lastRun: { at: string; message: string } | null
}

/** /admin/booth: leads taken on the kiosk, and their sync to the main site. */
export function BoothAdmin() {
  const [status, setStatus] = useState<SyncStatus | null>(null)
  const [leads, setLeads] = useState<Array<BoothLead> | null>(null)
  const [cursor, setCursor] = useState<string | null>(null)
  const sync = useAction()
  const list = useAction()
  const isBooth = status?.mode === 'booth'

  const loadStatus = useCallback(
    async () => setStatus(await api<SyncStatus>('/booth/sync/status')),
    [],
  )
  const loadLeads = useCallback(async (after: string | null) => {
    const query = new URLSearchParams({ limit: '25' })
    if (after) query.set('cursor', after)
    const page = await api<Page<BoothLead>>(`/booth/inquiries?${query}`)
    setLeads((before) => [...((after && before) || []), ...page.data])
    setCursor(page.nextCursor)
  }, [])

  useEffect(() => {
    void sync.run(loadStatus)
    void list.run(() => loadLeads(null))
    // Once, when the page opens.
  }, [])

  const drain = () =>
    sync.run(async () => {
      const { message } = await api<{ message: string }>('/booth/sync/drain', {
        method: 'POST',
      })
      await Promise.all([loadStatus(), loadLeads(null)])
      return message
    })

  async function remove(lead: BoothLead) {
    const name = `${lead.firstName} ${lead.lastName}`
    if (
      !confirm(
        `Delete the capture from ${name}? It stays in the database but leaves this list, the export and the sync.`,
      )
    )
      return
    try {
      await api(`/booth/inquiries/${lead.id}`, { method: 'DELETE' })
      setLeads((before) => before?.filter((l) => l.id !== lead.id) ?? null)
      await loadStatus()
    } catch (err) {
      alert(err instanceof Error ? err.message : 'Delete failed')
    }
  }

  let auto = '…'
  if (status)
    auto = !isBooth
      ? 'off (not a booth)'
      : status.intervalMs > 0
        ? `every ${Math.round(status.intervalMs / 1000)}s`
        : 'manual only'
  const facts = [
    ['Mode', status && (isBooth ? 'Booth laptop' : 'Main site')],
    ['Waiting for prod', status && String(status.pending)],
    ['Synced', status && String(status.synced)],
    ['Target', status && (status.target ?? 'not set')],
    ['Auto drain', auto],
    [
      'Last run',
      status &&
        (status.lastRun
          ? `${localTime(status.lastRun.at)} · ${status.lastRun.message}`
          : 'none yet'),
    ],
  ]

  return (
    <div className={s.page}>
      <header className={s.head}>
        <p className={`eyebrow ${s.eyebrow}`}>— admin · expo booth —</p>
        <h1 className="font-deco">leads from the booth.</h1>
        <p className={s.headSub}>
          Captured on the <A href="/booth">/booth</A> kiosk. A booth laptop
          keeps its own copy and pushes rows to the main site when it is online.
        </p>
      </header>

      <section className={s.block}>
        <h2>Sync</h2>
        <dl className={s.syncGrid}>
          {facts.map(([label, value]) => (
            <div key={label}>
              <dt>{label}</dt>
              <dd>{value ?? '…'}</dd>
            </div>
          ))}
        </dl>
        <div className={s.actions}>
          <button
            type="button"
            className="btn-gold"
            disabled={!isBooth || sync.busy}
            title={
              isBooth ? undefined : 'Only a booth-mode server drains to prod.'
            }
            onClick={drain}
          >
            Drain now
          </button>
          <span className={s.status} aria-live="polite">
            {sync.note}
          </span>
        </div>
      </section>

      <section className={s.block}>
        <div className={s.listHead}>
          <h2>
            Captures{' '}
            <span className={s.count}>{status && `(${status.total})`}</span>
          </h2>
          <a className="btn-ghost" href="/api/v1/booth/export.csv" download>
            Export CSV
          </a>
        </div>
        {leads?.length === 0 && (
          <p className={s.empty}>No booth captures yet.</p>
        )}
        <ul className={s.list}>
          {leads?.map((lead) => (
            <Lead key={lead.id} lead={lead} onDelete={() => remove(lead)} />
          ))}
        </ul>
        <div className={s.actions}>
          <button
            type="button"
            className="btn-ghost"
            hidden={!cursor}
            disabled={list.busy}
            onClick={() => list.run(() => loadLeads(cursor))}
          >
            Load more
          </button>
          <span className={s.status} aria-live="polite">
            {list.busy ? 'Loading…' : list.note}
          </span>
        </div>
      </section>
    </div>
  )
}

function Lead({ lead, onDelete }: { lead: BoothLead; onDelete: () => void }) {
  const couple = [lead.partner1Name, lead.partner2Name]
  const facts: Array<[string, string | null]> = [
    ['Email', lead.email],
    ['Phone', lead.phone],
    ['Couple', couple.filter(Boolean).join(' & ')],
    ['Date', lead.eventDate],
    ['Venue', lead.venue],
    ['Setting', lead.setting],
    ['Interested', lead.collections.join(', ')],
    ['Captured', localTime(lead.createdAt)],
    ['Synced', lead.syncedAt && localTime(lead.syncedAt)],
  ]
  return (
    <li className={s.row}>
      <div className={s.rowHead}>
        <span className={s.rowName}>
          {`${lead.firstName} ${lead.lastName}`.trim()}
        </span>
        <span className={`${s.pill} ${lead.syncedAt ? s.pillOk : s.pillWait}`}>
          {lead.syncedAt ? 'synced' : 'waiting'}
        </span>
      </div>
      <dl className={s.rowMeta}>
        {facts
          .filter(([, value]) => value)
          .map(([label, value]) => (
            <div key={label}>
              <dt>{label}</dt>
              <dd>{value}</dd>
            </div>
          ))}
      </dl>
      {lead.notes && <p className={s.rowNotes}>{lead.notes}</p>}
      <button type="button" className={s.del} onClick={onDelete}>
        Delete
      </button>
    </li>
  )
}
