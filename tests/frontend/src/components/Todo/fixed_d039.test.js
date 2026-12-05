// D-039 (REQ-07-136): rows go 내 차례 → 도는 중 → oldest activity; finished rows sink to the end.
import { describe, it, expect } from 'vitest';
import { groupWorkSessions, rowStatus } from './workSessions';

describe('D-039', () => {
  it('D-039 my turn, running, then oldest', () => {
    const iso = (h) => new Date(Date.UTC(2026, 10, 28, h)).toISOString();
    const row = (id, h, over) => ({ id, project_name: 'ws/p', work_state: 'active', last_activity_at: iso(h), ...over });
    expect(rowStatus(row('x', 1, { last_message_type: 'assistant' }), new Set())).toBe('myturn');
    expect(rowStatus(row('x', 1, { pending_decision: true }), new Set())).toBe('myturn');
    expect(rowStatus(row('x', 1, { last_message_type: 'assistant' }), new Set(['x']))).toBe('running');
    const rows = [
      row('waitNew', 9), row('waitOld', 1), row('run', 5), row('mine', 8, { last_message_type: 'assistant' }), row('done', 0),
    ];
    const order = groupWorkSessions(rows, { state: 'active', runningIds: ['run'], finishedIds: ['done'] })[0].sessions.map((s) => s.id);
    expect(order).toEqual(['mine', 'run', 'waitOld', 'waitNew', 'done']);
  });
});
