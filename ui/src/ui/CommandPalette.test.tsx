import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { MemoryRouter, Route, Routes, useLocation } from 'react-router';
import { afterEach, describe, expect, it } from 'vitest';
import i18n from '@/i18n';
import { CommandPalette } from './CommandPalette';

afterEach(async () => {
  await i18n.changeLanguage('en');
});

function Where() {
  return <p data-testid="where">{useLocation().pathname}</p>;
}

function renderPalette() {
  return render(
    <MemoryRouter initialEntries={['/']}>
      <CommandPalette />
      <Routes>
        <Route path="*" element={<Where />} />
      </Routes>
    </MemoryRouter>,
  );
}

function open(key: { metaKey?: boolean; ctrlKey?: boolean }) {
  fireEvent.keyDown(document, { key: 'k', ...key });
}

const palette = () => screen.queryByRole('dialog', { name: 'Command palette' });

// An option's name carries its path after the label, e.g. "Reports/reports".
const route = (label: string) => screen.queryByRole('option', { name: new RegExp(`^${label}/`) });

describe('CommandPalette', () => {
  it('is closed until Ctrl+K, and again on a second press', () => {
    renderPalette();
    expect(palette()).not.toBeInTheDocument();

    open({ ctrlKey: true });
    expect(palette()).toBeInTheDocument();

    open({ ctrlKey: true });
    expect(palette()).not.toBeInTheDocument();
  });

  it('opens on Cmd+K too, and ignores a bare k', () => {
    renderPalette();

    fireEvent.keyDown(document, { key: 'k' });
    expect(palette()).not.toBeInTheDocument();

    open({ metaKey: true });
    expect(palette()).toBeInTheDocument();
  });

  it('lists every route the rail offers', () => {
    renderPalette();
    open({ ctrlKey: true });

    for (const name of ['Surveys', 'Coverage', 'Live scan', 'Reports']) {
      expect(route(name)).toBeInTheDocument();
    }
  });

  it('navigates to the chosen route and closes', async () => {
    renderPalette();
    open({ ctrlKey: true });

    fireEvent.click(route('Reports') as HTMLElement);

    // The shared palette navigates a tick after it closes.
    await waitFor(() => expect(screen.getByTestId('where')).toHaveTextContent('/reports'));
    expect(palette()).not.toBeInTheDocument();
  });

  it('filters by what is typed and says when nothing matches', () => {
    renderPalette();
    open({ ctrlKey: true });
    const input = screen.getByPlaceholderText('Go to a page or run a command…');

    fireEvent.change(input, { target: { value: 'cover' } });
    expect(route('Coverage')).toBeInTheDocument();
    expect(route('Live scan')).not.toBeInTheDocument();

    fireEvent.change(input, { target: { value: 'zzzz' } });
    expect(screen.getByText('No matches')).toBeInTheDocument();
  });

  it('switches the language from the palette', async () => {
    renderPalette();
    open({ ctrlKey: true });

    fireEvent.click(screen.getByRole('option', { name: 'Switch language to Español' }));

    await waitFor(() => expect(i18n.resolvedLanguage).toBe('es'));
    expect(palette()).not.toBeInTheDocument();
  });
});
