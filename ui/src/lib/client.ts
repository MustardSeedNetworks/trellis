import { Code, ConnectError, createClient, type Interceptor } from '@connectrpc/connect';
import { createConnectTransport } from '@connectrpc/connect-web';
import { SessionUndecidedError } from '@mustardseednetworks/auth-ui/refresh';
import { CSRF_HEADER } from '@mustardseednetworks/auth-ui/session';
import { DaemonService } from '@/gen/trellis/daemon/v1/daemon_pb';
import { SurveyService } from '@/gen/trellis/survey/v1/survey_pb';
import { currentCsrfToken, withCurrentToken, withSession } from '@/lib/auth';

/**
 * resolveApiBaseUrl decides which host the UI talks to.
 *
 * trellisd embeds this bundle and serves it from the same listener as the API,
 * so the answer is normally "wherever this page came from". Baking an address
 * in at compile time instead breaks the moment the daemon moves — `TRELLIS_ADDR`
 * exists so it can — and is actively wrong over the network, where a loopback
 * address means the viewer's own machine rather than the server's.
 *
 * The override is for running Vite's dev server on 5173 against a daemon
 * somewhere else, which is the one case where same-origin is not what we want.
 */
export function resolveApiBaseUrl(override: string | undefined, origin: string): string {
  const configured = override?.trim();
  return configured ? configured : origin;
}

/**
 * A protected daemon checks a per-session CSRF token on every RPC, so the token
 * the session probe or the login handed back travels with each call. A daemon
 * on loopback registers no auth at all and there is no token to send, which is
 * why this adds the header only when one exists rather than always.
 *
 * An RPC refused as unauthenticated has outlived its fifteen-minute access
 * token, so it goes through withSession, which renews the session once and
 * sends it again with the new token. Sending it again is safe for a mutation
 * too: the daemon refuses before any handler runs. An RPC that carried the token
 * of a session another tab has since renewed is sent again with the current one.
 * Every RPC is unary; a stream could not be replayed.
 */
export const sessionInterceptor: Interceptor = (next) => async (req) => {
  const send = () => {
    withCsrfToken(req.header);
    return next(req);
  };
  if (req.stream) return send();
  try {
    return await withSession(
      () => withCurrentToken(send),
      (outcome) =>
        outcome.status === 'rejected' &&
        ConnectError.from(outcome.reason).code === Code.Unauthenticated,
    );
  } catch (err) {
    throw err instanceof SessionUndecidedError ? asRpcError(err) : err;
  }
};

/**
 * asRpcError keeps what the daemon said about the renewal. Connect replaces a
 * rejection that is not its own error with an unexplained one, so the fields
 * travel in the header the fleet's errors use.
 */
function asRpcError({ message, code, hint, requestId, retryAfter }: SessionUndecidedError) {
  return new ConnectError(message, Code.Unavailable, {
    'Msn-Error': encodeURIComponent(JSON.stringify({ code, hint, requestId, retryAfter })),
  });
}

function withCsrfToken(header: Headers): void {
  const token = currentCsrfToken();
  if (token) {
    header.set(CSRF_HEADER, token);
  } else {
    header.delete(CSRF_HEADER);
  }
}

const transport = createConnectTransport({
  baseUrl: resolveApiBaseUrl(import.meta.env.VITE_TRELLIS_API, window.location.origin),
  interceptors: [sessionInterceptor],
});

export const surveyClient = createClient(SurveyService, transport);
export const daemonClient = createClient(DaemonService, transport);
