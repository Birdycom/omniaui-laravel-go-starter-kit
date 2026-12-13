// Fails when a class from the pages is missing from the built CSS (the OmniaCSS plugin then misses a source,
// or the class name does not exist). Run after `npm run build`.
import fs from 'node:fs';
import path from 'node:path';

const read = (dir, extension) =>
    fs
        .readdirSync(dir, { recursive: true })
        .filter((file) => file.endsWith(extension))
        .map((file) => fs.readFileSync(path.join(dir, file), 'utf8'))
        .join('\n');

if (!fs.existsSync('public/build/assets')) {
    console.error('No build found: run npm run build first.');
    process.exit(1);
}

const css = read('public/build/assets', '.css');
const used = new Set(
    [...read('resources/js', '.tsx').matchAll(/className="([^"]+)"/g)].flatMap((match) => match[1].split(/\s+/)),
);
// Every full class name in the CSS: `.flex-col` does not prove that `.flex` exists.
const defined = new Set(
    [...css.matchAll(/\.((?:\\.|[a-zA-Z0-9_-])+)/g)].map((match) => match[1].replace(/\\(.)/g, '$1')),
);
// Hooks for scripts and tests, without CSS of their own.
const markers = new Set(['sr-only']);
const missing = [...used].filter((name) => name && !defined.has(name) && !markers.has(name));

if (missing.length > 0) {
    console.error(`Classes without CSS in the build: ${missing.join(', ')}`);
    process.exit(1);
}
console.log(`${used.size} classes checked.`);
