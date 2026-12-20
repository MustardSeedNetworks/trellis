import '@fontsource-variable/manrope';
import '@fontsource-variable/jetbrains-mono';
import { takeSetupCode } from '@mustardseednetworks/auth-ui/firstrun';
import { QueryClientProvider } from '@tanstack/react-query';
import { StrictMode } from 'react';
import { createRoot } from 'react-dom/client';
import { BrowserRouter } from 'react-router';
import { App } from '@/App';
import { ErrorBoundary } from '@/components/ErrorBoundary';
import { themeStore } from '@/hooks/useTheme';
import { createQueryClient } from '@/lib/queryClient';
import { AuthGate } from '@/ui/AuthGate';
// Side-effect import: initialises i18next before any component renders.
import '@/i18n';
import './index.css';

// Before the first paint, not in an effect: AuthGate's login screen renders
// above App, and an effect would flash the light palette on a dark desktop.
themeStore.applyStoredTheme();

const queryClient = createQueryClient();

// Once, before the first render: it clears the first-run link's #code=
// fragment from the address bar and history, so a second read finds nothing.
const setupCode = takeSetupCode(window.location, window.history);

const container = document.getElementById('root');
if (!container) {
  throw new Error('root element not found');
}

createRoot(container).render(
  <StrictMode>
    <ErrorBoundary>
      <QueryClientProvider client={queryClient}>
        <BrowserRouter>
          <AuthGate setupCode={setupCode}>
            <App />
          </AuthGate>
        </BrowserRouter>
      </QueryClientProvider>
    </ErrorBoundary>
  </StrictMode>,
);
