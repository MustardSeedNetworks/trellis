import { type Code, ConnectError } from '@connectrpc/connect';

interface MsnError {
  /** The daemon's stable error code, as foundation's ApiError names it. */
  code: string;
  hint?: string;
  field?: string;
  requestId?: string;
}

/**
 * connectFailure is what a failed RPC rejects with: a ConnectError carrying the
 * daemon's Msn-Error header (percent-encoded JSON), so a test exercises the
 * same normalisation the app does.
 */
export function connectFailure(message: string, connectCode: Code, detail: MsnError): ConnectError {
  return new ConnectError(
    message,
    connectCode,
    new Headers({ 'Msn-Error': encodeURIComponent(JSON.stringify(detail)) }),
  );
}
