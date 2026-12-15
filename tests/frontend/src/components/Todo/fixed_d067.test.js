// D-067 (REQ-07-136): 작업 중 rows go 내 차례 (not running; last message assistant or an unanswered card) → 도는 중 → oldest activity.
import { describe, it, expect } from 'vitest';
import { groupWorkSessions, rowStatus } from './workSessions';

describe('D-067', () => {
  it('D-067 my turn, running, then oldest', () => {
    const iso = (h) => new Date(Date.UTC(2026, 11, 15, h)).toISOString();
    const row = (id, h, over) => ({ id, project_name: 'ws/p', work_state: 'active', last_activity_at: iso(h), ...over });
    expect(rowStatus(row('x', 1, { last_message_type: 'assistant' }), new Set())).toBe('myturn');
    expect(rowStatus(row('x', 1, { pending_decision: true }), new Set())).toBe('myturn');
    expect(rowStatus(row('x', 1, { last_message_type: 'assistant' }), new Set(['x']))).toBe('running');
    const rows = [row('waitNew', 9), row('waitOld', 1), row('run', 5), row('mine', 8, { last_message_type: 'assistant' })];
    const order = groupWorkSessions(rows, { state: 'active', runningIds: ['run'] })[0].sessions.map((s) => s.id);
    expect(order).toEqual(['mine', 'run', 'waitOld', 'waitNew']);
  });
});
