// D-031 (REQ-07-018): open items split into 사람 대기 / 답하지 않은 결정 / 알림 sections, oldest first.
import { describe, it, expect } from 'vitest';
import { todoSection, oldestFirst } from './attention';

describe('D-031', () => {
  it('D-031 sections and oldest first', () => {
    expect(todoSection({ source_kind: 'epic_approval' })).toBe('human');
    expect(todoSection({ source_kind: 'card_decision' })).toBe('human');
    expect(todoSection({ source_kind: 'session_decision' })).toBe('decision');
    expect(todoSection({ source_kind: 'todo_decision' })).toBe('decision');
    expect(todoSection({ source_kind: 'spec_notice' })).toBe('notice');
    const sorted = oldestFirst([
      { id: 'new', created_at: '2026-11-28T10:00:00Z' },
      { id: 'old', created_at: '2026-11-27T10:00:00Z' },
      { id: 'bad', created_at: 'nope' },
    ]).map((i) => i.id);
    expect(sorted).toEqual(['old', 'new', 'bad']);
  });
});
