import { useRouter } from '@tanstack/react-router'
import { dollars, parseJson, relativeTime } from './format'
import { builderProjectName } from './project-name'
import { CopyInvite, ProjectName, VscoHistory } from './shared'
import { useAction, wait } from './use-action'
import s from './Submission.module.css'
import type { Inquiry, Submission, VscoPush } from './types'
import type {
  BuilderSelections,
  BuilderWarning,
  CustomQuotedItem,
} from '@/lib/builder/compute'
import { A } from '@/components/A'
import { api } from '@/lib/api'
import { getAddon, getCollection, getPackage } from '@/lib/builder/catalog'

interface Line {
  label: string
  price: string
}

/** What was picked from one collection, with prices as the client saw them. */
function linesFor(
  collectionId: string,
  picked: BuilderSelections,
): Array<Line> {
  const lines: Array<Line> = []
  for (const p of picked.packages) {
    const pkg =
      p.collectionId === collectionId && getPackage(collectionId, p.packageId)
    if (pkg) lines.push({ label: pkg.name, price: dollars(pkg.priceCents) })
  }
  for (const { collectionId: from, addonId, qty } of picked.addons) {
    const addon = from === collectionId && getAddon(collectionId, addonId)
    if (!addon) continue
    const cents = addon.priceCents
    let price = 'custom quoted'
    if (cents !== null && addon.priceType === 'starting')
      price = `starts at ${dollars(cents)}`
    else if (cents !== null && addon.priceType === 'fixed')
      price =
        qty > 1
          ? `${dollars(cents)} × ${qty} = ${dollars(cents * qty)}`
          : dollars(cents)
    lines.push({ label: addon.name, price })
  }
  return lines
}

export interface SubmissionDetailProps {
  submission: Submission
  linkedInquiry: Inquiry | null
  vscoPushes: Array<VscoPush>
  linkedJobId: string | null
  linkedOrderId: string | null
}

