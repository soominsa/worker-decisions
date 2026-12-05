// D-027 (REQ-07-012): the 할 일 nav item carries a count badge of open human waits and
// unanswered decisions; with none, no badge.
import { describe, it, expect, vi } from 'vitest';
import { render, screen } from '@testing-library/react';

vi.mock('../../context/stateContexts', () => ({
  useUIState: () => ({ todoMode: false }),
  useAppActions: () => ({ setTodoMode: vi.fn(), setMoreMode: vi.fn(), setSettingsMode: vi.fn(), setExecMode: vi.fn(), showChat: vi.fn(), setSidebarOpen: vi.fn() }),
}));

import { MainNav } from './MainNav';

describe('D-027', () => {
  it('D-027 할 일 badge shows the open count and hides at zero', () => {
    const { unmount } = render(<MainNav attention={{ badge: { n: 3, level: 'normal', stale: false }, motion: 'strong' }} />);
    expect(screen.getByTestId('todo-badge').textContent).toBe('3');
    expect(screen.getByTestId('nav-todo').getAttribute('aria-label')).toBe('할 일 3건');
    unmount();
    render(<MainNav attention={{ badge: { n: 0, level: 'none', stale: false }, motion: 'strong' }} />);
    expect(screen.queryByTestId('todo-badge')).toBeNull();
  });
});
