/** The parts of the API's OpenAPI document that the developers page shows. */

interface RawOperation {
  operationId: string
  summary: string
  description?: string
  tags: Array<string>
  'x-scope': string | null
  'x-agent'?: boolean
  parameters?: Array<{ name: string; in: string; required?: boolean }>
  requestBody?: {
    content: Partial<
      Record<
        string,
        {
          schema: {
            properties?: Record<string, unknown>
            required?: Array<string>
          }
        }
      >
    >
  }
}

export interface Operation {
  id: string
  method: string
  path: string
  tag: string
  summary: string
  description?: string
  /** "No token", "Any token" or the scope's name. */
  scope: string
  isPublic: boolean
  agent: boolean
  fields: Array<{ name: string; where: string; optional: boolean }>
}

function scopeLabel(scope: string | null | undefined): string {
  if (!scope) return 'No token'
  return scope === 'any' ? 'Any token' : scope
}

export function readReference(json: string) {
  const doc = JSON.parse(json)
  const baseUrl: string = doc.servers[0].url
  const operations: Array<Operation> = []

  for (const [path, methods] of Object.entries<Record<string, RawOperation>>(
    doc.paths,
  )) {
    for (const [method, op] of Object.entries(methods)) {
      const body = Object.values(op.requestBody?.content ?? {})[0]?.schema
      operations.push({
        id: op.operationId,
        method: method.toUpperCase(),
        path,
        tag: op.tags[0],
        summary: op.summary,
        description: op.description,
        scope: scopeLabel(op['x-scope']),
        isPublic: !op['x-scope'],
        agent: Boolean(op['x-agent']),
        fields: [
          ...(op.parameters ?? []).map((p) => ({
            name: p.name,
            where: p.in,
            optional: !p.required,
          })),
          ...Object.keys(body?.properties ?? {}).map((name) => ({
            name,
            where: 'body',
            optional: !body?.required?.includes(name),
          })),
        ],
      })
    }
  }
  operations.sort(
    (a, b) =>
      a.tag.localeCompare(b.tag) ||
      a.path.localeCompare(b.path) ||
      a.method.localeCompare(b.method),
  )

  // The document lists the scopes as lines of "- `name`: what it allows".
  const auth: string = doc.components.securitySchemes.bearerAuth.description
  const scopes = [...auth.matchAll(/^- `([^`]+)`: (.+)$/gm)].map(
    ([, name, description]) => ({ name, description }),
  )

  return { baseUrl, operations, scopes }
}
