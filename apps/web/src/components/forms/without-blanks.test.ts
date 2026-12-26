import { expect, test } from 'vitest'
import { withoutBlanks } from './without-blanks'

test('drops skipped questions at every level', () => {
  expect(
    withoutBlanks({
      first_name: 'Ann',
      preferred_contact: '',
      venue: '  ',
      collections_interested: ['aurora'],
      collection_fields: {
        aurora: { size: '12 ft', power: '' },
        smile: { a: '' },
      },
    }),
  ).toEqual({
    first_name: 'Ann',
    collections_interested: ['aurora'],
    collection_fields: { aurora: { size: '12 ft' } },
  })
})

test('keeps numbers, false and empty lists', () => {
  const answers = { guests: 0, enabled: false, collections_interested: [] }
  expect(withoutBlanks(answers)).toEqual(answers)
})
