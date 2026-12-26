/**
 * A path that matches no route used to render the same friendly "not built
 * yet" panel every unbuilt rail item did, so a typo in the address bar looked
 * like a feature on its way. Every rail entry now has a page, which makes an
 * unmatched path a mistake rather than a promise.
 */
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import axe from 'axe-core';
import { BrowserRouter, MemoryRouter } from 'react-router';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import i18n from '@/i18n';
import enPages from '../../internal/i18n/locales/en/pages.json' with { type: 'json' };
import esPages from '../../internal/i18n/locales/es/pages.json' with { type: 'json' };
import { App } from './App';

vi.mock('@/lib/client', () => ({
  daemonClient: {
    getConfig: vi.fn().mockResolvedValue({
      listenAddr: '127.0.0.1:8446',
      dataDir: '/data',
      captureMode: 'scan',
      logFile: '',
    }),
    listCaptureAdapters: vi.fn().mockResolvedValue({ adapters: [] }),
  },
  surveyClient: {
    listSurveys: vi.fn().mockResolvedValue({ surveys: [] }),
    getCaptureCapability: vi.fn().mockResolvedValue({ available: true, reason: '', remedy: '' }),
  },
}));

function renderAt(path: string) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return render(
    <QueryClientProvider client={client}>
      <MemoryRouter initialEntries={[path]}>
        <App />
      </MemoryRouter>
    </QueryClientProvider>,
  );
}

afterEach(() => vi.unstubAllGlobals());

describe('App routing', () => {
  it('says a mistyped address is not a page, with a way back', async () => {
    renderAt('/interferance');

    const panel = await screen.findByTestId('not-found');
    expect(panel).toHaveTextContent(/not found/i);
    // A bare "Page not found" could be anyone's; this one says whose.
    expect(panel).toHaveTextContent('Trellis');
    // The rail also links to Surveys, so the way back is looked for inside the
    // panel — the point is that the page itself offers one.
    expect(within(panel).getByRole('link', { name: /surveys/i })).toBeInTheDocument();
  });

  it('gives the 404 the same header as every page, neutral and with a trail', async () => {
    renderAt('/interferance');

    const panel = await screen.findByTestId('not-found');
    expect(within(panel).getByTestId('page-header-eyebrow')).toHaveTextContent('Trellis');
    expect(within(panel).getByTestId('page-header-title')).toHaveTextContent('Page not found');
    expect(within(panel).getByTestId('breadcrumbs')).toHaveTextContent('Trellis');
    expect(document.title).toBe('Page not found \u00b7 Trellis');
  });
});

describe('App shell', () => {
  it('resolves a trailing-slash route to its page title', async () => {
    renderAt('/live/');
    expect(await screen.findByTestId('page-header-help-button')).toHaveAccessibleName(
      'Open help for Live scan',
    );
    expect(document.title).toBe('Live scan \u00b7 Trellis');
  });

  it('offers page help, sets the document title, and places skip navigation first', async () => {
    const { container } = renderAt('/');
    expect(await screen.findByTestId('page-header-help-button')).toHaveAccessibleName(
      'Open help for Surveys',
    );
    expect(document.title).toBe('Surveys \u00b7 Trellis');
    const skip = screen.getByTestId('skip-to-content');
    expect(container.querySelector('a,button,input,select,textarea')).toBe(skip);
    expect(skip).toHaveAttribute('href', '#main-content');
    expect(screen.getByRole('main')).toHaveAttribute('tabindex', '-1');
  });

  it('wears the header the registry gives the route, above the page body', async () => {
    renderAt('/');

    // The header strip is rendered by the shell from the registry entry, not
    // by the page, so a page that never rendered its own title still gets one.
    expect(await screen.findByTestId('page-header-title')).toHaveTextContent(/surveys/i);
    // No rail group has a header, so no page has a kicker to wear.
    expect(screen.getByTestId('page-header-eyebrow')).toBeEmptyDOMElement();
    // Every page carries a trail that ends on itself, as plain text.
    const trail = screen.getByTestId('breadcrumbs');
    expect(within(trail).getByRole('link', { name: 'Trellis' })).toHaveAttribute('href', '/');
    expect(within(trail).getByText('Surveys')).toHaveAttribute('aria-current', 'page');
    expect(await screen.findByRole('heading', { name: /surveys/i })).toBeInTheDocument();
  });
});

