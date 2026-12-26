import { useRouter } from '@tanstack/react-router'
import { parseJson } from './format'
import { inquiryProjectName } from './project-name'
import { CopyInvite, ProjectName, VscoHistory } from './shared'
import { useAction, wait } from './use-action'
import s from './Inquiry.module.css'
import type { Inquiry, VscoEntity, VscoPush } from './types'
import type { FormEvent } from 'react'
import { A } from '@/components/A'
import { api } from '@/lib/api'

interface Props {
  inquiry: Inquiry
  entities: Array<VscoEntity>
  pushes: Array<VscoPush>
}

/** /admin/inquiries/<id>: one inquiry. Only its status and notes can be edited. */
export function InquiryDetail({ inquiry, entities, pushes }: Props) {
  const router = useRouter()
  const save = useAction()
  const push = useAction()
  const collections = parseJson<Array<string>>(
    inquiry.collections_interested,
    [],
  )
  const collectionFields = parseJson<Record<string, Record<string, unknown>>>(
    inquiry.collection_fields_json,
    {},
  )
  const isQualified = Boolean(inquiry.qualified_at)
  const jobEntity = isQualified
    ? entities.find((e) => e.kind === 'job')
    : undefined
  const pushLabel = !isQualified
    ? 'Mark Qualified'
    : jobEntity
      ? 'Re-sync to VSCO'
      : 'Push to VSCO'

  function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    const data = new FormData(e.currentTarget)
    void save.run(async () => {
      await api(`/inquiries/${inquiry.id}`, {
        method: 'PATCH',
        body: { status: data.get('status'), notes: data.get('notes') },
      })
      await router.invalidate()
      return '✓ Saved'
    })
  }

  return (
    <div className={s.page}>
      <p className={s.backLink}>
        <A href="/admin/inquiries">← Back to inquiries</A>
      </p>

      <header className={s.head}>
        <div>
          <p className={`eyebrow ${s.eyebrow}`}>— inquiry #{inquiry.id} —</p>
          <h1 className="font-deco">
            {inquiry.first_name} {inquiry.last_name}
          </h1>
          <p className={s.headMeta}>
            <A href={`mailto:${inquiry.email}`}>{inquiry.email}</A> ·{' '}
            <A href={`tel:${inquiry.phone.replace(/[^0-9+]/g, '')}`}>
              {inquiry.phone}
            </A>{' '}
            · <span className={s.muted}>received {inquiry.created_at}</span>
          </p>
        </div>
        <span className={`${s.statusPill} ${s[`is-${inquiry.status}`]}`}>
          {inquiry.status}
        </span>
      </header>

      <ProjectName name={inquiryProjectName(inquiry)} s={s} />

      <section className={s.statusBlock}>
        <h2>Update</h2>
        <form noValidate onSubmit={submit}>
          <div className={s.radioGroup}>
            {(['new', 'contacted', 'closed'] as const).map((status) => (
              <label
                key={status}
                className={`${s.statusRadio} ${s[`is-${status}`]}`}
              >
                <input
                  type="radio"
                  name="status"
                  value={status}
                  defaultChecked={inquiry.status === status}
                />
                <span>{status}</span>
              </label>
            ))}
          </div>

          <CopyInvite
            inquiryId={inquiry.id}
            label="Copy package builder link"
            className="btn-ghost"
            toastClass={s.inviteToast}
            s={s}
          />

          <label className={`${s.notesWrap} sn-field-wrap`}>
            <span className="sn-field-label">
              Admin notes (internal, not shown to client)
            </span>
            <textarea
              name="notes"
              rows={4}
              placeholder="Conversation notes, follow-up dates, vendor connections…"
              defaultValue={inquiry.notes ?? ''}
            />
            <span className="sn-underline" />
            <span className="sn-underline-glow" />
          </label>

          <div className={s.formActions}>
            <button type="submit" className="btn-gold" disabled={save.busy}>
              {save.busy ? 'Saving…' : 'Save'}
            </button>
            <span className={s.saveStatus} aria-live="polite">
              {save.note}
            </span>
          </div>
        </form>
      </section>

      <section className={`${s.statusBlock} ${s.vscoBlock}`}>
        <h2>VSCO Workspace</h2>

        <div className={s.vscoRow}>
          <dl className={s.kv}>
            <div>
              <dt>Qualified at</dt>
              <dd>
                {inquiry.qualified_at ?? (
                  <span className={s.muted}>— not yet —</span>
                )}
              </dd>
            </div>
            {jobEntity && (
              <div>
                <dt>VSCO Job ID</dt>
                <dd className={`${s.muted} ${s.mono}`}>{jobEntity.vsco_id}</dd>
              </div>
            )}
            {isQualified && !jobEntity && (
              <div>
                <dt>VSCO status</dt>
                <dd className={s.muted}>
                  No Job in VSCO yet — push pending or previously failed.
                </dd>
              </div>
            )}
          </dl>
        </div>

        {/* One endpoint does all three; the API works out which is meant. */}
        <div className={s.vscoRow}>
          <div className={s.formActions}>
            <button
              type="button"
              className="btn-gold"
              disabled={push.busy}
              onClick={() =>
                push.run(async () => {
                  await api(`/inquiries/${inquiry.id}/qualify`, {
                    method: 'POST',
                  })
                  // The push to VSCO goes on after the answer; give it time to land.
                  await wait(2500)
                  await router.invalidate()
                })
              }
            >
              {push.busy ? 'Working…' : pushLabel}
            </button>
            <span className={s.qualifyStatus} aria-live="polite">
              {push.note}
            </span>
          </div>
          {isQualified && (
            <p className={`${s.muted} ${s.vscoHint}`}>
              {!jobEntity
                ? 'Retrying the push. Audit history below will record the outcome.'
                : 'Pushes the current inquiry data to the existing VSCO Job (read-modify-write).'}
            </p>
          )}
        </div>
        <VscoHistory pushes={pushes} s={s} />
      </section>

      <section className={s.block}>
        <h2>Contact</h2>
        <dl className={s.kv}>
          <div>
            <dt>Name</dt>
            <dd>
              {inquiry.first_name} {inquiry.last_name}
            </dd>
          </div>
          <div>
            <dt>Email</dt>
            <dd>
              <A href={`mailto:${inquiry.email}`}>{inquiry.email}</A>
            </dd>
          </div>
          <div>
            <dt>Phone</dt>
            <dd>
              <A href={`tel:${inquiry.phone.replace(/[^0-9+]/g, '')}`}>
                {inquiry.phone}
              </A>
            </dd>
          </div>
          <div>
            <dt>Preferred contact</dt>
            <dd>{inquiry.preferred_contact || '—'}</dd>
          </div>
          <div>
            <dt>Source</dt>
            <dd>{inquiry.source}</dd>
          </div>
          <div>
            <dt>Received</dt>
            <dd>{inquiry.created_at}</dd>
          </div>
        </dl>
      </section>

      <section className={s.block}>
        <h2>Event</h2>
        <dl className={s.kv}>
          <div>
            <dt>Date</dt>
            <dd>{inquiry.event_date || '—'}</dd>
          </div>
          <div>
            <dt>Type</dt>
            <dd>{inquiry.event_type || '—'}</dd>
          </div>
          <div>
            <dt>Venue</dt>
            <dd>
              {inquiry.venue || '—'}
              {(inquiry.venue_street_address || inquiry.venue_city) && (
                <div className={s.venueDetail}>
                  {[
                    inquiry.venue_street_address,
                    inquiry.venue_city,
                    inquiry.venue_state,
                    inquiry.venue_postal_code,
                  ]
                    .filter(Boolean)
                    .join(', ')}
                </div>
              )}
              {inquiry.venue_latitude != null &&
                inquiry.venue_longitude != null && (
                  <A
                    className={s.venueMapLink}
                    href={`https://www.google.com/maps?q=${inquiry.venue_latitude},${inquiry.venue_longitude}`}
                    target="_blank"
                    rel="noopener noreferrer"
                  >
                    View on map ↗
                  </A>
                )}
            </dd>
          </div>
          <div>
            <dt>Guest count</dt>
            <dd>{inquiry.guest_count ?? '—'}</dd>
          </div>
          <div>
            <dt>Start</dt>
            <dd>{inquiry.event_start || '—'}</dd>
          </div>
          <div>
            <dt>End</dt>
            <dd>{inquiry.event_end || '—'}</dd>
          </div>
          <div>
            <dt>Planner</dt>
            <dd>{inquiry.planner || '—'}</dd>
          </div>
          <div>
            <dt>Budget range</dt>
            <dd>{inquiry.budget_range || '—'}</dd>
          </div>
          <div>
            <dt>How they heard</dt>
            <dd>{inquiry.referral || '—'}</dd>
          </div>
        </dl>
      </section>

      {inquiry.source === 'booth-expo' && (
        <section className={`${s.block} ${s.boothBlock}`}>
          <h2>Captured at the booth</h2>
          <dl className={s.kv}>
            <div>
              <dt>POC relationship</dt>
              <dd>{inquiry.poc_relationship || '—'}</dd>
            </div>
            <div>
              <dt>Partner 1</dt>
              <dd>{inquiry.partner1_name || '—'}</dd>
            </div>
            <div>
              <dt>Partner 2</dt>
              <dd>{inquiry.partner2_name || '—'}</dd>
            </div>
            <div>
              <dt>Setting</dt>
              <dd>{inquiry.event_setting || '—'}</dd>
            </div>
            {inquiry.source_legacy_id !== null && (
              <div>
                <dt>Legacy booth id</dt>
                <dd className={s.muted}>
                  leads.id #{inquiry.source_legacy_id}
                </dd>
              </div>
            )}
            {inquiry.external_uuid && (
              <div>
                <dt>Sync UUID</dt>
                <dd className={`${s.muted} ${s.mono}`}>
                  {inquiry.external_uuid}
                </dd>
              </div>
            )}
            <div>
              <dt>Sync status</dt>
              <dd>
                {inquiry.synced_at ? (
                  <span className={s.muted}>synced {inquiry.synced_at}</span>
                ) : (
                  <span className={s.muted}>pending push to prod</span>
                )}
              </dd>
            </div>
          </dl>
        </section>
      )}

      {collections.length > 0 && (
        <section className={s.block}>
          <h2>Collections of interest</h2>
          <ul className={s.tags}>
            {collections.map((slug) => (
              <li key={slug}>{slug}</li>
            ))}
          </ul>

          {Object.keys(collectionFields).length > 0 && (
            <div className={s.cfGroups}>
              {Object.entries(collectionFields).map(([slug, fields]) => (
                <div key={slug} className={s.cfGroup}>
                  <h3>{slug}</h3>
                  <dl className={s.kv}>
                    {Object.entries(fields)
                      .filter(([, v]) => v)
                      .map(([k, v]) => (
                        <div key={k}>
                          <dt>{k.replace(/_/g, ' ')}</dt>
                          <dd>{String(v)}</dd>
                        </div>
                      ))}
                  </dl>
                </div>
              ))}
            </div>
          )}
        </section>
      )}

      {inquiry.message && (
        <section className={s.block}>
          <h2>What they shared</h2>
          <div className={s.message}>{inquiry.message}</div>
        </section>
      )}
    </div>
  )
}
