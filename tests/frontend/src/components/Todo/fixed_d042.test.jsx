// D-042 (REQ-07-139): the 나중에 section is folded by default, shows only the window
// project's later sessions with [작업 중으로], and never a 멈춤 mark.
import { describe, it, expect, vi } from 'vitest';
import { render, screen, fireEvent, waitFor } from '@testing-library/react';

vi.mock('../../context/stateContexts', () => ({
  useSessionState: () => ({ activeSessions: [] }),
  useAppActions: () => ({ setSidebarOpen: vi.fn() }),
  useUIState: () => ({}),
}));
vi.mock('../../services/api', () => ({
  api: {
    setWorkState: vi.fn(async () => ({})),
    epicSummariesBySessions: vi.fn(async () => ({ sessions: {} })),
    ledgerBySessions: vi.fn(async () => ({ sessions: {} })),
  },
}));

import { api } from '../../services/api';
import { WorkSessionsSection } from './WorkSessions';

const DAY = 24 * 60 * 60 * 1000;

describe('D-042', () => {
  it('D-042 folded, scoped, no stall mark, back to active', async () => {
    const now = Date.now();
    const old = new Date(now - 30 * DAY).toISOString();
    const rows = [
      { id: 'l1', title: '나중 대화', project_name: 'ws/p', work_state: 'later', last_activity_at: old },
      { id: 'l2', title: '다른 프로젝트', project_name: 'ws/q', work_state: 'later', last_activity_at: old },
    ];
    render(<WorkSessionsSection state="later" rows={rows} scope="ws/p" now={now} reload={vi.fn()} />);
    expect(screen.queryByText('나중 대화')).toBeNull();
    fireEvent.click(screen.getByRole('button', { name: /펼치기/ }));
    expect(screen.getByText('나중 대화')).toBeTruthy();
    expect(screen.queryByText('다른 프로젝트')).toBeNull();
    expect(screen.queryByText(/멈춤/)).toBeNull();
    fireEvent.click(screen.getByRole('button', { name: '작업 중으로' }));
    await waitFor(() => expect(api.setWorkState).toHaveBeenCalledWith('l1', 'active'));
  });
});
