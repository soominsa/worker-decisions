// D-028 (REQ-07-013): no open badge item hides the badge; only normal items are orange
// (normal); any high item makes it red (high).
import { describe, it, expect } from 'vitest';
import { badgeState } from './attention';

const it0 = (over) => ({ source_kind: 'epic_approval', state: 'open', priority: 'normal', project: 'projects/p', created_at: new Date().toISOString(), ...over });

describe('D-028', () => {
  it('D-028 badge level follows the open items priority', () => {
    const now = Date.now();
    expect(badgeState({ human: 0 }, [], now, 300000).level).toBe('none');
    expect(badgeState({ human: 2 }, [it0(), it0()], now, 300000).level).toBe('normal');
    expect(badgeState({ human: 2 }, [it0(), it0({ priority: 'high' })], now, 300000).level).toBe('high');
    // a resolved high item does not colour the badge
    expect(badgeState({ human: 1 }, [it0(), it0({ priority: 'high', state: 'resolved' })], now, 300000).level).toBe('normal');
  });
});
