/**
 * i18n configuration.
 *
 * Trellis shipped without i18n and was retrofitted at 22 files, deliberately
 * early: seed's retrofit cost 407 fallback removals, and the price only rises
 * with the string count. The gate blocks from day one here — no `--ratchet`,
 * no baseline file — so this repo never accumulates the debt the others paid
 * down.
 *
 * Locales live beside the Go package that embeds them, so the backend and the
 * bundle read the same files rather than two copies that drift.
 */
import enCommon from '@locales/en/common.json';
import enPages from '@locales/en/pages.json';
import enRefusals from '@locales/en/refusals.json';
import esCommon from '@locales/es/common.json';
import esPages from '@locales/es/pages.json';
import esRefusals from '@locales/es/refusals.json';
import i18n from 'i18next';
import LanguageDetector from 'i18next-browser-languagedetector';
import { initReactI18next } from 'react-i18next';

export const languages = [
  { code: 'en', label: 'English', nativeLabel: 'English' },
  { code: 'es', label: 'Spanish', nativeLabel: 'Español' },
] as const;

export type LanguageCode = (typeof languages)[number]['code'];

export const namespaces = ['common', 'pages', 'refusals'] as const;

export type Namespace = (typeof namespaces)[number];

export const defaultNs: Namespace = 'common';

const resources = {
  en: { common: enCommon, pages: enPages, refusals: enRefusals },
  es: { common: esCommon, pages: esPages, refusals: esRefusals },
};

i18n
  .use(LanguageDetector)
  .use(initReactI18next)
  .init({
    resources,
    fallbackLng: 'en',
    defaultNS: defaultNs,
    ns: namespaces,
    detection: {
      order: ['localStorage', 'navigator', 'htmlTag'],
      caches: ['localStorage'],
      lookupLocalStorage: 'language',
    },
    interpolation: {
      // React escapes values already.
      escapeValue: false,
    },
    // DEV is true under Vitest too, so this printed 36 lines of i18next
    // initialisation into every test run -- persistent known-noise is exactly
    // what makes a new warning invisible. Dev server keeps the debug output;
    // the test run does not.
    debug: import.meta.env.DEV && import.meta.env.MODE !== 'test',
  });

/**
 * A screen reader picks its voice from the document's language (WCAG 3.1.1).
 * It follows the resolved language, the one the page is shown in: a browser
 * set to French reads this page in English.
 */
function syncDocumentLanguage() {
  document.documentElement.lang = i18n.resolvedLanguage ?? 'en';
}

i18n.on('languageChanged', syncDocumentLanguage);
syncDocumentLanguage();

export default i18n;
