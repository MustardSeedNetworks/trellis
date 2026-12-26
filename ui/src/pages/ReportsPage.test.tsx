/**
 * Reports exists because the engine reads five options the API hardcoded, so
 * the thing worth pinning is that the operator's choices actually reach the
 * request — a page full of controls that always sends the defaults would look
 * identical and be worthless.
 */
import { Code } from '@connectrpc/connect';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import type { ReactNode } from 'react';
import { MemoryRouter } from 'react-router';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import i18n from '@/i18n';
import { connectFailure } from '@/test/connectFailure';
import { ReportsPage } from './ReportsPage';

const listSurveys = vi.fn();
const generateReport = vi.fn();
const listCombinedMaps = vi.fn();

vi.mock('@/lib/client', () => ({
  surveyClient: {
    listSurveys: (req: unknown) => listSurveys(req),
    generateReport: (req: unknown) => generateReport(req),
    listCombinedMaps: (req: unknown) => listCombinedMaps(req),
  },
}));

const survey = {
  id: 'svy-1',
  name: 'Head office',
  status: 'completed',
  floorCount: 1,
  sampleCount: 42,
  hasFloorPlan: true,
};

/** The button stays disabled until the survey list arrives, so every test
    waits for it rather than clicking into a page that cannot act yet. */
async function readyButton(): Promise<HTMLElement> {
  const button = await screen.findByTestId('generate-report');
  await waitFor(() => expect(button).not.toBeDisabled());
  return button;
}

function renderPage(initialPath = '/reports') {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  function wrapper({ children }: { children: ReactNode }) {
    return (
      <QueryClientProvider client={client}>
        <MemoryRouter initialEntries={[initialPath]}>{children}</MemoryRouter>
      </QueryClientProvider>
    );
  }
  return render(<ReportsPage />, { wrapper });
}

beforeEach(() => {
  listSurveys.mockReset();
  generateReport.mockReset();
  listSurveys.mockResolvedValue({ surveys: [survey] });
  listCombinedMaps.mockResolvedValue({ maps: [{ id: 'map-1', name: 'Both cards' }] });
  generateReport.mockResolvedValue({ pdf: new Uint8Array([0x25, 0x50, 0x44, 0x46]) });
});

