/** Calls the API from the admin pages, signed in by the session cookie. */
export async function api<T = unknown>(
  path: string,
  { method = 'GET', body }: { method?: string; body?: unknown } = {},
): Promise<T> {
  const form = body instanceof FormData
  const res = await fetch(`/api/v1${path}`, {
    method,
    headers:
      body === undefined || form ? {} : { 'Content-Type': 'application/json' },
    body: body === undefined ? undefined : form ? body : JSON.stringify(body),
  })
  if (res.status === 401 && path !== '/auth/login') {
    // Signed out elsewhere, or the session ran out.
    location.assign(loginPath(location.pathname + location.search))
  }
  if (!res.ok) {
    const answer = await res.json().catch(() => null)
    throw new ApiError(
      answer?.error?.message || `The server answered ${res.status}`,
      res.status,
    )
  }
  return res.status === 204 ? (undefined as T) : res.json()
}

export class ApiError extends Error {
  constructor(
    message: string,
    readonly status: number,
  ) {
    super(message)
  }
}

export const loginPath = (next: string) =>
  `/admin/login?next=${encodeURIComponent(next)}`
