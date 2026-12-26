/**
 * SurveysPage, SurveyList and SurveyDetail were each at 0% coverage while the
 * package reported 71.97% overall. They are the only route into everything
 * else the product does with a survey.
 *
 * The state this page exists to distinguish is the one worth pinning: a failed
 * load and an empty list both render zero surveys, and the page is written to
 * say which. A test that only counted rows could not tell them apart either.
 */
import { Code } from '@connectrpc/connect';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import type { ReactNode } from 'react';
import { MemoryRouter } from 'react-router';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { connectFailure } from '@/test/connectFailure';
import { SurveysPage } from './SurveysPage';

const listSurveys = vi.fn();
const generateReport = vi.fn();
const createSurvey = vi.fn();
const startSurvey = vi.fn();
const capturePoint = vi.fn();
const listSamples = vi.fn();

vi.mock('@/lib/client', () => ({
  surveyClient: {
    listSurveys: (req: unknown) => listSurveys(req),
    generateReport: (req: unknown) => generateReport(req),
    createSurvey: (req: unknown) => createSurvey(req),
    startSurvey: (req: unknown) => startSurvey(req),
    capturePoint: (req: unknown) => capturePoint(req),
    listSamples: (req: unknown) => listSamples(req),
  },
}));

const office = {
  id: 'svy-1',
  name: 'Head office',
  status: 'completed',
  floorCount: 2,
  sampleCount: 87,
  hasFloorPlan: true,
  iperfServer: '',
};

const temporary = {
  id: 'svy-2',
  name: 'Temporary site',
  status: 'importing',
  floorCount: 1,
  sampleCount: 5,
  hasFloorPlan: false,
  iperfServer: '',
};

function renderPage() {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  function wrapper({ children }: { children: ReactNode }) {
    return (
      <QueryClientProvider client={client}>
        <MemoryRouter initialEntries={['/surveys']}>{children}</MemoryRouter>
      </QueryClientProvider>
    );
  }
  return render(<SurveysPage />, { wrapper });
}

/** A survey opens by clicking its row, as a pointer or a keyboard would. */
function openSurvey(name: RegExp) {
  fireEvent.click(screen.getByRole('row', { name }));
}

beforeEach(() => {
  listSurveys.mockReset();
  generateReport.mockReset();
  createSurvey.mockReset();
  startSurvey.mockReset();
  capturePoint.mockReset();
  listSamples.mockReset();
  listSamples.mockResolvedValue({ samples: [] });
});

