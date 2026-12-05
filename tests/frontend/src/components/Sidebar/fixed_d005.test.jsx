// D-005 (REQ-01-051): a GitHub-connected project links a session PR by number only; an
// unconnected one shows the GitHub connect notice instead of the number input.
import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, screen, fireEvent, waitFor } from '@testing-library/react';

const fixedD005Actions = {
  selectSession: vi.fn(), deleteSession: vi.fn(), renameSession: vi.fn(), forkSession: vi.fn(),
  setWorkState: vi.fn(), setSessionFolder: vi.fn(), archiveSession: vi.fn(), createSession: vi.fn(),
  refreshSessions: vi.fn(), setSidebarOpen: vi.fn(), loadMoreSessions: vi.fn(), loadFolders: vi.fn(),
  createFolder: vi.fn(), deleteFolder: vi.fn(), setSessionKind: vi.fn(),
  loadMoreArchived: vi.fn(), searchSessions: vi.fn(), updateSessionFields: vi.fn(),
};
let fixedD005State;
vi.mock('../../context/stateContexts', () => ({
  useSessionState: () => fixedD005State,
  useAppActions: () => fixedD005Actions,
}));
vi.mock('../../services/api', () => ({
  default: { linkSessionPR: vi.fn(), flagSessionPR: vi.fn(), addSessionToToday: vi.fn(), getGitHubConnection: vi.fn() },
}));

import api from '../../services/api';
import { SessionList } from './SessionList';
import { ToastHost } from '../common/Toast';

describe('D-005', () => {
  beforeEach(() => {
    vi.clearAllMocks();
    fixedD005State = {
      folders: [], currentProject: { id: 'projects/p', name: 'p' }, currentSession: null, activeSessions: [],
      hasMoreSessions: false, hasMoreArchived: false, archivedTotal: 0, searchResults: null, sessionKind: 'chat',
      sessions: [{ id: 'c1', title: '대화', role: '', updated_at: new Date().toISOString() }],
    };
  });
  const openLink = () => {
    const r = render(<><SessionList onNewChat={vi.fn()} /><ToastHost /></>);
    fireEvent.click(screen.getAllByLabelText('더 보기')[0]);
    fireEvent.click(screen.getByText('PR 연결…'));
    return r;
  };

  it('D-005 PR link by number only when GitHub is connected', async () => {
    api.getGitHubConnection.mockResolvedValue({ app_registered: true, connected: false, link: null });
    const first = openLink();
    expect((await screen.findByRole('status')).textContent).toContain('GitHub를 먼저 연결');
    expect(screen.queryByRole('textbox', { name: /PR 번호/ })).toBeNull();
    expect(api.linkSessionPR).not.toHaveBeenCalled();
    first.unmount();

    api.getGitHubConnection.mockResolvedValue({ app_registered: true, connected: true, link: { repo: 'o/r' } });
    api.linkSessionPR.mockResolvedValue({ linked: true, number: 42, role: 'requester' });
    openLink();
    const input = await screen.findByRole('textbox', { name: /PR 번호/ });
    fireEvent.change(input, { target: { value: '#42' } });
    fireEvent.keyDown(input, { key: 'Enter' });
    await waitFor(() => expect(api.linkSessionPR).toHaveBeenCalledWith('c1', 42));
  });
});
