// D-049 (REQ-07-133): with no screen or session in the address, the app opens 할 일; a deep
// link opens what it names.
import { describe, it, expect } from 'vitest';
import { urlModeKey } from './urlSync';

describe('D-049', () => {
  it('D-049 first screen is 할 일', () => {
    expect(urlModeKey({ sessionId: null, view: null })).toBe('todoMode');
    expect(urlModeKey({ sessionId: 's1', view: null })).toBeNull(); // a session link opens the chat
    expect(urlModeKey({ sessionId: null, view: 'exec' })).toBe('execMode');
  });
});
