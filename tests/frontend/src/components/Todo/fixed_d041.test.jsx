// D-041 (REQ-07-138): [내려놓기] on a stalled 작업 중 row offers [나중에로] (state later) and
// [끝냄] (state none).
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

describe('D-041', () => {
  it('D-041 내려놓기 offers 나중에로 and 끝냄', async () => {
    const now = Date.now();
    const rows = [{ id: 's1', title: '멈춘 대화', project_name: 'ws/p', work_state: 'active', last_activity_at: new Date(now - 10 * DAY).toISOString() }];
    for (const [choice, next] of [['나중에로', 'later'], ['끝냄', '']]) {
      vi.mocked(api.setWorkState).mockClear();
      const r = render(<WorkSessionsSection state="active" rows={rows} scope="ws/p" now={now} reload={vi.fn()} />);
      expect(screen.queryByRole('button', { name: choice })).toBeNull();
      fireEvent.click(await screen.findByRole('button', { name: '내려놓기' }));
      fireEvent.click(screen.getByRole('button', { name: choice }));
      await waitFor(() => expect(api.setWorkState).toHaveBeenCalledWith('s1', next));
      r.unmount();
    }
  });
});
