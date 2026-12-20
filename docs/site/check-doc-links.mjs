import {readFileSync, readdirSync} from 'node:fs';
import {load} from 'cheerio';

const versions = ['current', ...JSON.parse(readFileSync('versions.json', 'utf8'))];
const pages = new Map();
const errors = [];
const route = url => url.pathname.replace(/\/$/, '');

for (const file of readdirSync('build', {recursive: true})) {
  if (!file.endsWith('index.html')) continue;
  const $ = load(readFileSync(`build/${file}`, 'utf8'));
  if (!$('html.docs-doc-page').length) continue;

  const url = new URL($('link[rel="canonical"]').attr('href'));
  const language = $('html').attr('lang');
  const version = $('html').attr('class').match(/\bdocs-version-(\S+)/)?.[1];
  const body = $('article .theme-doc-markdown');
  if (!body.length || !versions.includes(version)) {
    throw new Error(`Missing document content or version in ${file}`);
  }
  const ids = new Set($('[id]').map((_, element) => element.attribs.id).get());
  const links = body.find('a[href]').map((_, element) => element.attribs.href).get();
  pages.set(route(url), {url, language, version, ids, links});
}

for (const version of versions) {
  for (const language of ['en', 'ja']) {
    const count = [...pages.values()].filter(p => p.language === language && p.version === version).length;
    console.log(`${language} ${version}: ${count} pages`);
    if (!count) errors.push(`No documents for ${language} ${version}`);
  }
}

let checked = 0;
for (const page of pages.values()) {
  for (const href of page.links) {
    const url = new URL(href, page.url);
    if (url.origin !== page.url.origin) continue;
    const target = pages.get(route(url));
    if (!target) continue; // Blog posts and static assets are outside the docs.
    checked++;
    const link = `${page.url.pathname} -> ${href}`;
    if (page.language !== target.language || page.version !== target.version) {
      errors.push(`Changed language or version: ${link}`);
    }
    if (url.hash && !target.ids.has(decodeURIComponent(url.hash.slice(1)))) {
      errors.push(`Missing fragment: ${link}`);
    }
  }
}

console.log(`Checked ${checked} links across ${pages.size} documents`);
if (errors.length) {
  console.error(errors.join('\n'));
  process.exitCode = 1;
}
