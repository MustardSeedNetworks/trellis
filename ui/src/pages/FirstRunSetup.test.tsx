import { render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { fetchSession } from '@/lib/auth';
import { FirstRunSetup } from './FirstRunSetup';

function json(status: number, body: unknown): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  });
}

describe('FirstRunSetup', () => {
  afterEach(() => {
    vi.unstubAllGlobals();
  });

  async function renderProbedAt(origin: string): Promise<void> {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(json(200, { claimed: false, passkeyOrigin: origin })),
    );
    await fetchSession();
    render(<FirstRunSetup code={undefined} onAlreadySetUp={() => {}} onSignedIn={() => {}} />);
    await screen.findByTestId('setup-frame');
  }

  it('says where passkeys work on another origin', async () => {
    await renderProbedAt('https://trellis.example.com');
    expect(screen.getByTestId('setup-passkey-elsewhere')).toHaveTextContent(
      'https://trellis.example.com',
    );
  });

  it('says nothing on the passkey origin', async () => {
    await renderProbedAt(window.location.origin);
    expect(screen.queryByTestId('setup-passkey-elsewhere')).not.toBeInTheDocument();
  });
});
