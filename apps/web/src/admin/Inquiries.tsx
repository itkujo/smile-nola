import { useRouter } from '@tanstack/react-router'
import { useState } from 'react'
import { shortDate } from './format'
import s from './Inquiries.module.css'
import type { Inquiry } from './types'
import { api } from '@/lib/api'
import { A } from '@/components/A'
import { cx } from '@/lib/cx'

export interface InquiryFilter {
  /** "open" is new and in conversation; "all" adds closed. */
  status: string
  source: string
  q: string
}

/** /admin/inquiries: every inquiry, filtered by status, source and search. */
export function Inquiries({
  rows: allRows,
  filter,
}: {
  rows: Array<Inquiry>
  filter: InquiryFilter
}) {
  const router = useRouter()
  const { status, source: sourceParam } = filter
  const q = filter.q.toLowerCase()

  const fromSite = (r: Inquiry) => r.source !== 'booth-expo'

  /** Synthetic filter — "open" matches anything that's not closed. */
  const isOpen = (value: string) => value !== 'closed'

  const filtered = allRows
    .filter((r) => {
      if (status === 'all') return true
      if (status === 'open') return isOpen(r.status)
      return r.status === status
    })
    .filter((r) => {
      if (sourceParam === 'all') return true
      if (sourceParam === 'booth-expo') return r.source === 'booth-expo'
      if (sourceParam === 'site') return fromSite(r)
      return r.source === sourceParam
    })
    .filter((r) => {
      if (!q) return true
      return (
        r.first_name.toLowerCase().includes(q) ||
        r.last_name.toLowerCase().includes(q) ||
        r.email.toLowerCase().includes(q) ||
        r.phone.toLowerCase().includes(q) ||
        (r.venue ?? '').toLowerCase().includes(q) ||
        (r.partner1_name ?? '').toLowerCase().includes(q) ||
        (r.partner2_name ?? '').toLowerCase().includes(q)
      )
    })

  // "Open" sits second because it's the default landing view and the
  // most-used filter. "All" stays as the explicit opt-out for audits.
  const FILTERS = [
    {
      value: 'open',
      label: 'Open',
      count: allRows.filter((r) => isOpen(r.status)).length,
    },
    {
      value: 'new',
      label: 'New',
      count: allRows.filter((r) => r.status === 'new').length,
    },
    {
      value: 'contacted',
      label: 'In conversation',
      count: allRows.filter((r) => r.status === 'contacted').length,
    },
    {
      value: 'closed',
      label: 'Closed',
      count: allRows.filter((r) => r.status === 'closed').length,
    },
    { value: 'all', label: 'All', count: allRows.length },
  ] as const

  const SOURCE_FILTERS = [
    { value: 'all', label: 'Every source', count: allRows.length },
    {
      value: 'site',
      label: 'Site forms',
      count: allRows.filter(fromSite).length,
    },
    {
      value: 'booth-expo',
      label: 'Booth (expo)',
      count: allRows.filter((r) => r.source === 'booth-expo').length,
    },
  ] as const

  /**
   * "open" is the default landing status; omitting `?status` from the URL
   * means open. Any non-default status (new, contacted, closed, all) is
   * preserved explicitly. Source defaults to "all" — different sentinel
   * because there's no daily-workflow equivalent for source filtering.
   */
  function buildHref(overrides: Record<string, string | null>): string {
    const params = new URLSearchParams()
    const next = {
      status: status === 'open' ? null : status,
      source: sourceParam === 'all' ? null : sourceParam,
      q: filter.q || null,
      ...overrides,
    }
    for (const [k, v] of Object.entries(next)) {
      if (v) params.set(k, v)
    }
    const qs = params.toString()
    return qs ? `/admin/inquiries?${qs}` : '/admin/inquiries'
  }

  // Export always carries the active filter — even when the filter is
  // "open" (the default landing). Omitting the param on the export URL
  // would default to "all", which would silently mismatch what the user
  // sees on the page.
  const exportHref =
    status === 'all'
      ? '/api/v1/inquiries/export.csv'
      : `/api/v1/inquiries/export.csv?status=${status}`

  return (
    <>
      <header className={s.head}>
        <div>
          <p className={`eyebrow ${s.eyebrow}`}>— admin · inquiries —</p>
          <h1 className="font-deco">conversations in progress.</h1>
        </div>
        <a href={exportHref} className="btn-gold">
          Export CSV
        </a>
      </header>

      <form
        className={s.toolbar}
        onSubmit={(e) => {
          e.preventDefault()
          const text = new FormData(e.currentTarget).get('q')
          void router.navigate({
            href: buildHref({ q: String(text).trim() || null }),
          })
        }}
      >
        <div className={s.chipRows}>
          <div className={s.chips}>
            {FILTERS.map((f) => (
              <A
                key={f.value}
                href={buildHref({
                  status: f.value === 'open' ? null : f.value,
                })}
                className={cx(s.chip, { [s.isActive]: status === f.value })}
              >
                {f.label} <span className={s.ct}>{f.count}</span>
              </A>
            ))}
          </div>
          <div className={s.chips}>
            {SOURCE_FILTERS.map((f) => (
              <A
                key={f.value}
                href={buildHref({ source: f.value === 'all' ? null : f.value })}
                className={cx(s.chip, s.chipSource, {
                  [s.isActive]: sourceParam === f.value,
                })}
              >
                {f.label} <span className={s.ct}>{f.count}</span>
              </A>
            ))}
          </div>
        </div>

        <div className={s.search}>
          <input
            type="search"
            name="q"
            placeholder="Search name, email, phone, venue, partner…"
            key={filter.q}
            defaultValue={filter.q}
            autoComplete="off"
          />
        </div>
      </form>

      {filtered.length === 0 ? (
        <div className={s.empty}>
          <p>
            No inquiries match.{' '}
            {q
              ? 'Clear the search?'
              : "Once outreach lands, they'll show up here."}
          </p>
        </div>
      ) : (
        <div className={s.tableWrap}>
          <table className={s.rows}>
            <thead>
              <tr>
                <th>Date</th>
                <th>Name</th>
                <th>Contact</th>
                <th>Event</th>
                <th>Source</th>
                <th>Status</th>
                <th aria-label="Open" />
              </tr>
            </thead>
            <tbody>
              {filtered.map((r) => (
                <tr key={r.id}>
                  <td className={s.dim}>{shortDate(r.created_at)}</td>
                  <td>
                    <A href={`/admin/inquiries/${r.id}`} className={s.name}>
                      {r.first_name} {r.last_name}
                    </A>
                  </td>
                  <td className={s.contact}>
                    <A href={`mailto:${r.email}`}>{r.email}</A>
                    <span className={s.dim}>{r.phone}</span>
                  </td>
                  <td className={s.event}>
                    {r.event_date && <span>{r.event_date}</span>}
                    {r.venue && <span className={s.dim}>{r.venue}</span>}
                  </td>
                  <td className={`${s.dim} ${s.source}`}>{r.source}</td>
                  <td>
                    <StatusSelect inquiry={r} />
                  </td>
                  <td>
                    <A
                      href={`/admin/inquiries/${r.id}`}
                      className={s.open}
                      aria-label="Open"
                    >
                      →
                    </A>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </>
  )
}

/** The status pill, which changes the inquiry as soon as it is changed. */
function StatusSelect({ inquiry }: { inquiry: Inquiry }) {
  const router = useRouter()
  const [saving, setSaving] = useState<string | null>(null)

  async function change(status: string) {
    setSaving(status)
    try {
      await api(`/inquiries/${inquiry.id}`, {
        method: 'PATCH',
        body: { status },
      })
      // The row leaves the list when it no longer fits the filter.
      await router.invalidate()
    } catch (err) {
      alert(
        `Could not update status: ${err instanceof Error ? err.message : err}`,
      )
    }
    setSaving(null)
  }

  return (
    <select
      className={cx(
        s.statusPill,
        s.statusPillSelect,
        s[`is-${inquiry.status}`],
        saving && s.isSaving,
      )}
      aria-label={`Status for ${inquiry.first_name} ${inquiry.last_name}`}
      value={saving ?? inquiry.status}
      disabled={saving !== null}
      onChange={(e) => change(e.target.value)}
    >
      <option value="new">new</option>
      <option value="contacted">in conversation</option>
      <option value="closed">closed</option>
    </select>
  )
}
