import { expect, test } from 'vitest'
import { apiMessage } from './api-message'

const answer = (message: string) => ({
  error: { code: 'bad_request', message },
})

test('leaves out the field name', () => {
  expect(
    apiMessage(answer('client.firstName: Please share your first name')),
  ).toBe('Please share your first name')
  expect(apiMessage(answer('Too many tries. Wait a minute.'))).toBe(
    'Too many tries. Wait a minute.',
  )
})

test('copes with an answer that is not an API error', () => {
  expect(apiMessage(null)).toBeNull()
  expect(apiMessage({ statusCode: 502 })).toBeNull()
})
