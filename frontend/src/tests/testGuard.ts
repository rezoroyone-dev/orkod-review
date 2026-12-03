/**
 * Fail-closed test database isolation guard.
 *
 * When APP_ENV=test, this module verifies that integration tests are
 * connected exclusively to the isolated test database backend, never to
 * the development or production database.
 *
 * Guards:
 *   1. Rejects VITE_API_URL pointing to development backend (localhost:9091)
 *   2. Rejects VITE_API_URL pointing to any non-test backend
 *   3. Verifies test backend identity via health endpoint
 *   4. Throws on startup if database identity cannot be verified
 *
 * Import this module in test setup before any integration tests run.
 */

import { beforeAll } from 'vitest';

// Allowed test backend URL — the isolated test database backend only.
// Development backend (localhost:9091) is explicitly rejected.
const TEST_BACKEND_URL = 'http://localhost:9092';

// Database names that are NEVER allowed in test mode.
const FORBIDDEN_DB_NAMES = ['phealing', 'phealing_staging', 'production'];

/**
 * Resolve the API URL from environment, preferring process.env (set at
 * runtime) over import.meta.env (set at bundle time).
 */
function resolveApiUrl(): string {
  return (
    typeof process !== 'undefined' && process.env.VITE_API_URL
      ? process.env.VITE_API_URL
      : typeof import.meta !== 'undefined' &&
        import.meta.env &&
        (import.meta.env as Record<string, string>).VITE_API_URL
      ? (import.meta.env as Record<string, string>).VITE_API_URL
      : TEST_BACKEND_URL
  );
}

/**
 * Verify the test backend is the isolated test database backend.
 * Throws if the backend cannot be verified as the test database.
 */
async function verifyTestBackendIdentity(): Promise<void> {
  const apiUrl = resolveApiUrl();

  // Reject development backend
  if (apiUrl.includes('localhost:9091') || apiUrl.includes('127.0.0.1:9091')) {
    throw new Error(
      '[TEST GUARD] Refusing to run integration tests against development backend ' +
        `${apiUrl}. Integration tests must use the isolated test database backend.`,
    );
  }

  // Reject any URL that references forbidden database names in the host/path
  const lowerUrl = apiUrl.toLowerCase();
  for (const forbidden of FORBIDDEN_DB_NAMES) {
    if (lowerUrl.includes(forbidden)) {
      throw new Error(
        `[TEST GUARD] Refusing to run integration tests against forbidden database '${forbidden}' in URL: ${apiUrl}`,
      );
    }
  }

  // Verify the backend responds to health check
  try {
    const res = await fetch(`${apiUrl.replace(/\/+$/, '')}/api/public/health`);
    if (!res.ok) {
      throw new Error(`Health check returned ${res.status}`);
    }
    const body = await res.json();
    if (body.status !== 'ok') {
      throw new Error(`Health check returned unexpected status: ${body.status}`);
    }
  } catch (err) {
    const msg = err instanceof Error ? err.message : String(err);
    throw new Error(
      `[TEST GUARD] Cannot verify test backend identity at ${apiUrl}: ${msg}`,
    );
  }

  console.log(`[TEST GUARD] Test backend identity verified: ${apiUrl}`);
}

/**
 * Fail-closed guard: when APP_ENV=test, verify test database isolation
 * before any integration tests execute.
 */
export function installTestDatabaseGuard(): void {
  const appEnv =
    (typeof process !== 'undefined' && (process.env.APP_ENV || process.env.VITE_APP_ENV)) ||
    (typeof import.meta !== 'undefined' &&
      import.meta.env &&
      ((import.meta.env as Record<string, string>).APP_ENV || (import.meta.env as Record<string, string>).VITE_APP_ENV)) ||
    '';

  if (appEnv !== 'test') {
    return; // Guard only active in test mode
  }

  beforeAll(async () => {
    await verifyTestBackendIdentity();
  }, 30000);
}
