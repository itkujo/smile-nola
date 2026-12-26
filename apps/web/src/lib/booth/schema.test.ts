import { expect, test } from 'vitest'
import { checkField } from './schema'

test('asks for what the team needs to follow up', () => {
  expect(checkField('pocName', { pocName: '  ' })).toBe(
    'Please share your name',
  )
  expect(checkField('eventDate', {})).toBe('Pick a date')
  expect(
    checkField('collectionsInterested', { collectionsInterested: [] }),
  ).toBe('Pick at least one experience')
  expect(checkField('partner2Name', {})).toBeUndefined()
})

test.each([
  ['ann@example.com', undefined],
  ['ann.b+expo@mail.example.co', undefined],
  ['', 'Please share an email'],
  ['ann@example', 'That email looks off'],
  ['ann..b@example.com', 'That email looks off'],
])('email %s', (pocEmail, problem) => {
  expect(checkField('pocEmail', { pocEmail })).toBe(problem)
})
