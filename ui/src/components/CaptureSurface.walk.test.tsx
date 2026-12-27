/** Why a walk stopped or waits, in the page's language and with its next step. */
import { create, type MessageInitShape } from '@bufbuild/protobuf';
import spanish from '@locales/es/refusals.json';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { expect, it, vi } from 'vitest';
import type { CaptureStatus } from '@/gen/trellis/survey/v1/survey_pb';
import { CaptureStatusSchema } from '@/gen/trellis/survey/v1/survey_pb';
import i18n from '@/i18n';
import { CaptureSurface } from './CaptureSurface';

const startContinuousCapture = vi.fn();
const measureThroughput = vi.fn();

vi.mock('@/lib/client', () => ({
  surveyClient: {
    listSamples: async () => ({ samples: [] }),
    startContinuousCapture: (req: unknown) => startContinuousCapture(req),
    measureThroughput: (req: unknown) => measureThroughput(req),
  },
}));

const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });

function captureStatus(over: MessageInitShape<typeof CaptureStatusSchema> = {}) {
  return create(CaptureStatusSchema, { running: true, x: 100, y: 200, ...over });
}

function surface(capture?: CaptureStatus) {
  return (
    <QueryClientProvider client={client}>
      <CaptureSurface
        surveyId="svy-9"
        surveyName="Head office"
        walking
        capture={capture}
        throughputTarget="10.44.10.9"
      />
    </QueryClientProvider>
  );
}

function renderSurface(capture?: CaptureStatus) {
  return render(surface(capture));
}

it('says why a walk stopped instead of letting the points just cease', async () => {
  renderSurface(captureStatus({ running: false, lastError: { code: 'no_interface' } }));

  const status = await screen.findByTestId('capture-status');
  expect(status).toHaveTextContent('No Wi-Fi interface was found on this host.');
  expect(status).toHaveClass('text-status-error');
});

it('says it in the page language, with its values and the next step', async () => {
  await i18n.changeLanguage('es');
  try {
    const values = { path: '/data', command: 'ls -ld "/data"' };
    renderSurface(
      captureStatus({ running: false, lastError: { code: 'os_access_denied', values } }),
    );
    const status = await screen.findByTestId('capture-status');
    expect(status).toHaveTextContent(
      spanish.os_access_denied.message.replace('{{path}}', values.path),
    );
    expect(status).toHaveTextContent(
      spanish.os_access_denied.hint.replace('{{command}}', values.command),
    );
  } finally {
    await i18n.changeLanguage('en');
  }
});

it('says a running walk is waiting for its radio', async () => {
  renderSurface(captureStatus({ interruption: { code: 'no_interface' } }));

  const status = await screen.findByTestId('capture-status');
  expect(status).toHaveTextContent('waiting for the radio');
  expect(status).toHaveTextContent('No Wi-Fi interface was found on this host.');
  expect(status).toHaveClass('text-status-warning');
});

it('does not blame the radio for a walk that cannot store its readings', async () => {
  renderSurface(captureStatus({ notStored: true, interruption: { code: 'walk_fault' } }));

  const status = await screen.findByTestId('capture-status');
  expect(status).toHaveTextContent('cannot store its readings');
  expect(status).not.toHaveTextContent('radio');
});

it('replaces an earlier measurement with what a walk started after it says', async () => {
  measureThroughput.mockResolvedValue({ reading: { downloadMbps: 90, uploadMbps: 40 } });
  startContinuousCapture.mockResolvedValue({});
  const { rerender } = renderSurface();
  fireEvent.click(screen.getByTestId('measure-throughput'));
  expect(await screen.findByTestId('capture-status')).toHaveTextContent('90.0');

  fireEvent.click(screen.getByTestId('toggle-continuous'));
  await waitFor(() => expect(startContinuousCapture).toHaveBeenCalled());
  rerender(surface(captureStatus({ interruption: { code: 'no_interface' } })));
  expect(screen.getByTestId('capture-status')).toHaveTextContent('waiting for the radio');
});