describe('App daemon status', () => {
  it("shows the running daemon's version in the rail, not the bundle's", async () => {
    vi.stubGlobal(
      'fetch',
      vi
        .fn()
        // A fresh Response per call, as a real fetch gives: the version read and
        // the connection check each consume their own body.
        .mockImplementation(
          async () =>
            new Response(
              JSON.stringify({ version: '9.8.7', commit: 'c', buildTime: 't', uiBuildHash: 'h' }),
              { status: 200, headers: { 'Content-Type': 'application/json' } },
            ),
        ),
    );
    renderAt('/');

    expect(
      await within(screen.getByTestId('sidebar-desktop')).findByText('v9.8.7'),
    ).toBeInTheDocument();
    expect(screen.queryByTestId('daemon-unreachable-banner')).not.toBeInTheDocument();
  });

  it('says so above the page when the daemon stops answering', async () => {
    vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new TypeError('network')));
    renderAt('/');

    expect(await screen.findByTestId('daemon-unreachable-banner')).toHaveTextContent(
      "Can't reach the Trellis daemon",
    );
  });

  it('draws the phone top bar and opens Settings from the rail', async () => {
    renderAt('/');

    expect(await screen.findByTestId('mobile-menu-toggle')).toBeInTheDocument();
    await userEvent.click(
      within(screen.getByTestId('sidebar-desktop')).getByTestId('rail-settings'),
    );

    const drawer = screen.getByTestId('settings-drawer');
    expect(within(drawer).getByRole('tab', { name: 'Appearance' })).toHaveAttribute(
      'aria-selected',
      'true',
    );
    expect(within(drawer).getByTestId('language-switcher')).toBeInTheDocument();
    expect(within(drawer).getByRole('radio', { name: 'System' })).toBeChecked();

    await userEvent.click(within(drawer).getByRole('tab', { name: 'Daemon' }));
    expect(
      await within(screen.getByTestId('settings-daemon')).findByText('127.0.0.1:8446'),
    ).toBeInTheDocument();

    await userEvent.click(within(drawer).getByRole('tab', { name: 'About' }));
    expect(within(screen.getByTestId('settings-about')).getByText('Version')).toBeInTheDocument();
  });

  it('opens page help and Settings from the rail and the phone menu, and closes Settings', async () => {
    renderAt('/live');

    await userEvent.click(
      within(await screen.findByTestId('sidebar-desktop')).getByTestId('rail-help'),
    );
    expect(screen.getByTestId('page-help-drawer')).toHaveAccessibleName('Help: Live scan');
    await userEvent.keyboard('{Escape}');

    // The phone menu holds a second rail; its last-mounted controls are the menu's.
    await userEvent.click(screen.getByTestId('mobile-menu-toggle'));
    await userEvent.click(screen.getAllByTestId('rail-help').at(-1) as HTMLElement);
    expect(screen.getByTestId('page-help-drawer')).toHaveAccessibleName('Help: Live scan');
    await userEvent.keyboard('{Escape}');

    await userEvent.click(screen.getByTestId('mobile-menu-toggle'));
    await userEvent.click(screen.getAllByTestId('rail-settings').at(-1) as HTMLElement);
    const drawer = screen.getByTestId('settings-drawer');
    await userEvent.click(within(drawer).getByRole('button', { name: 'Close settings' }));
    expect(screen.queryByTestId('settings-drawer')).not.toBeInTheDocument();
  });

  it('opens page help in the shared right drawer and closes it with Escape', async () => {
    renderAt('/');

    await userEvent.click(await screen.findByTestId('page-header-help-button'));
    const drawer = screen.getByTestId('page-help-drawer');
    expect(drawer).toHaveAccessibleName('Help: Surveys');
    expect(within(drawer).getByTestId('page-help-copy')).not.toBeEmptyDOMElement();

    await userEvent.keyboard('{Escape}');
    expect(screen.queryByTestId('page-help-drawer')).not.toBeInTheDocument();
  });
});

const ROUTES = [
  { path: '/', key: 'surveys' },
  { path: '/coverage', key: 'coverage' },
  { path: '/live', key: 'live' },
  { path: '/reports', key: 'reports' },
] as const;

