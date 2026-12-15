// D-063 (REQ-07-012): the 지도 badge counts the 내 차례 (결정) and 막힘 rows only — 'Sam이 할 일' is not counted;
// a window with no project counts every project with the same rule.
import { describe, it, expect } from 'vitest';
import { myTurnBadge } from './myTurn';

const NOW = Date.parse('2026-12-15T12:00:00Z');
const STALE = 5 * 60 * 1000;
const att = (over) => ({ state: 'open', project: 'ws/p', priority: 'normal', source_id: `s-${over.id}`, created_at: new Date(NOW).toISOString(), ...over });

describe('D-063', () => {
  it('D-063 지도 badge counts 결정 and 막힘 rows only', () => {
    expect(myTurnBadge([], [], NOW, STALE, 'ws/p').n).toBe(0);
    const items = [
      att({ id: 1, source_kind: 'session_decision' }),
      att({ id: 2, source_kind: 'epic_merge' }),
      att({ id: 3, source_kind: 'session_handoff' }),
      att({ id: 4, source_kind: 'epic_merge', project: 'ws/q' }),
    ];
    expect(myTurnBadge(items, [], NOW, STALE, 'ws/p').n).toBe(2);
    expect(myTurnBadge(items, [], NOW, STALE, '').n).toBe(3);
  });
});
