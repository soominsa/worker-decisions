// D-030 (REQ-07-016): the badge blink strength is strong / soft / off, strong when never set,
// and the badge carries the chosen strength.
import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, screen } from '@testing-library/react';

vi.mock('../../context/stateContexts', () => ({
  useUIState: () => ({}),
  useAppActions: () => ({ setTodoMode: vi.fn(), setMoreMode: vi.fn(), setSettingsMode: vi.fn(), setExecMode: vi.fn(), showChat: vi.fn(), setSidebarOpen: vi.fn() }),
}));

import { getAttentionMotion, setAttentionMotion } from '../../hooks/useAttention';
import { MainNav } from '../Nav/MainNav';

describe('D-030', () => {
  beforeEach(() => localStorage.clear());
  it('D-030 default strong, settable soft/off, badge uses it', () => {
    expect(getAttentionMotion()).toBe('strong');
    setAttentionMotion('soft');
    expect(getAttentionMotion()).toBe('soft');
    setAttentionMotion('off');
    expect(getAttentionMotion()).toBe('off');
    setAttentionMotion('bogus');
    expect(getAttentionMotion()).toBe('strong');
    render(<MainNav attention={{ badge: { n: 1, level: 'normal', stale: true }, motion: 'soft' }} />);
    expect(screen.getByTestId('todo-badge').className).toContain('motion-soft');
  });
});
