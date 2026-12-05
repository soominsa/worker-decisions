// D-038 (REQ-07-135): the 작업 중 section shows only the window project's active sessions,
// grouped by project.
import { describe, it, expect } from 'vitest';
import { groupWorkSessions } from './workSessions';

describe('D-038', () => {
  it('D-038 only the scope project active sessions', () => {
    const at = new Date().toISOString();
    const rows = [
      { id: 'a', project_name: 'ws/p', work_state: 'active', last_activity_at: at },
      { id: 'b', project_name: 'ws/q', work_state: 'active', last_activity_at: at },
      { id: 'c', project_name: 'ws/p', work_state: 'later', last_activity_at: at },
    ];
    const groups = groupWorkSessions(rows, { state: 'active', scope: 'ws/p' });
    expect(groups.map((g) => g.project)).toEqual(['ws/p']);
    expect(groups[0].sessions.map((s) => s.id)).toEqual(['a']);
  });
});
