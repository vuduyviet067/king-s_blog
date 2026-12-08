import { locales, localePath, type Locale } from '@/i18n';

export interface Alternate {
  hreflang: Locale | 'x-default';
  href: string;
}

/**
 * hreflang alternates for a page that exists in every locale.
 * `path` is the locale-less path, e.g. '/' or '/blog'.
 * x-default points to `/`, which negotiates the language.
 */
export function buildAlternates(site: URL, path: string): Alternate[] {
  const alternates: Alternate[] = locales.map((locale) => ({
    hreflang: locale,
    href: new URL(localePath(locale, path), site).href,
  }));
  alternates.push({ hreflang: 'x-default', href: new URL('/', site).href });
  return alternates;
}

/** Canonical URL of a localized page. */
export function canonicalUrl(site: URL, locale: Locale, path: string): string {
  return new URL(localePath(locale, path), site).href;
}

const BOT_PATTERN =
  /bot|crawl|spider|slurp|bingpreview|facebookexternalhit|embedly|linkedin|whatsapp|telegram|discord|twitter|skype|lighthouse|headless/i;

/** Crawlers must not be redirected by language negotiation. */
export function isBot(userAgent: string | null | undefined): boolean {
  return !!userAgent && BOT_PATTERN.test(userAgent);
}
