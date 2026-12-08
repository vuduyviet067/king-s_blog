import { expect, request as playwrightRequest, test, type APIRequestContext } from '@playwright/test';

// `/` negotiates on Accept-Language only. A dedicated request context guarantees
// that no Accept-Language header is sent unless a test sets one explicitly.
let api: APIRequestContext;

test.beforeAll(async ({ baseURL }) => {
  api = await playwrightRequest.newContext({ baseURL: baseURL ?? '' });
});

test.afterAll(async () => {
  await api.dispose();
});

const get = (headers: Record<string, string> = {}) => api.get('/', { headers, maxRedirects: 0 });

test.describe('GET / language negotiation', () => {
  test('without Accept-Language serves the x-default page instead of redirecting', async () => {
    const res = await get();

    expect(res.status()).toBe(200);
    expect(res.headers()['vary']).toContain('Accept-Language');
    expect(res.headers()['location']).toBeUndefined();

    const html = await res.text();
    // hreflang alternates use the configured site URL; only the paths are asserted here.
    for (const [hreflang, path] of [
      ['vi', '/vi'],
      ['en', '/en'],
      ['x-default', '/'],
    ] as const) {
      expect(html).toMatch(new RegExp(`<link rel="alternate" hreflang="${hreflang}" href="[^"]*${path}"`));
    }
    expect(html).toContain('href="/vi"');
    expect(html).toContain('href="/en"');
  });

  test('a crawler User-Agent alone does not change the outcome', async () => {
    const withoutLang = await get({ 'User-Agent': 'Mozilla/5.0 (compatible; Googlebot/2.1)' });
    expect(withoutLang.status()).toBe(200);

    const withLang = await get({ 'User-Agent': 'Googlebot/2.1', 'Accept-Language': 'en' });
    expect(withLang.status()).toBe(302);
    expect(withLang.headers()['location']).toBe('/en');
  });

  for (const { header, location } of [
    { header: 'vi', location: '/vi' },
    { header: 'vi-VN,vi;q=0.9,en;q=0.8', location: '/vi' },
    { header: 'en-US,en;q=0.9', location: '/en' },
    { header: 'en;q=0.9, vi;q=0.8', location: '/en' },
    { header: 'en;q=0.3, vi;q=0.8', location: '/vi' },
    { header: 'fr-FR,en;q=0.5,vi;q=0.4', location: '/en' },
    { header: 'fr', location: '/en' }, // unsupported language: English
    { header: 'fr, de;q=0.9, ja;q=0.8', location: '/en' },
    { header: 'fr, vi;q=0.8', location: '/vi' }, // first supported language by q-value
    { header: 'vi;q=0, en;q=0.5', location: '/en' }, // q=0 means "not acceptable"
    { header: '*', location: '/en' },
  ]) {
    test(`Accept-Language "${header}" redirects 302 to ${location}`, async () => {
      const res = await get({ 'Accept-Language': header });

      expect(res.status()).toBe(302);
      expect(res.headers()['location']).toBe(location);
      expect(res.headers()['vary']).toContain('Accept-Language');
    });
  }
});
