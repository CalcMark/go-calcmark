// Packages the built plugin for a CalcMark release: the three files
// Obsidian installs, with manifest.json carrying the release's version, plus
// calcmark-obsidian.zip holding them in a calcmark/ folder, ready to drop
// into <vault>/.obsidian/plugins/.
//
//   node scripts/package.mjs v2.9.0   # writes dist/
import { execFileSync } from 'node:child_process';
import { copyFileSync, mkdirSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { pluginVersion, stampManifest } from './release-version.mjs';

const here = dirname(fileURLToPath(import.meta.url));
const root = join(here, '..');
const dist = join(root, 'dist');
const version = pluginVersion(process.argv[2] ?? '');

rmSync(dist, { recursive: true, force: true });
const folder = join(dist, 'calcmark');
mkdirSync(folder, { recursive: true });
copyFileSync(join(root, 'main.js'), join(folder, 'main.js'));
copyFileSync(join(root, 'styles.css'), join(folder, 'styles.css'));
writeFileSync(join(folder, 'manifest.json'), stampManifest(readFileSync(join(root, 'manifest.json'), 'utf8'), version));
execFileSync('zip', ['-r', '-q', join(dist, 'calcmark-obsidian.zip'), 'calcmark'], { cwd: dist, stdio: 'inherit' });
console.log(`dist/calcmark-obsidian.zip and dist/calcmark/ for version ${version}`);
