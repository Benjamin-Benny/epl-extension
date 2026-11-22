import type { z } from 'zod/mini';
import { DATA_BASE_URL } from './config';

export type Result<T> = { ok: true; data: T } | { ok: false; error: string };

const TIMEOUT_MS = 5000;

/**
 * Fetches `${DATA_BASE_URL}/${path}` and validates it with `schema`. Never throws: network
 * errors, timeouts, bad statuses and invalid data all come back as `{ ok: false }`.
 */
export async function fetchJson<T>(
  path: string,
  schema: z.ZodMiniType<T>,
): Promise<Result<T>> {
  const controller = new AbortController();
  const timer = setTimeout(() => controller.abort(), TIMEOUT_MS);
  try {
    const res = await fetch(`${DATA_BASE_URL}/${path}`, {
      signal: controller.signal,
    });
    if (!res.ok) {
      return { ok: false, error: `${path}: HTTP ${res.status}` };
    }
    const parsed = schema.safeParse(await res.json());
    if (!parsed.success) {
      return {
        ok: false,
        error: `${path}: invalid data (${parsed.error.issues.length} issues)`,
      };
    }
    return { ok: true, data: parsed.data };
  } catch (err) {
    const reason = controller.signal.aborted ? 'timed out' : String(err);
    return { ok: false, error: `${path}: ${reason}` };
  } finally {
    clearTimeout(timer);
  }
}
