import { build } from 'esbuild';
import { mkdir, readFile, readdir, writeFile } from 'node:fs/promises';

await mkdir('dist', { recursive: true });
await build({ entryPoints: ['src/app.js'], bundle: true, minify: true, sourcemap: false,
  // Keep literal line breaks and trailing whitespace escaped in generated strings.
  supported: { 'template-literal': false },
  target: 'es2022', format: 'esm', outfile: 'dist/app.js', legalComments: 'external' });
const notices = [];
const pele = JSON.parse(await readFile('node_modules/pele/package.json', 'utf8'));
await build({ entryPoints: ['src/mermaid-check.js'], bundle: true, minify: true,
  supported: { 'template-literal': false }, target: 'es2022', format: 'iife',
  outfile: 'dist/mermaid-check.js', legalComments: 'external' });
await writeFile('dist/mermaid-version.txt', `Pele ${pele.version}`);
for (const name of ['pele', 'marked', 'dompurify', 'highlight.js']) {
  const directory = `node_modules/${name}`;
  const pkg = JSON.parse(await readFile(`${directory}/package.json`, 'utf8'));
  notices.push(`\n===== ${name} ${pkg.version} =====\n`);
  for (const file of (await readdir(directory)).filter(file => /^licen[cs]e/i.test(file))) {
    notices.push(await readFile(`${directory}/${file}`, 'utf8'));
  }
}
await writeFile('dist/licenses.txt', notices.join('\n'));
