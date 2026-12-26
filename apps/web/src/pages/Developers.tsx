import s from './Developers.module.css'
import type { Operation } from '@/lib/api-reference'
import { SiteHeader } from '@/components/layout/SiteHeader'
import { SiteFooter } from '@/components/layout/SiteFooter'
import { readReference } from '@/lib/api-reference'
import { A } from '@/components/A'

const ERRORS: Array<[status: number, code: string, meaning: string]> = [
  [
    400,
    'bad_request',
    'The request is malformed or fails validation; the message names the field.',
  ],
  [
    401,
    'unauthorized',
    'No valid credential: send Authorization: Bearer <token>, or sign in.',
  ],
  [401, 'token_expired', 'The token is past its expiry. Make a new one.'],
  [
    403,
    'insufficient_scope',
    'The token lacks the scope this operation needs; the message names it.',
  ],
  [
    403,
    'forbidden',
    'This is not allowed, or a signed-in request came from another site.',
  ],
  [404, 'not_found', 'No such endpoint, or no such object for this caller.'],
  [
    405,
    'method_not_allowed',
    'The path exists, but not for this method. See the Allow header.',
  ],
  [409, 'conflict', 'The object is not in a state that allows this.'],
  [
    415,
    'unsupported_media_type',
    'Request bodies must be JSON (Content-Type: application/json).',
  ],
  [429, 'rate_limited', 'Too many requests. Wait for Retry-After seconds.'],
  [
    500,
    'internal_error',
    'Something failed on our side. Quote the X-Request-Id when reporting it.',
  ],
  [
    503,
    'unavailable',
    'A service the site depends on could not answer. Try again shortly.',
  ],
]

const ERROR_EXAMPLE = `{
  "error": {
    "code": "insufficient_scope",
    "message": "This token lacks the write:inquiries scope."
  }
}`

const PAGE_EXAMPLE = `{
  "data": [
    "..."
  ],
  "nextCursor": "eyJ..."
}`

/** An example call. */
function curl(baseUrl: string, op: Operation): string {
  const lines = [
    `curl ${op.method === 'GET' ? '' : `-X ${op.method} `}${baseUrl}${op.path.replace(/\{\w+\}/g, '1')}`,
  ]
  if (!op.isPublic) lines.push('-H "Authorization: Bearer $SN_TOKEN"')
  if (['POST', 'PUT', 'PATCH'].includes(op.method))
    lines.push(`-H "Content-Type: application/json" -d '{...}'`)
  return lines.join(' \\\n  ')
}

