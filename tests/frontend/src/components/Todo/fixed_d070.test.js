// D-070 (REQ-07-139): the 대기 section shows only the window project's computed waiting sessions.
import { describe, it, expect } from 'vitest';
import { groupWorkSessions } from './workSessions';

describe('D-070', () => {
  it('D-070 waiting section is scoped computed waiting rows', () => {
    const t = new Date(Date.UTC(2026, 11, 15)).toISOString();
    const rows = [
      { id: 'w', project_name: 'ws/p', work_state: 'waiting', last_activity_at: t },
      { id: 'a', project_name: 'ws/p', work_state: 'active', last_activity_at: t },
      { id: 'o', project_name: 'ws/q', work_state: 'waiting', last_activity_at: t },
    ];
    const groups = groupWorkSessions(rows, { state: 'waiting', scope: 'ws/p' });
    expect(groups.map((g) => g.project)).toEqual(['ws/p']);
    expect(groups[0].sessions.map((s) => s.id)).toEqual(['w']);
  });
});
