import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { TrustCertificate } from './TrustCertificate';

describe('TrustCertificate', () => {
  beforeEach(() => {
    vi.stubGlobal('URL', {
      ...URL,
      createObjectURL: vi.fn(() => 'blob:cert'),
      revokeObjectURL: vi.fn(),
    });
  });
  afterEach(() => vi.unstubAllGlobals());

  it.each([
    ['trust-certificate-macos', 'macos', 'trellis.mobileconfig'],
    ['trust-certificate-crt', 'crt', 'trellis.crt'],
  ])('%s asks the daemon for the %s form and saves it as %s', async (testId, format, name) => {
    const send = vi.fn().mockResolvedValue(
      new Response('cert', {
        status: 200,
        headers: { 'Content-Disposition': `attachment; filename="${name}"` },
      }),
    );
    vi.stubGlobal('fetch', send);
    const click = vi
      .spyOn(HTMLAnchorElement.prototype, 'click')
      .mockImplementation(() => undefined);

    render(<TrustCertificate />);
    await userEvent.click(screen.getByTestId(testId));

    expect(send).toHaveBeenCalledWith(`/certificate?format=${format}`, {
      credentials: 'same-origin',
    });
    expect(click).toHaveBeenCalledTimes(1);
    expect((click.mock.contexts[0] as HTMLAnchorElement).download).toBe(name);
    expect(screen.queryByTestId('trust-certificate-error')).toBeNull();
    click.mockRestore();
  });

  // A certificate trellisd did not generate is refused, and the page says why.
  it('shows the daemon refusal', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(
        new Response(
          JSON.stringify({
            code: 'precondition',
            message: 'This Trellis serves a certificate it did not generate.',
            hint: 'Trust the authority that issued that certificate instead.',
            requestId: 'req-cert',
          }),
          { status: 422, headers: { 'Content-Type': 'application/json' } },
        ),
      ),
    );
    render(<TrustCertificate />);
    await userEvent.click(screen.getByTestId('trust-certificate-crt'));
    expect(await screen.findByTestId('trust-certificate-error')).toHaveTextContent(
      'did not generate',
    );
  });

  it('gives the install steps for every OS', () => {
    render(<TrustCertificate />);
    expect(screen.getByTestId('trust-certificate')).toHaveTextContent(/macOS/);
    expect(screen.getByTestId('trust-certificate')).toHaveTextContent(/Windows/);
    expect(screen.getByTestId('trust-certificate')).toHaveTextContent(/Linux/);
  });
});