/** /admin/package-builder/<id>: one submission, its status and its VSCO push. */
export function SubmissionDetail({
  submission,
  linkedInquiry,
  vscoPushes,
  linkedJobId,
  linkedOrderId,
}: SubmissionDetailProps) {
  const router = useRouter()
  const flip = useAction()
  const push = useAction()

  // Whether a push to VSCO would do anything now, and if not, why.
  const readiness = linkedOrderId
    ? 'order-exists'
    : !linkedInquiry
      ? 'no-inquiry'
      : !linkedInquiry.qualified_at
        ? 'not-qualified'
        : !linkedJobId
          ? 'no-job'
          : 'ready'

  const setStatus = (status: Submission['status']) =>
    flip.run(async () => {
      await api(`/builder/submissions/${submission.id}`, {
        method: 'PATCH',
        body: { status },
      })
      await router.invalidate()
    })

  const pushButton = (label: string, className: string) => (
    <form
      className={s.actionForm}
      onSubmit={(e) => {
        e.preventDefault()
        void push.run(async () => {
          await api(`/builder/submissions/${submission.id}/push-vsco`, {
            method: 'POST',
          })
          // The push goes on after the answer; give it time to land.
          await wait(1500)
          await router.invalidate()
          return 'Sent.'
        })
      }}
    >
      <button type="submit" className={className} disabled={push.busy}>
        {push.busy ? 'Pushing…' : label}
      </button>
      <span className={s.vscoPushStatus} aria-live="polite">
        {push.note}
      </span>
    </form>
  )

  const selections = parseJson<BuilderSelections>(submission.selections_json, {
    collections: [],
    packages: [],
    addons: [],
  })
  const customQuoted = parseJson<Array<CustomQuotedItem>>(
    submission.custom_quoted_json,
    [],
  )
  const warnings = parseJson<Array<BuilderWarning>>(
    submission.warnings_json,
    [],
  )

  const groups = selections.collections.map((id) => ({
    id,
    name: getCollection(id)?.displayName ?? id,
    lines: linesFor(id, selections),
  }))

  return (
    <div className={s.page}>
      <p className={s.backLink}>
        <A href="/admin/package-builder">← All submissions</A>
      </p>

      <header className={s.head}>
        <div>
          <p className={`eyebrow ${s.eyebrow}`}>
            — submission #{submission.id} —
          </p>
          <h1 className="font-deco">
            {submission.first_name} {submission.last_name}
          </h1>
          <p className={s.headMeta}>
            <A href={`mailto:${submission.email}`}>{submission.email}</A> ·{' '}
            <A href={`tel:${submission.phone.replace(/[^0-9+]/g, '')}`}>
              {submission.phone}
            </A>{' '}
            · <span className={s.muted}>received {submission.created_at}</span>
          </p>
        </div>
        <span className={`${s.statusPill} ${s[`is-${submission.status}`]}`}>
          {submission.status === 'invoice_sent' ? 'invoice sent' : 'new'}
        </span>
      </header>

      <ProjectName name={builderProjectName(submission, linkedInquiry)} s={s} />

      <div className={s.layout}>
        <div>
          <section className={s.block}>
            <h2>Contact</h2>
            <dl className={s.kv}>
              <div>
                <dt>Name</dt>
                <dd>
                  {submission.first_name} {submission.last_name}
                </dd>
              </div>
              <div>
                <dt>Email</dt>
                <dd>
                  <A href={`mailto:${submission.email}`}>{submission.email}</A>
                </dd>
              </div>
              <div>
                <dt>Phone</dt>
                <dd>
                  <A href={`tel:${submission.phone.replace(/[^0-9+]/g, '')}`}>
                    {submission.phone}
                  </A>
                </dd>
              </div>
              {submission.inquiry_id !== null && (
                <div>
                  <dt>Linked inquiry</dt>
                  <dd>
                    <A
                      href={`/admin/inquiries/${submission.inquiry_id}`}
                      className={s.linkBadge}
                    >
                      linked to inquiry #{submission.inquiry_id}
                    </A>
                  </dd>
                </div>
              )}
            </dl>
          </section>

          <section className={s.block}>
            <h2>Event</h2>
            <dl className={s.kv}>
              <div>
                <dt>Date</dt>
                <dd>{submission.event_date || '—'}</dd>
              </div>
              <div>
                <dt>Type</dt>
                <dd>{submission.event_type || '—'}</dd>
              </div>
              <div>
                <dt>Venue</dt>
                <dd>{submission.venue || '—'}</dd>
              </div>
              <div>
                <dt>Guest count</dt>
                <dd>{submission.guest_count ?? '—'}</dd>
              </div>
            </dl>
          </section>

          <section className={s.block}>
            <h2>Consultation preference</h2>
            <p className={s.pref}>
              {submission.consultation_pref === 'video' &&
                'Quick video call — Google Meet'}
              {submission.consultation_pref === 'in_person' &&
                'In-person walkthrough'}
              {submission.consultation_pref === 'none' && 'No call needed'}
              {!submission.consultation_pref && '—'}
            </p>
          </section>

          <section className={s.block}>
            <h2>Selections</h2>
            {groups.length === 0 ? (
              <p className={s.muted}>No selections recorded.</p>
            ) : (
              <div className={s.groups}>
                {groups.map((g) => (
                  <div key={g.id} className={s.group}>
                    <h3>{g.name}</h3>
                    {g.lines.length === 0 ? (
                      <p className={s.muted}>
                        No items selected from this collection.
                      </p>
                    ) : (
                      <ul className={s.lineList}>
                        {g.lines.map((line) => (
                          <li key={line.label}>
                            <span className={s.lineLabel}>{line.label}</span>
                            <span className={s.linePrice}>{line.price}</span>
                          </li>
                        ))}
                      </ul>
                    )}
                  </div>
                ))}
              </div>
            )}

            <p className={s.subtotalLine}>
              <span className={s.subtotalLabel}>Starting subtotal</span>
              <span className={s.subtotalAmount}>
                {dollars(submission.fixed_subtotal_cents)}
              </span>
            </p>
          </section>

          {customQuoted.length > 0 && (
            <section className={s.block}>
              <h2>Custom quoted items</h2>
              <ul className={s.lineList}>
                {customQuoted.map((q) => (
                  <li key={q.label}>
                    <span className={s.lineLabel}>{q.label}</span>
                    <span className={s.linePrice}>
                      {q.startingPriceCents !== null
                        ? `starts at ${dollars(q.startingPriceCents)}`
                        : 'custom quoted'}
                    </span>
                  </li>
                ))}
              </ul>
            </section>
          )}

          {warnings.length > 0 && (
            <section className={`${s.block} ${s.warnings}`}>
              <h2>Warnings shown to client</h2>
              <ul className={s.warningList}>
                {warnings.map((w) => (
                  <li key={w.code}>{w.message}</li>
                ))}
              </ul>
            </section>
          )}

          {submission.client_note && (
            <section className={s.block}>
              <h2>Client note</h2>
              <div className={s.message}>{submission.client_note}</div>
            </section>
          )}

          <section className={s.block}>
            <h2>Admin notes</h2>
            <p className={s.muted}>
              Note editing lives on the inquiries detail page when this
              submission is linked to one. For unlinked submissions, capture
              notes in HoneyBook.
            </p>
          </section>
        </div>

        <aside>
          <section className={s.sideBlock}>
            <h2>Status</h2>
            <p className={`${s.statusPill} ${s[`is-${submission.status}`]}`}>
              {submission.status === 'invoice_sent' ? 'invoice sent' : 'new'}
            </p>

            {submission.status === 'new' ? (
              <div className={s.actionForm}>
                <button
                  type="button"
                  className={`btn-gold ${s.btnGold} ${s.full}`}
                  disabled={flip.busy}
                  onClick={() => setStatus('invoice_sent')}
                >
                  Mark Invoice Sent
                </button>
              </div>
            ) : (
              <div className={s.invoiceSentRow}>
                <p className={s.invoiceSentMeta}>
                  Invoice sent {relativeTime(submission.invoice_sent_at)}
                </p>
                <button
                  type="button"
                  className={`btn-ghost ${s.btnGhost} ${s.small}`}
                  disabled={flip.busy}
                  onClick={() => setStatus('new')}
                >
                  undo
                </button>
              </div>
            )}

            {flip.note}
            {submission.inquiry_id !== null && (
              <CopyInvite
                inquiryId={submission.inquiry_id}
                label="Copy invite link"
                className={`btn-ghost ${s.btnGhost} ${s.full}`}
                toastClass={s.copyToast}
                s={s}
              />
            )}
          </section>

          <section className={s.sideBlock}>
            <h2>VSCO sync</h2>

            {readiness === 'ready' && (
              <>
                <p className={`${s.muted} ${s.vscoHint}`}>
                  Ready to push. Creates an Order on the linked Job in VSCO.
                </p>
                {pushButton('Push to VSCO', `btn-gold ${s.btnGold} ${s.full}`)}
              </>
            )}

            {readiness === 'order-exists' && (
              <>
                <p className={`${s.muted} ${s.vscoHint}`}>
                  An Order already exists on VSCO for this submission.
                  Re-pushing is a no-op (idempotent skip), but useful to confirm
                  the link if something looks off.
                </p>
                <p className={s.vscoExistingOrder}>
                  Order id <code>{linkedOrderId}</code>
                </p>
                {pushButton(
                  'Re-check sync state',
                  `btn-ghost ${s.btnGhost} ${s.full}`,
                )}
              </>
            )}

            {readiness === 'no-inquiry' && (
              <p className={`${s.muted} ${s.vscoHint}`}>
                This submission isn't linked to an inquiry, so the VSCO push
                can't fire. Cold-flow submissions don't have a Job to attach an
                Order to.
              </p>
            )}

            {readiness === 'not-qualified' &&
              submission.inquiry_id !== null && (
                <p className={`${s.muted} ${s.vscoHint}`}>
                  The linked inquiry isn't qualified yet.{' '}
                  <A href={`/admin/inquiries/${submission.inquiry_id}`}>
                    Open the inquiry to mark it qualified
                  </A>{' '}
                  and trigger the Job push first.
                </p>
              )}

            {readiness === 'no-job' && submission.inquiry_id !== null && (
              <p className={`${s.muted} ${s.vscoHint}`}>
                The linked inquiry is qualified but no Job exists in VSCO yet
                (the qualify push may have failed).{' '}
                <A href={`/admin/inquiries/${submission.inquiry_id}`}>
                  Open the inquiry to retry that push
                </A>{' '}
                first, then come back here.
              </p>
            )}

            <VscoHistory pushes={vscoPushes} s={s} />
          </section>

          <section className={s.sideBlock}>
            <h2>Metadata</h2>
            <dl className={`${s.kv} ${s.sideKv}`}>
              <div>
                <dt>ID</dt>
                <dd>#{submission.id}</dd>
              </div>
              <div>
                <dt>Source</dt>
                <dd>
                  {submission.source === 'invited-builder' ? 'invited' : 'cold'}
                </dd>
              </div>
              <div>
                <dt>Created</dt>
                <dd>{submission.created_at}</dd>
              </div>
              {submission.invite_token && (
                <div>
                  <dt>Invite token</dt>
                  <dd className={s.token}>{submission.invite_token}</dd>
                </div>
              )}
            </dl>
          </section>
        </aside>
      </div>
    </div>
  )
}