describe('ReportsPage', () => {
  it('sends the engine defaults when nothing is changed', async () => {
    renderPage();
    fireEvent.click(await readyButton());

    await waitFor(() => expect(generateReport).toHaveBeenCalled());
    expect(generateReport.mock.calls[0]?.[0]).toMatchObject({
      surveyId: 'svy-1',
      options: {
        includeExecutiveSummary: true,
        includeRecommendations: true,
        includeHeatmaps: true,
        includeRawData: false,
        /* The Coverage page's defaults, sent explicitly: a report judged at a
           threshold the operator never saw is the defect this control fixes. */
        metric: 'rssi',
        threshold: -75,
      },
    });
  });

  it('makes the report about a combined map', async () => {
    renderPage();
    await screen.findByRole('option', { name: 'Both cards · combined map' });
    fireEvent.change(screen.getByTestId('report-survey'), { target: { value: 'map:map-1' } });
    fireEvent.click(await readyButton());

    await waitFor(() => expect(generateReport).toHaveBeenCalled());
    expect(generateReport.mock.calls[0]?.[0]).toMatchObject({ combinedMapId: 'map-1' });
    expect(generateReport.mock.calls[0]?.[0]).not.toHaveProperty('surveyId');
  });

  it('names a map from an old link that is gone', async () => {
    renderPage('/reports?map=map-9');
    await screen.findByRole('option', { name: 'Both cards · combined map' });
    expect(screen.getByTestId('report-survey')).toHaveDisplayValue(
      'map-9 · not in the survey list',
    );
  });

  it('says that the maps did not load, and tries again', async () => {
    listCombinedMaps.mockRejectedValueOnce(new Error('database is locked'));
    renderPage('/reports?map=map-1');
    expect(await screen.findByTestId('maps-error')).toHaveTextContent(
      'The combined maps did not load',
    );
    expect(screen.getByTestId('report-survey')).toHaveDisplayValue('map-1');
    fireEvent.click(screen.getByRole('button', { name: 'Retry' }));
    await waitFor(() =>
      expect(screen.getByTestId('report-survey')).toHaveDisplayValue('Both cards · combined map'),
    );
    expect(screen.queryByTestId('maps-error')).toBeNull();
  });

  it('does not take surveys that did not load for none', async () => {
    listSurveys.mockRejectedValueOnce(new Error('database is locked'));
    renderPage();
    expect(await screen.findByTestId('surveys-error')).toBeInTheDocument();
    expect(screen.queryByText('No surveys')).toBeNull();
  });

  it('sends the metric and threshold the operator chose', async () => {
    renderPage();
    const button = await readyButton();

    fireEvent.click(screen.getByRole('radio', { name: 'SNR' }));
    /* SNR reads its own default, not the dBm one carried across. */
    expect(screen.getByTestId('report-threshold')).toHaveValue(20);
    expect(screen.getByTestId('report-threshold-unit')).toHaveTextContent('dB');
    fireEvent.change(screen.getByTestId('report-threshold'), { target: { value: '25' } });
    fireEvent.click(button);

    await waitFor(() => expect(generateReport).toHaveBeenCalled());
    expect(generateReport.mock.calls[0]?.[0].options).toMatchObject({
      metric: 'snr',
      threshold: 25,
    });
  });

  it('keeps each metric on its own threshold', async () => {
    renderPage();
    const button = await readyButton();

    fireEvent.change(screen.getByTestId('report-threshold'), { target: { value: '-60' } });
    fireEvent.click(screen.getByRole('radio', { name: 'SNR' }));
    fireEvent.click(screen.getByRole('radio', { name: 'RSSI' }));
    expect(screen.getByTestId('report-threshold')).toHaveValue(-60);
    expect(screen.getByRole('radio', { name: 'RSSI' })).toBeChecked();
    fireEvent.click(button);

    await waitFor(() => expect(generateReport).toHaveBeenCalled());
    expect(generateReport.mock.calls[0]?.[0].options).toMatchObject({
      metric: 'rssi',
      threshold: -60,
    });
  });

  it('ignores a threshold outside the range the analysis means anything over', async () => {
    renderPage();
    const button = await readyButton();

    fireEvent.change(screen.getByTestId('report-threshold'), { target: { value: '-20' } });
    fireEvent.click(button);

    await waitFor(() => expect(generateReport).toHaveBeenCalled());
    expect(generateReport.mock.calls[0]?.[0].options.threshold).toBe(-75);
  });

  it('sends a section the operator turned off as off', async () => {
    renderPage();
    const button = await readyButton();

    fireEvent.click(screen.getByLabelText(/Floor heatmaps/));
    fireEvent.click(button);

    await waitFor(() => expect(generateReport).toHaveBeenCalled());
    expect(generateReport.mock.calls[0]?.[0].options.includeHeatmaps).toBe(false);
  });

  it('sends the company name that goes on the cover', async () => {
    renderPage();
    const button = await readyButton();

    fireEvent.change(screen.getByLabelText(/Company name/), {
      target: { value: '  Mustard Seed Networks  ' },
    });
    fireEvent.click(button);

    await waitFor(() => expect(generateReport).toHaveBeenCalled());
    /* Trimmed: a cover page centred on trailing spaces looks like a bug. */
    expect(generateReport.mock.calls[0]?.[0].options.companyName).toBe('Mustard Seed Networks');
  });

  it('asks for the report in the language the product is set to', async () => {
    await i18n.changeLanguage('es');
    try {
      renderPage();
      fireEvent.click(await readyButton());

      await waitFor(() => expect(generateReport).toHaveBeenCalled());
      expect(generateReport.mock.calls[0]?.[0].language).toBe('es');
    } finally {
      await i18n.changeLanguage('en');
    }
  });

  it('reports a failed generation instead of silently doing nothing', async () => {
    generateReport.mockRejectedValue(
      connectFailure('no floor plan', Code.FailedPrecondition, {
        code: 'precondition',
        hint: 'Add a floor plan to the survey, then generate again.',
        requestId: 'req-report',
      }),
    );
    renderPage();
    fireEvent.click(await readyButton());

    const error = await screen.findByTestId('report-error');
    expect(error).toHaveTextContent('The report was not generated: no floor plan');
    expect(screen.getByTestId('action-error-hint')).toHaveTextContent(
      'Add a floor plan to the survey, then generate again.',
    );
    expect(screen.getByTestId('action-error-request-id')).toHaveTextContent('req-report');
  });

  it('reports on the survey the URL names', async () => {
    listSurveys.mockResolvedValue({ surveys: [survey, { ...survey, id: 'svy-2', name: 'Depot' }] });
    renderPage('/reports?survey=svy-2');
    fireEvent.click(await readyButton());

    await waitFor(() => expect(generateReport).toHaveBeenCalled());
    expect(generateReport.mock.calls[0]?.[0].surveyId).toBe('svy-2');
  });
});
