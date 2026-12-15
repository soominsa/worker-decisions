// D-064 (REQ-07-013): no counted item → no badge (none); normal only → normal; a counted high → high.
// A high item the badge does not count (snoozed) does not colour it.
import { describe, it, expect } from 'vitest';
import { myTurnBadge } from './myTurn';

const NOW = Date.parse('2026-12-15T12:00:00Z');
const att = (over) => ({ state: 'open', project: 'ws/p', priority: 'normal', source_id: `s-${over.id}`, created_at: new Date(NOW).toISOString(), ...over });
const level = (items) => myTurnBadge(items, [], NOW, 5 * 60 * 1000, 'ws/p').level;

describe('D-064', () => {
  it('D-064 badge level follows counted items only', () => {
    expect(level([])).toBe('none');
    expect(level([att({ id: 1, source_kind: 'epic_merge' })])).toBe('normal');
    expect(level([att({ id: 1, source_kind: 'epic_merge' }), att({ id: 2, source_kind: 'epic_clarify', priority: 'high' })])).toBe('high');
    expect(level([att({ id: 1, source_kind: 'epic_merge' }), att({ id: 2, source_kind: 'epic_clarify', priority: 'high', state: 'snoozed' })])).toBe('normal');
  });
});