describe('SurveysPage', () => {
  it('names each survey and summarises it with real counts', async () => {
    listSurveys.mockResolvedValue({ surveys: [office, temporary] });
    renderPage();

    expect(await screen.findByText('Head office')).toBeInTheDocument();
    expect(screen.getByText('Temporary site')).toBeInTheDocument();

    // One row per survey, each carrying its own counts. A lifecycle state is
    // named in the operator's language; a state the service invents is shown
    // as sent.
    const officeRow = screen.getByRole('row', { name: /Head office/ });
    expect(within(officeRow).getByText('Completed')).toBeInTheDocument();
    expect(within(officeRow).getByText('2')).toBeInTheDocument();
    expect(within(officeRow).getByText('87')).toBeInTheDocument();
    const temporaryRow = screen.getByRole('row', { name: /Temporary site/ });
    expect(within(temporaryRow).getByText('importing')).toBeInTheDocument();
    expect(within(temporaryRow).getByText('5')).toBeInTheDocument();
  });

  it('distinguishes an empty list from a failed load', async () => {
    listSurveys.mockResolvedValue({ surveys: [] });
    const { unmount } = renderPage();

    expect(await screen.findByText('No surveys captured yet')).toBeInTheDocument();
    expect(
      screen.getByText(
        'Create a survey to walk a floor, or import an AirMapper or AirMagnet capture to analyse one.',
      ),
    ).toBeInTheDocument();
    // No data is not a verdict: the empty list is a neutral empty state, never
    // the green "All clear" the status band used to print over it.
    expect(screen.getByTestId('empty-state')).toBeInTheDocument();
    expect(screen.queryByText(/all clear/i)).not.toBeInTheDocument();
    expect(screen.queryByTestId('verdict')).not.toBeInTheDocument();
    expect(screen.queryByText('Survey data is not arriving')).not.toBeInTheDocument();
    unmount();

    listSurveys.mockRejectedValue(
      connectFailure('survey service unreachable', Code.Unavailable, {
        code: 'unavailable',
        hint: 'Start the survey service.',
        requestId: 'req-list',
      }),
    );
    renderPage();

    // The failure has to name itself, not render as an empty list.
    const error = await screen.findByTestId('surveys-error');
    expect(error).toHaveTextContent(
      'The survey service did not answer: survey service unreachable',
    );
    expect(screen.getByTestId('action-error-hint')).toHaveTextContent('Start the survey service.');
    expect(screen.getByTestId('action-error-request-id')).toHaveTextContent('req-list');
    expect(screen.getByTestId('action-error-retry')).toBeInTheDocument();
    expect(screen.queryByText('No surveys captured yet')).not.toBeInTheDocument();
  });

  it('opens no detail until a survey is chosen, then shows its facts', async () => {
    listSurveys.mockResolvedValue({ surveys: [office] });
    renderPage();

    await screen.findByText('Head office');
    expect(screen.queryByTestId('survey-detail')).not.toBeInTheDocument();

    openSurvey(/Head office/);

    // The detail's facts come from the selected survey, so they are asserted
    // by value -- a card that rendered the wrong survey's numbers would still
    // be "a card that rendered".
    const detail = screen.getByTestId('survey-detail');
    expect(within(detail).getByText('87')).toBeInTheDocument();
    expect(within(detail).getByText('Completed')).toBeInTheDocument();
    expect(within(detail).getByText('Present')).toBeInTheDocument();
  });

  it('renders the facts of the survey that was clicked, not the first one', async () => {
    listSurveys.mockResolvedValue({ surveys: [office, temporary] });
    renderPage();

    await screen.findByText('Temporary site');
    openSurvey(/Temporary site/);

    const detail = screen.getByTestId('survey-detail');
    expect(within(detail).getByText('5')).toBeInTheDocument();
    expect(within(detail).getByText('importing')).toBeInTheDocument();
    expect(within(detail).getByText('None')).toBeInTheDocument();
    expect(within(detail).queryByText('87')).not.toBeInTheDocument();
  });

  it('offers a coverage link for the selected survey', async () => {
    listSurveys.mockResolvedValue({ surveys: [office] });
    renderPage();

    await screen.findByText('Head office');
    openSurvey(/Head office/);

    // The link names the survey. A bare /coverage falls back to whichever
    // survey the list happens to put first, which is not the one just chosen.
    expect(screen.getByRole('link', { name: 'Plot coverage' })).toHaveAttribute(
      'href',
      '/coverage?survey=svy-1',
    );
  });
});

describe('SurveysPage report download', () => {
  it('requests the report for the selected survey and hands the browser the PDF', async () => {
    listSurveys.mockResolvedValue({ surveys: [office, temporary] });
    generateReport.mockResolvedValue({ pdf: new Uint8Array([0x25, 0x50, 0x44, 0x46]) });

    // The download is a transient anchor, so the effect is only observable by
    // intercepting the click. Asserting the request alone would pass for a
    // page that fetched the PDF and dropped it.
    const clicks: Array<{ href: string; download: string }> = [];
    const clickSpy = vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(function (
      this: HTMLAnchorElement,
    ) {
      clicks.push({ href: this.href, download: this.download });
    });

    try {
      renderPage();
      await screen.findByText('Temporary site');
      openSurvey(/Temporary site/);
      fireEvent.click(screen.getByRole('button', { name: 'Download PDF report' }));

      await waitFor(() => expect(clicks).toHaveLength(1));
      expect(generateReport).toHaveBeenCalledTimes(1);
      expect(generateReport).toHaveBeenCalledWith({ surveyId: 'svy-2', language: 'en' });
      expect(clicks[0]?.href).toMatch(/^data:application\/pdf/);
      expect(clicks[0]?.download).toMatch(/temporary-site/i);
    } finally {
      clickSpy.mockRestore();
    }
  });

  it('reports a failed report and downloads nothing', async () => {
    listSurveys.mockResolvedValue({ surveys: [office] });
    generateReport.mockRejectedValue(
      connectFailure('renderer out of memory', Code.Internal, {
        code: 'internal',
        hint: 'Try again, or report it with the request ID.',
        requestId: 'req-pdf',
      }),
    );

    const clickSpy = vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {});

    try {
      renderPage();
      await screen.findByText('Head office');
      openSurvey(/Head office/);
      fireEvent.click(screen.getByRole('button', { name: 'Download PDF report' }));

      expect(await screen.findByTestId('report-error')).toHaveTextContent(
        'Failed to generate report: renderer out of memory',
      );
      expect(screen.getByTestId('action-error-request-id')).toHaveTextContent('req-pdf');
      expect(clickSpy).not.toHaveBeenCalled();
    } finally {
      clickSpy.mockRestore();
    }
  });
});

