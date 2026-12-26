import { expect, test } from 'vitest'
import { builderProjectName, inquiryProjectName } from './project-name'

const ann = {
  id: 12,
  first_name: 'Ann',
  last_name: 'Lee',
  event_date: '2026-11-07',
  event_type: 'wedding',
}

test('names an inquiry after the couple, or the contact without one', () => {
  expect(inquiryProjectName(ann)).toBe('Wedding · Ann Lee · 2026-11-07 #12')
  expect(
    inquiryProjectName({ ...ann, partner1_name: 'Kai', partner2_name: 'Sam' }),
  ).toBe('Wedding · Kai & Sam · 2026-11-07 #12')
  // The second partner alone does not count, as in the API's emails.
  expect(inquiryProjectName({ ...ann, partner2_name: 'Sam' })).toBe(
    'Wedding · Ann Lee · 2026-11-07 #12',
  )
})

test('falls back when details are missing', () => {
  const bare = {
    id: 1,
    first_name: '',
    last_name: '',
    event_date: null,
    event_type: null,
  }
  expect(inquiryProjectName(bare)).toBe('Event · (unknown) · TBD #1')
})

test('a submission takes its names from the linked inquiry', () => {
  const linked = { ...ann, id: 3, partner1_name: 'Kai', partner2_name: 'Sam' }
  expect(builderProjectName(ann, linked)).toBe(
    'Wedding Build · Kai & Sam · 2026-11-07 #12',
  )
  expect(builderProjectName(ann, null)).toBe(
    'Wedding Build · Ann Lee · 2026-11-07 #12',
  )
})
