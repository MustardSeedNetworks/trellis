/**
 * themeContract.test.ts — every semantic class the markup uses is defined.
 *
 * PageHeader once arrived using nine semantic classes while trellis defined
 * one, so eight resolved to nothing and every page header rendered with no
 * gaps and default type. The class names were spelled right and correct in
 * the repo they came from, so only checking use against definition catches
 * it. Definitions come from this tree's CSS and the ui-shared package theme
 * that index.css imports.
 *
 * Deliberately narrow: only the role-named scale (`gap-default`, not
 * Tailwind's `gap-3`), because a false positive is how a gate gets ignored.
 */
import { readdirSync, readFileSync } from 'node:fs';
import { createRequire } from 'node:module';
import { dirname, join, relative, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';
import { describe, expect, it } from 'vitest';

const src = resolve(dirname(fileURLToPath(import.meta.url)), '..');
const shared = ['theme.css', 'scale.css'].map((f) =>
  createRequire(import.meta.url).resolve(`@mustardseednetworks/ui-shared/${f}`),
);

const SEMANTIC = new RegExp(
  '^(?:gap|mb|mt|ml|pt|px|py|p|space-y)-' +
    '(?:tight|compact|default|comfortable|spacious|heading|content|section|inline|cell|xs|sm|lg|xl)$' +
    '|^(?:heading-[1-4]|body-small|body-large|kicker|kicker-accent|figure|panel|panel-hover' +
    '|target|stack|stack-xs|stack-sm|stack-lg|stack-xl|pad|pad-xs|pad-sm|pad-lg|pad-xl' +
    '|flex-between|flex-center)$',
);
const CLASS_DEF = /^\s*\.([a-z0-9-]+)\s*\{/gm;
const CLASS_USE = /className=(?:"([^"]*)"|\{`([^`]*)`\})/g;

function files(ext: string): string[] {
  return readdirSync(src, { recursive: true, encoding: 'utf8' })
    .filter((f) => f.endsWith(ext) && !f.split('/').includes('gen'))
    .map((f) => join(src, f));
}

function definedClasses(): Set<string> {
  const css = [...files('.css'), ...shared].map((f) => readFileSync(f, 'utf8')).join('\n');
  return new Set(Array.from(css.matchAll(CLASS_DEF)).flatMap((m) => m.slice(1)));
}

function usedClasses(): Map<string, string[]> {
  const used = new Map<string, string[]>();
  for (const file of files('.tsx')) {
    for (const m of readFileSync(file, 'utf8').matchAll(CLASS_USE)) {
      for (const raw of `${m[1] ?? ''} ${m[2] ?? ''}`.split(/\s+/)) {
        const token = raw.replace(/^[`${}]+|[`${}]+$/g, '');
        if (SEMANTIC.test(token)) {
          used.set(token, [...(used.get(token) ?? []), relative(src, file)]);
        }
      }
    }
  }
  return used;
}

describe('theme contract', () => {
  const used = usedClasses();

  it('finds semantic classes in the markup', () => {
    expect(used.size).toBeGreaterThan(0);
  });

  it('defines every semantic class the markup uses', () => {
    const defined = definedClasses();
    const missing = [...used]
      .filter(([name]) => !defined.has(name))
      .map(([name, where]) => `.${name} (${[...new Set(where)].slice(0, 3).join(', ')})`);
    expect(missing).toEqual([]);
  });
});
