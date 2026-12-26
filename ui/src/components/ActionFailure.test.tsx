import { Code, ConnectError } from '@connectrpc/connect';
import { act, fireEvent, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import i18n from '@/i18n';
import { connectFailure } from '@/test/connectFailure';
import { ActionFailure } from './ActionFailure';

const refusal = () =>
  connectFailure('the plan would strand 3 points', Code.FailedPrecondition, {
    code: 'precondition',
    hint: 'Use a plan of the same size.',
    requestId: 'req-1',
  });

const refusedPower = (code: string, values: Record<string, number> = { min: -10, max: 36 }) =>
  connectFailure("The daemon's own words.", Code.InvalidArgument, {
    code: 'invalid_input',
    hint: "The daemon's own hint.",
    text: { code, values },
  });

afterEach(async () => {
  await i18n.changeLanguage('en');
});

describe('ActionFailure', () => {
  it('words a refusal by its code, and again when the language changes', async () => {
    render(<ActionFailure error={refusedPower('tx_power_range')} />);
    const hint = screen.getByTestId('action-error-hint');
    expect(hint).toHaveTextContent('Enter a transmit power between -10 and 36 dBm.');

    await act(() => i18n.changeLanguage('es'));

    expect(screen.getByRole('alert')).toHaveTextContent('La potencia de transmisión está fuera');
    expect(hint).toHaveTextContent('Escriba una potencia de transmisión entre -10 y 36 dBm.');
  });

  it.each([
    ['a code it does not know', refusedPower('from_a_newer_daemon')],
    ['a text whose value did not come', refusedPower('tx_power_range', { min: -10 })],
  ])("keeps the daemon's words for %s", async (_, error) => {
    await i18n.changeLanguage('es');
    render(<ActionFailure error={error} />);

    expect(screen.getByRole('alert')).toHaveTextContent("The daemon's own words.");
    expect(screen.getByTestId('action-error-hint')).toHaveTextContent("The daemon's own hint.");
  });

  it('renders nothing while nothing has failed', () => {
    const { container } = render(<ActionFailure error={null} />);
    expect(container).toBeEmptyDOMElement();
  });

  it('shows the daemon message without a code prefix, its hint and its request id', () => {
    render(<ActionFailure error={refusal()} />);

    const alert = screen.getByRole('alert');
    expect(alert).toBe(screen.getByTestId('action-error'));
    expect(alert).toHaveTextContent('the plan would strand 3 points');
    expect(alert).not.toHaveTextContent('[failed_precondition]');
    expect(screen.getByTestId('action-error-hint')).toHaveTextContent(
      'Use a plan of the same size.',
    );
    expect(screen.getByTestId('action-error-request-id')).toHaveTextContent('req-1');
  });

  it('shows the message alone when the daemon sent no details', () => {
    render(<ActionFailure error={new ConnectError('boom', Code.Internal)} />);

    expect(screen.getByRole('alert')).toHaveTextContent('boom');
    expect(screen.queryByTestId('action-error-hint')).not.toBeInTheDocument();
    expect(screen.queryByTestId('action-error-request-id')).not.toBeInTheDocument();
  });

  it('wraps the message in the caller phrase', () => {
    render(<ActionFailure error={refusal()} phrase={(message) => `Upload failed: ${message}`} />);

    expect(screen.getByRole('alert')).toHaveTextContent(
      'Upload failed: the plan would strand 3 points',
    );
  });

  it('uses the caller test id when one is given', () => {
    render(<ActionFailure error={refusal()} data-testid="upload-error" />);

    expect(screen.getByTestId('upload-error')).toHaveTextContent('the plan would strand');
    expect(screen.queryByTestId('action-error')).not.toBeInTheDocument();
  });

  it('words a failure with no response in the localised network message and hint', () => {
    render(<ActionFailure error={new TypeError('Failed to fetch')} />);

    expect(screen.getByRole('alert')).toHaveTextContent('Could not reach the Trellis daemon.');
    expect(screen.getByTestId('action-error-hint')).toHaveTextContent(
      'Check that trellisd is running and that this device can reach it, then retry.',
    );
    expect(screen.getByRole('alert')).not.toHaveTextContent('Failed to fetch');
  });

  it('wraps the network message in the phrase too', () => {
    render(
      <ActionFailure error={new TypeError('x')} phrase={(message) => `Not saved: ${message}`} />,
    );

    expect(screen.getByRole('alert')).toHaveTextContent(
      'Not saved: Could not reach the Trellis daemon.',
    );
  });

  it('does not show an unrecognised thrown value as text', () => {
    render(<ActionFailure error={new Error('[object Object]')} />);

    expect(screen.getByRole('alert')).toHaveTextContent('Something went wrong in the interface.');
    expect(screen.getByRole('alert')).not.toHaveTextContent('[object Object]');
  });

  it('offers a retry that calls back', () => {
    const onRetry = vi.fn();
    render(<ActionFailure error={refusal()} onRetry={onRetry} />);

    fireEvent.click(screen.getByTestId('action-error-retry'));

    expect(onRetry).toHaveBeenCalledTimes(1);
  });

  it('offers no retry unless one is given', () => {
    render(<ActionFailure error={refusal()} />);

    expect(screen.queryByTestId('action-error-retry')).not.toBeInTheDocument();
  });
});
