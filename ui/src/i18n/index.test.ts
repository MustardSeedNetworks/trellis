import { afterEach, describe, expect, it } from 'vitest';
import i18n from '.';

afterEach(async () => {
  await i18n.changeLanguage('en');
});

describe('the document language', () => {
  it('is set at start-up and follows the language in use', async () => {
    expect(document.documentElement.lang).toBe('en');
    await i18n.changeLanguage('es');
    expect(document.documentElement.lang).toBe('es');
  });

  it('names the language the page fell back to, not the one asked for', async () => {
    await i18n.changeLanguage('es-MX');
    expect(document.documentElement.lang).toBe('es');
    await i18n.changeLanguage('fr');
    expect(document.documentElement.lang).toBe('en');
  });
});
