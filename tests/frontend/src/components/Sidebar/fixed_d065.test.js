// D-065 (REQ-07-014): the badge blinks (stale) once a counted item has been open over 5 minutes; exactly 5 is not.
import { describe, it, expect } from 'vitest';
import { myTurnBadge } from './myTurn';

const NOW = Date.parse('2026-12-15T12:00:00Z');
const STALE = 5 * 60 * 1000;
const at = (ago) => [{ id: 1, state: 'open', project: 'ws/p', priority: 'normal', source_kind: 'epic_merge', source_id: 's', created_at: new Date(NOW - ago).toISOString() }];

describe('D-065', () => {
  it('D-065 stale after 5 minutes', () => {
    expect(myTurnBadge(at(STALE), [], NOW, STALE, 'ws/p').stale).toBe(false);
    expect(myTurnBadge(at(STALE + 1000), [], NOW, STALE, 'ws/p').stale).toBe(true);
  });
});