/** /developers: the API reference, drawn from the document the API serves. */
export function Developers({ document }: { document: string }) {
  const { baseUrl, operations, scopes } = readReference(document)
  const mcpUrl = `${baseUrl}/mcp`
  const tags = [...new Set(operations.map((op) => op.tag))]

  return (
    <>
      <SiteHeader />
      <main id="main" className={s.dev}>
        <header className="intro">
          <p className={`eyebrow ${s.eyebrow}`}>— developers —</p>
          <h1 className="font-deco">The Smile NOLA API</h1>
          <p className={s.lede}>
            Everything the admin does goes through this API: {operations.length}{' '}
            operations. Scripts, other apps and AI clients use it with a token.
          </p>
          <ul className={s.facts}>
            <li>
              <strong>Base URL:</strong> <code>{baseUrl}</code>
            </li>
            <li>
              <strong>Spec:</strong>{' '}
              <A href="/api/v1/openapi.json">
                <code>GET /api/v1/openapi.json</code>
              </A>{' '}
              (OpenAPI 3.1, no token). This page and the spec are generated from
              the definitions the server runs, so neither can drift.
            </li>
            <li>
              Bodies are JSON (<code>Content-Type: application/json</code>);
              anything else is a 415.
            </li>
            <li>Times are ISO 8601 instants in UTC.</li>
            <li>
              Every answer has an <code>X-Request-Id</code>. Quote it when
              something looks wrong.
            </li>
            <li>
              No CORS. A token is a secret: call the API from your server, never
              from a browser.
            </li>
          </ul>
        </header>

        <section id="auth">
          <h2>Authentication</h2>
          <p>
            Send a token: <code>Authorization: Bearer &lt;token&gt;</code>.
          </p>
          <ul>
            <li>
              Make one at <A href="/admin/tokens">Admin › API tokens</A>: a
              label, the scopes and an optional expiry. The token starts with{' '}
              <code>sn_</code> and is shown once; the site keeps only its hash.
            </li>
            <li>
              A token acts with its scopes. <code>write:x</code> includes{' '}
              <code>read:x</code>.
            </li>
            <li>
              The admin pages call the API with their sign-in instead, which
              acts as every scope. A signed-in request that changes something
              must come from this site; a token is never affected by that rule.
            </li>
          </ul>
        </section>

        <section id="scopes">
          <h2>Scopes</h2>
          <dl className={s.table}>
            {scopes.map(({ name, description }) => (
              <div key={name} className={s.row}>
                <dt>
                  <code>{name}</code>
                </dt>
                <dd>{description}</dd>
              </div>
            ))}
          </dl>
        </section>

        <section id="errors">
          <h2>Errors</h2>
          <p>
            Always one shape. The message is written for a person and names the
            field when one is wrong.
          </p>
          <pre>
            <code>{ERROR_EXAMPLE}</code>
          </pre>
          <dl className={s.table}>
            {ERRORS.map(([status, code, description]) => (
              <div key={code} className={s.row}>
                <dt>
                  <span className={s.status}>{status}</span> <code>{code}</code>
                </dt>
                <dd>{description}</dd>
              </div>
            ))}
          </dl>
        </section>

        <section id="paging">
          <h2>Rate limits and paging</h2>
          <p>
            120 requests a minute per token, or per address without one. Every
            answer carries <code>RateLimit-Limit</code>,{' '}
            <code>RateLimit-Remaining</code> and <code>RateLimit-Reset</code>{' '}
            (seconds); a 429 also has <code>Retry-After</code>. Counters reset
            when the server restarts.
          </p>
          <p>
            Lists take <code>?limit=</code> (1 to 100, default 25) and{' '}
            <code>?cursor=</code>, and answer:
          </p>
          <pre>
            <code>{PAGE_EXAMPLE}</code>
          </pre>
          <p>
            Pass <code>nextCursor</code> back as <code>cursor</code> for the
            next page; it is <code>null</code> on the last. Cursors are opaque.
          </p>
        </section>

        <section id="claude">
          <h2>Add to Claude</h2>
          <p>
            The operations marked as agent tools are also an MCP server, so
            Claude can look at the studio's data directly. It speaks Model
            Context Protocol over Streamable HTTP: <code>POST</code> only, each
            message answered as JSON at once, no sessions.
          </p>
          <ul>
            <li>
              <strong>Connector URL:</strong> <code>{mcpUrl}</code>
            </li>
            <li>
              <strong>Header:</strong>{' '}
              <code>Authorization: Bearer &lt;token&gt;</code>, a token from{' '}
              <A href="/admin/tokens">Admin › API tokens</A>.
            </li>
          </ul>
          <p>In Claude Code:</p>
          <pre>
            <code>{`claude mcp add --transport http smilenola ${mcpUrl} --header "Authorization: Bearer <token>"`}</code>
          </pre>
          <p>
            A tool shows up only if the token's scopes let it run. A read-only
            token can look but not change anything; give a token{' '}
            <code>write:inquiries</code> if you want Claude to update an
            inquiry. Nothing that sends email, pushes to VSCO, makes or revokes
            tokens, uploads or deletes is offered.
          </p>
          <dl className={s.table}>
            {operations
              .filter((op) => op.agent)
              .map((op) => (
                <div key={op.id} className={s.row}>
                  <dt>
                    <code>{op.id}</code>
                  </dt>
                  <dd>
                    {op.summary} ({op.scope})
                  </dd>
                </div>
              ))}
          </dl>
        </section>

        <section id="endpoints">
          <h2>Endpoints</h2>
          {tags.map((tag) => (
            <div key={tag}>
              <h3>{tag}</h3>
              {operations
                .filter((op) => op.tag === tag)
                .map((op) => (
                  <details key={op.id} className={s.op} id={op.id}>
                    <summary>
                      <span
                        className={`${s.method} ${s[`m-${op.method.toLowerCase()}`]}`}
                      >
                        {op.method}
                      </span>
                      <code className="path">{op.path}</code>
                      <span className={s.sum}>{op.summary}</span>
                      <span className={s.scope}>{op.scope}</span>
                    </summary>
                    <div className={s.opBody}>
                      {op.description && <p>{op.description}</p>}
                      <p className={s.meta}>
                        <code>{op.id}</code> · scope <code>{op.scope}</code>
                        {op.agent && <span> · available to AI agents</span>}
                      </p>
                      {op.fields.length > 0 && (
                        <ul className={s.fields}>
                          {op.fields.map((f) => (
                            <li key={f.where + f.name}>
                              <code>{f.name}</code>{' '}
                              <span className={s.where}>
                                {f.where}
                                {f.optional ? ', optional' : ''}
                              </span>
                            </li>
                          ))}
                        </ul>
                      )}
                      <pre>
                        <code>{curl(baseUrl, op)}</code>
                      </pre>
                    </div>
                  </details>
                ))}
            </div>
          ))}
        </section>
      </main>
      <SiteFooter />
    </>
  )
}
