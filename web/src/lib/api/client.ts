import { API_INTERNAL_URL } from 'astro:env/server';
import createClient from 'openapi-fetch';

import type { paths } from './schema';

/**
 * Typed API client generated from api/openapi.yaml.
 * Server-side only: it uses the internal URL of the Go API.
 * Regenerate types with `make gen` after changing the spec.
 */
export function createApiClient(baseUrl: string = API_INTERNAL_URL) {
  return createClient<paths>({ baseUrl });
}

export type ApiClient = ReturnType<typeof createApiClient>;
