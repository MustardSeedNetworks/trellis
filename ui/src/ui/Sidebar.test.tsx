/**
 * What Trellis gives the shared rail: its pages, the connection's verdict, and
 * the shell's drawers. The rail's own behaviour is ui-shared's to test.
 */

import type { ConnectionState } from '@mustardseednetworks/ui-shared/useConnectionStatus';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter } from 'react-router';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { Sidebar } from './Sidebar';

interface Handlers {
  onOpenHelp?: () => void;
  onOpenSettings?: () => void;
  connection?: ConnectionState;
}

function renderSidebar(handlers: Handlers = {}) {
  return render(
    <MemoryRouter>
      <Sidebar
        version="v1.2.3-4-gabcdef-dirty"
        connection={handlers.connection ?? 'connected'}
        onOpenHelp={handlers.onOpenHelp ?? (() => undefined)}
        onOpenSettings={handlers.onOpenSettings ?? (() => undefined)}
      />
    </MemoryRouter>,
  );
}

beforeEach(() => localStorage.clear());
afterEach(() => vi.restoreAllMocks());

describe('Sidebar pages', () => {
  it('lists the pages in the rail, and in the phone menu under the product name', async () => {
    renderSidebar();
    const names = ['Surveys', 'Coverage', 'Live scan', 'Reports'];
    const linked = (within: HTMLElement) =>
      [...within.querySelectorAll('nav a')].map((link) => link.textContent);
    expect(linked(screen.getByRole('complementary', { name: 'Navigation' }))).toEqual(names);

    expect(screen.getByTestId('mobile-top-bar')).toHaveTextContent('Trellis');
    await userEvent.click(screen.getByTestId('mobile-menu-toggle'));
    expect(linked(screen.getByRole('dialog', { name: 'Navigation menu' }))).toEqual(names);
  });

  it('still draws and collapses when site data is blocked', async () => {
    const blocked = new DOMException('The operation is insecure.', 'SecurityError');
    vi.spyOn(Storage.prototype, 'getItem').mockImplementation(() => {
      throw blocked;
    });
    vi.spyOn(Storage.prototype, 'setItem').mockImplementation(() => {
      throw blocked;
    });
    const warn = vi.spyOn(console, 'warn').mockImplementation(() => undefined);
    renderSidebar();
    await userEvent.click(screen.getByTestId('rail-collapse'));
    expect(screen.getByRole('button', { name: 'Expand sidebar' })).toBeInTheDocument();
    expect(warn).toHaveBeenCalledWith('localStorage write refused', 'msn-rail-collapsed', blocked);
  });
});

describe('Sidebar footer', () => {
  it('asks the shell to open Settings and the current page help', async () => {
    const user = userEvent.setup();
    const onOpenSettings = vi.fn();
    const onOpenHelp = vi.fn();
    renderSidebar({ onOpenSettings, onOpenHelp });

    await user.click(screen.getByTestId('rail-settings'));
    await user.click(screen.getByTestId('rail-help'));

    expect(onOpenSettings).toHaveBeenCalledOnce();
    expect(onOpenHelp).toHaveBeenCalledOnce();
  });

  it('keeps the language selector and the theme words out of the rail', () => {
    renderSidebar();

    expect(screen.queryByTestId('language-switcher')).not.toBeInTheDocument();
    expect(screen.queryByText(/Theme:/)).not.toBeInTheDocument();
  });

  it('says whether the daemon answers, and shows the version as v<semver>', () => {
    const { unmount } = renderSidebar({ connection: 'disconnected' });
    expect(screen.getByTestId('rail-status')).toHaveTextContent('Disconnected');
    expect(screen.getByTestId('rail-version')).toHaveTextContent('v1.2.3');
    expect(screen.getByTestId('rail-version')).not.toHaveTextContent('dirty');
    unmount();

    renderSidebar({ connection: 'connected' });
    expect(screen.getByTestId('rail-status')).toHaveTextContent('Connected');
  });

  it('takes no verdict until the first probe answers', () => {
    renderSidebar({ connection: 'checking' });
    expect(screen.queryByTestId('rail-status')).not.toBeInTheDocument();
  });

  // Every daemon has a session now (ADR-0012), so the rail always offers to
  // end it.
  it('always offers sign-out', () => {
    renderSidebar();

    expect(screen.getByTestId('rail-sign-out')).toBeInTheDocument();
  });

  it('flips light and dark from the quick toggle, naming where a click goes', async () => {
    const user = userEvent.setup();
    localStorage.setItem('trellis-theme', 'light');
    renderSidebar();

    const toggle = screen.getByTestId('rail-theme');
    expect(toggle).toHaveAccessibleName('Switch to dark theme');
    await user.click(toggle);

    expect(toggle).toHaveAccessibleName('Switch to light theme');
    expect(localStorage.getItem('trellis-theme')).toBe('dark');
  });
});
