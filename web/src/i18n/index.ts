import en from './en.json';
import vi from './vi.json';

export const locales = ['vi', 'en'] as const;
export type Locale = (typeof locales)[number];
export const defaultLocale: Locale = 'vi';

export type MessageKey = keyof typeof vi;

// `satisfies` makes the build fail when en.json is missing a key present in vi.json.
const dictionaries = { vi, en } satisfies Record<Locale, Record<MessageKey, string>>;

export function isLocale(value: unknown): value is Locale {
  return typeof value === 'string' && (locales as readonly string[]).includes(value);
}

/** Translate a UI string. */
export function t(locale: Locale, key: MessageKey): string {
  return dictionaries[locale][key];
}

/** Returns a translator bound to one locale: `const tr = useTranslations('vi'); tr('nav.home')`. */
export function useTranslations(locale: Locale) {
  return (key: MessageKey) => t(locale, key);
}

/** Builds a locale-prefixed path: localePath('en', '/blog') -> '/en/blog'. */
export function localePath(locale: Locale, path = '/'): string {
  const clean = path === '/' ? '' : `/${path.replace(/^\/+|\/+$/g, '')}`;
  return `/${locale}${clean}`;
}

/** Splits '/en/blog/x' into { locale: 'en', path: '/blog/x' }. */
export function splitLocale(pathname: string): { locale: Locale | undefined; path: string } {
  const [, first = '', ...rest] = pathname.split('/');
  if (isLocale(first)) {
    return { locale: first, path: `/${rest.join('/')}` };
  }
  return { locale: undefined, path: pathname };
}

/** Locale for visitors whose Accept-Language names no supported language. */
export const fallbackLocale: Locale = 'en';

/**
 * Picks a locale from an Accept-Language header: languages are ranked by
 * q-value (ties keep header order, q=0 means "not acceptable"); the first
 * `vi*` or `en*` tag wins. Anything else falls back to English.
 */
export function pickLocale(acceptLanguage: string | null | undefined): Locale {
  if (!acceptLanguage) return fallbackLocale;

  const ranked = acceptLanguage
    .split(',')
    .map((part, index) => {
      const [tag = '', ...params] = part.split(';').map((p) => p.trim());
      const q = params.find((p) => /^q\s*=/i.test(p));
      const quality = q === undefined ? 1 : Number.parseFloat(q.slice(q.indexOf('=') + 1));
      return {
        lang: tag.toLowerCase().split('-')[0] ?? '',
        quality: Number.isFinite(quality) ? Math.min(Math.max(quality, 0), 1) : 0,
        index,
      };
    })
    .filter((entry) => entry.quality > 0)
    .sort((a, b) => b.quality - a.quality || a.index - b.index);

  for (const { lang } of ranked) {
    if (isLocale(lang)) return lang;
  }
  return fallbackLocale;
}
