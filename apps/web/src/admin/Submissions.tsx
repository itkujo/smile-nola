import { dollars, shortDate } from './format'
import s from './Submissions.module.css'
import type { Submission } from './types'
import { A } from '@/components/A'
import { cx } from '@/lib/cx'

/** /admin/package-builder: every package builder submission, newest first. */
export function Submissions({
  rows: allRows,
  status,
}: {
  rows: Array<Submission>
  status: string
}) {
  const filtered = allRows.filter((r) =>
    status === 'all' ? true : r.status === status,
  )

  const FILTERS = [
    { value: 'all', label: 'All', count: allRows.length },
    {
      value: 'new',
      label: 'New',
      count: allRows.filter((r) => r.status === 'new').length,
    },
    {
      value: 'invoice_sent',
      label: 'Invoice Sent',
      count: allRows.filter((r) => r.status === 'invoice_sent').length,
    },
  ] as const

  return (
    <>
      <header className={s.head}>
        <div>
          <p className={`eyebrow ${s.eyebrow}`}>— admin · package builder —</p>
          <h1 className="font-deco">submissions in flight.</h1>
        </div>
      </header>

      <div className={s.toolbar}>
        <div className={s.chips}>
          {FILTERS.map((f) => (
            <A
              key={f.value}
              href={
                f.value === 'all'
                  ? '/admin/package-builder'
                  : `/admin/package-builder?status=${f.value}`
              }
              className={cx(s.chip, { [s.isActive]: status === f.value })}
            >
              {f.label} <span className={s.ct}>{f.count}</span>
            </A>
          ))}
        </div>
      </div>

      {filtered.length === 0 ? (
        <div className={s.empty}>
          <p>
            No package builder submissions yet. Send an invite link from an
            inquiry to get started.
          </p>
        </div>
      ) : (
        <div className={s.tableWrap}>
          <table className={s.rows}>
            <thead>
              <tr>
                <th>Status</th>
                <th>Submitted</th>
                <th>Name</th>
                <th>Email</th>
                <th>Event date</th>
                <th>Subtotal</th>
                <th>Source</th>
                <th aria-label="Open" />
              </tr>
            </thead>
            <tbody>
              {filtered.map((r) => (
                <tr key={r.id}>
                  <td>
                    <span className={`${s.statusPill} ${s[`is-${r.status}`]}`}>
                      {r.status === 'invoice_sent' ? 'invoice sent' : 'new'}
                    </span>
                  </td>
                  <td className={s.dim}>{shortDate(r.created_at)}</td>
                  <td>
                    <A
                      href={`/admin/package-builder/${r.id}`}
                      className={s.name}
                    >
                      {r.first_name} {r.last_name}
                    </A>
                  </td>
                  <td className={s.contact}>
                    <A href={`mailto:${r.email}`}>{r.email}</A>
                  </td>
                  <td className={s.dim}>{r.event_date || '—'}</td>
                  <td className={s.subtotal}>
                    {dollars(r.fixed_subtotal_cents)}
                  </td>
                  <td className={`${s.dim} ${s.source}`}>
                    {r.source === 'invited-builder' ? 'invited' : 'cold'}
                  </td>
                  <td>
                    <A
                      href={`/admin/package-builder/${r.id}`}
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
