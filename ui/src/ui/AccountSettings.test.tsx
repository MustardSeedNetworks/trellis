import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { fetchSession } from '@/lib/auth';
import { AccountSettings } from './AccountSettings';

function json(status: number, body: unknown): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  });
}

describe('AccountSettings', () => {
  afterEach(() => {
    vi.unstubAllGlobals();
  });

  async function probedPasskeyOrigin(origin: string): Promise<void> {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(json(200, { claimed: true, passkeyOrigin: origin })),
    );
    await fetchSession();
  }

  it('lists passkeys on the passkey origin', async () => {
    await probedPasskeyOrigin(window.location.origin);
    vi.stubGlobal(
      'fetch',
      vi.fn(async (url: string) =>
        url === '/api/v1/auth/passkeys'
          ? json(200, [{ id: 'pk-1', name: 'Laptop', createdAt: '2026-12-21T12:00:00Z' }])
          : json(200, { enabled: false }),
      ),
    );
    render(<AccountSettings />);
    expect(await screen.findByTestId('account-passkey-pk-1')).toHaveTextContent('Laptop');
    expect(screen.queryByTestId('account-passkey-elsewhere')).not.toBeInTheDocument();
  });

  it('says where passkeys work on another origin', async () => {
    await probedPasskeyOrigin('https://trellis.example.com');
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(json(200, { enabled: false })));
    render(<AccountSettings />);
    expect(await screen.findByTestId('account-passkey-elsewhere')).toHaveTextContent(
      'https://trellis.example.com',
    );
    expect(screen.queryByTestId('account-passkeys')).not.toBeInTheDocument();
  });

  it('shows whether the authenticator app is on', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(json(200, { enabled: false })));
    render(<AccountSettings />);
    expect(await screen.findByTestId('account-totp-set-up')).toBeInTheDocument();
    expect(screen.queryByTestId('account-totp-remove')).not.toBeInTheDocument();
  });

  it('changes the password and says other sessions were signed out', async () => {
    const send = vi.fn(async (url: string, _init?: RequestInit) =>
      url === '/api/v1/auth/password'
        ? json(200, { username: 'surveyor', csrfToken: 'tok-new' })
        : json(200, { enabled: true }),
    );
    vi.stubGlobal('fetch', send);
    render(<AccountSettings />);
    await userEvent.click(await screen.findByTestId('account-password-change'));
    await userEvent.type(screen.getByTestId('account-current-password'), 'old passphrase');
    await userEvent.type(screen.getByTestId('account-new-password'), 'a new long passphrase');
    await userEvent.click(screen.getByTestId('account-confirm'));

    expect(await screen.findByTestId('account-success')).toHaveTextContent('Password changed.');
    const change = send.mock.calls.find(([url]) => url === '/api/v1/auth/password');
    expect(JSON.parse(change?.[1]?.body as string)).toEqual({
      currentPassword: 'old passphrase',
      newPassword: 'a new long passphrase',
    });
  });

  it('puts a wrong current password on the current-password field', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(async (url: string) =>
        url === '/api/v1/auth/password'
          ? json(403, {
              code: 'permission_denied',
              message: 'That password is not correct.',
              field: 'password',
            })
          : json(200, { enabled: false }),
      ),
    );
    render(<AccountSettings />);
    await userEvent.click(await screen.findByTestId('account-password-change'));
    await userEvent.type(screen.getByTestId('account-current-password'), 'wrong');
    await userEvent.type(screen.getByTestId('account-new-password'), 'a new long passphrase');
    await userEvent.click(screen.getByTestId('account-confirm'));

    expect(await screen.findByText('That password is not correct.')).toBeInTheDocument();
    expect(screen.queryByTestId('account-success')).not.toBeInTheDocument();
  });
});
