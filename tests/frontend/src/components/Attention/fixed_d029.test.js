// D-029 (REQ-07-014): the badge blinks (stale) once any counted item has been open over 5 minutes.
import { describe, it, expect } from 'vitest';
import { badgeState } from './attention';
import { STALE_MS } from '../../hooks/useAttention';

describe('D-029', () => {
  it('D-029 stale after 5 minutes open', () => {
    expect(STALE_MS).toBe(5 * 60 * 1000);
    const now = Date.now();
    const item = (ageMs) => ({ source_kind: 'card_decision', state: 'open', priority: 'normal', created_at: new Date(now - ageMs).toISOString() });
    expect(badgeState({ human: 1 }, [item(4 * 60 * 1000)], now, STALE_MS).stale).toBe(false);
    expect(badgeState({ human: 2 }, [item(4 * 60 * 1000), item(6 * 60 * 1000)], now, STALE_MS).stale).toBe(true);
  });
});