describe.each([
  { language: 'en', copy: enPages, help: 'Help' },
  { language: 'es', copy: esPages, help: 'Ayuda' },
])('page help in $language', ({ language, copy, help }) => {
  beforeEach(async () => {
    await i18n.changeLanguage(language);
  });
  afterEach(async () => {
    await i18n.changeLanguage('en');
  });

  it.each(ROUTES)('$path has named controls and help that hands focus back', async (route) => {
    const { container } = renderAt(route.path);
    const { title } = copy[route.key];
    expect(await screen.findByTestId('page-header-title')).toHaveTextContent(title);
    expect(document.title).toBe(`${title} \u00b7 Trellis`);

    const names = await axe.run(container, {
      runOnly: ['button-name', 'link-name', 'aria-command-name'],
    });
    expect(names.violations).toEqual([]);
    expect(names.incomplete).toEqual([]);
    expect(names.passes.length).toBeGreaterThan(0);

    const opener = screen.getByTestId('page-header-help-button');
    await userEvent.click(opener);
    expect(screen.getByTestId('page-help-drawer')).toHaveAccessibleName(`${help}: ${title}`);
    expect(screen.getByTestId('page-help-copy')).toHaveTextContent(copy.help[route.key]);
    expect(screen.getByTestId('page-help-drawer-close')).toHaveFocus();
    await userEvent.keyboard('{Escape}');
    expect(screen.queryByTestId('page-help-drawer')).not.toBeInTheDocument();
    expect(opener).toHaveFocus();

    await userEvent.click(opener);
    await userEvent.click(screen.getByTestId('page-help-drawer-close'));
    expect(screen.queryByTestId('page-help-drawer')).not.toBeInTheDocument();
    expect(opener).toHaveFocus();
  });
});

describe('page help and the address', () => {
  afterEach(() => window.history.replaceState(null, '', '/'));

  it('stays closed when browser history changes the page', async () => {
    window.history.replaceState(null, '', '/');
    render(
      <QueryClientProvider client={new QueryClient()}>
        <BrowserRouter>
          <App />
        </BrowserRouter>
      </QueryClientProvider>,
    );
    const title = (name: string) =>
      waitFor(() => expect(document.title).toBe(`${name} \u00b7 Trellis`));
    await title('Surveys');
    await userEvent.click(
      within(screen.getByTestId('sidebar-desktop')).getByTestId('nav-item-coverage'),
    );
    await title('Coverage');
    await userEvent.click(screen.getByTestId('page-header-help-button'));
    expect(screen.getByTestId('page-help-drawer')).toBeInTheDocument();

    window.history.back();
    await title('Surveys');
    expect(screen.queryByTestId('page-help-drawer')).not.toBeInTheDocument();
    window.history.forward();
    await title('Coverage');
    expect(screen.queryByTestId('page-help-drawer')).not.toBeInTheDocument();
  });

  it('has help to give on an address that is not a page', async () => {
    renderAt('/nope');
    await screen.findByTestId('not-found');
    const railHelp = within(screen.getByTestId('sidebar-desktop')).getByTestId('rail-help');
    await userEvent.click(railHelp);
    expect(screen.getByTestId('page-help-copy')).not.toBeEmptyDOMElement();
    await userEvent.keyboard('{Escape}');
    expect(railHelp).toHaveFocus();
  });
});

describe('the theme choice', () => {
  const dark = () => document.documentElement.classList.contains('dark');
  const railTheme = () => within(screen.getByTestId('sidebar-desktop')).getByTestId('rail-theme');

  it('is one choice, whether made in Settings or on the rail', async () => {
    renderAt('/');
    const openSettings = async () => {
      await userEvent.click(
        within(screen.getByTestId('sidebar-desktop')).getByTestId('rail-settings'),
      );
      return within(screen.getByTestId('settings-drawer'));
    };
    await screen.findByTestId('page-header-title');

    const settings = await openSettings();
    expect(settings.getByRole('radio', { name: 'System' })).toBeChecked();
    await userEvent.click(settings.getByRole('radio', { name: 'Dark' }));
    expect(dark()).toBe(true);
    await userEvent.keyboard('{Escape}');
    expect(railTheme()).toHaveAccessibleName('Switch to light theme');

    await userEvent.click(railTheme());
    expect(dark()).toBe(false);
    expect((await openSettings()).getByRole('radio', { name: 'Light' })).toBeChecked();
  });
});