describe('SurveyList empty state', () => {
  it('says the list is empty rather than rendering nothing', async () => {
    listSurveys.mockResolvedValue({ surveys: [] });
    renderPage();

    expect(await screen.findByText('No surveys captured yet')).toBeInTheDocument();
    expect(screen.getByTestId('empty-state')).toBeInTheDocument();
  });
});

describe('SurveysPage walk', () => {
  const fresh = {
    id: 'svy-3',
    name: 'Lab walk',
    status: 'created',
    floorCount: 1,
    sampleCount: 0,
    hasFloorPlan: false,
    iperfServer: '',
  };

  it('creates a survey and selects it, so the walk can start from where it was made', async () => {
    listSurveys.mockResolvedValueOnce({ surveys: [office] });
    listSurveys.mockResolvedValue({ surveys: [office, fresh] });
    createSurvey.mockResolvedValue({ survey: fresh });
    renderPage();
    await screen.findByText('Head office');

    fireEvent.change(screen.getByTestId('new-survey-name'), { target: { value: '  Lab walk ' } });
    fireEvent.change(screen.getByTestId('new-survey-interface'), { target: { value: 'wlan0' } });
    fireEvent.click(screen.getByTestId('create-survey'));

    await waitFor(() =>
      expect(createSurvey).toHaveBeenCalledWith({ name: 'Lab walk', interface: 'wlan0' }),
    );
    // Selected: the detail pane shows the new survey's state, and offers Start.
    expect(await screen.findByTestId('survey-start')).toBeInTheDocument();
    expect(within(screen.getByTestId('survey-detail')).getByText('Created')).toBeInTheDocument();
  });

  // trellis#739: a create that lands while the first list is still in flight.
  // That list predates the survey, so the page has to ask again rather than
  // settle for it.
  it('selects a survey created before the first list arrives', async () => {
    let releaseFirstList: (reply: { surveys: (typeof office)[] }) => void = () => {};
    listSurveys.mockReturnValueOnce(
      new Promise((resolve) => {
        releaseFirstList = resolve;
      }),
    );
    listSurveys.mockResolvedValue({ surveys: [office, fresh] });
    createSurvey.mockResolvedValue({ survey: fresh });
    renderPage();

    fireEvent.change(screen.getByTestId('new-survey-name'), { target: { value: 'Lab walk' } });
    fireEvent.click(screen.getByTestId('create-survey'));
    await waitFor(() => expect(createSurvey).toHaveBeenCalled());
    releaseFirstList({ surveys: [office] });

    expect(await screen.findByTestId('survey-start')).toBeInTheDocument();
    expect(listSurveys).toHaveBeenCalledTimes(2);
  });

  it('accepts points only while the survey is walking', async () => {
    listSurveys.mockResolvedValue({ surveys: [office, { ...fresh, status: 'in_progress' }] });
    renderPage();

    await screen.findByText('Head office');
    openSurvey(/Head office/);
    // A completed survey still shows its stored points, as a picture.
    expect(screen.getByTestId('capture-surface')).toBeDisabled();

    openSurvey(/Lab walk/);
    expect(screen.getByTestId('capture-surface')).toBeEnabled();
    expect(within(screen.getByTestId('survey-detail')).getByText('Walking')).toBeInTheDocument();
  });
});
