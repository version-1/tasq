// Run from docs/site after npm run build with node --test edit-links.test.mjs.
import assert from 'node:assert/strict';
import {existsSync, globSync, readFileSync} from 'node:fs';
import {join} from 'node:path';
import test from 'node:test';

const base = 'https://github.com/version-1/tasq/tree/develop/docs/site/';
const versions = existsSync('versions.json') ? JSON.parse(readFileSync('versions.json', 'utf8')) : [];

for (const version of ['', ...versions]) {
  const folder = version ? `version-${version}` : 'current';
  const english = version ? `versioned_docs/${folder}` : 'docs';
  for (const locale of ['', 'ja']) {
    const source = locale ? `i18n/ja/docusaurus-plugin-content-docs/${folder}` : english;
    const files = globSync('**/*.md', {cwd: english});
    assert.ok(files.includes('getting-started/install.md'));
    for (const file of files) {
      test(join(source, file), () => {
        const route = file === 'getting-started/overview.md' ? '' : file.slice(0, -3);
        const page = join('build', locale, version, route);
        const html = readFileSync(existsSync(`${page}.html`) ? `${page}.html` : join(page, 'index.html'), 'utf8');
        const link = html.match(/<a [^>]*class="theme-edit-this-page"[^>]*>/)?.[0];
        assert.ok(existsSync(join(source, file)));
        assert.equal(link?.match(/href="([^"]+)"/)?.[1], base + join(source, file));
      });
    }
  }
}
