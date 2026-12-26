/** Where the Go API is. Read when the server runs, so one image fits everywhere. */
export const API_URL = (process.env.API_URL ?? 'http://127.0.0.1:8080').replace(
  /\/$/,
  '',
)

/**
 * Headers for a request to the API on a visitor's behalf. The API rate-limits
 * by address and checks the site's own address, so it must be told both; the
 * reverse proxy's values win when it sent them.
 */
export function forwardedHeaders(request: Request): Headers {
  const headers = new Headers(request.headers)
  const url = new URL(request.url)
  // Set again by fetch, or belong to this connection only.
  for (const h of [
    'host',
    'content-length',
    'connection',
    'keep-alive',
    'transfer-encoding',
    'upgrade',
    'expect',
  ])
    headers.delete(h)
  // fetch would unpack the answer but keep its content-encoding header.
  headers.set('accept-encoding', 'identity')
  const fallback: Record<string, string> = {
    'x-forwarded-for': (request as Request & { ip?: string }).ip ?? 'unknown',
    'x-forwarded-host': request.headers.get('host') ?? url.host,
    'x-forwarded-proto': url.protocol.replace(':', ''),
  }
  for (const [name, value] of Object.entries(fallback))
    if (!headers.get(name)) headers.set(name, value)
  return headers
}

/** Pass a request through to the API and its answer straight back. */
export async function proxy({
  request,
}: {
  request: Request
}): Promise<Response> {
  const url = new URL(request.url)
  const hasBody = request.method !== 'GET' && request.method !== 'HEAD'
  try {
    return await fetch(`${API_URL}${url.pathname}${url.search}`, {
      method: request.method,
      headers: forwardedHeaders(request),
      body: hasBody ? request.body : undefined,
      redirect: 'manual',
      duplex: 'half',
    } as RequestInit)
  } catch (err) {
    console.error('the API is not answering:', err)
    return Response.json(
      {
        error: {
          code: 'unavailable',
          message: 'The site is having trouble. Please try again in a moment.',
        },
      },
      { status: 503 },
    )
  }
}
