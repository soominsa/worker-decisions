// D-068 (REQ-07-137): a 작업 중 row whose last activity is over 7 days old gets '멈춤 N일'; 7 days or less gets none.
import { describe, it, expect } from 'vitest';
import { stalledDays } from './workSessions';

const DAY = 24 * 60 * 60 * 1000;
const NOW = Date.parse('2026-12-15T12:00:00Z');
const row = (ago) => ({ last_activity_at: new Date(NOW - ago).toISOString() });

describe('D-068', () => {
  it('D-068 stall mark only past 7 days', () => {
    expect(stalledDays(row(7 * DAY), NOW)).toBeNull();
    expect(stalledDays(row(8 * DAY + 1000), NOW)).toBe(8);
  });
});
