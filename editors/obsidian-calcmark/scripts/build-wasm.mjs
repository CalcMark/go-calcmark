// Builds CalcMark's WebAssembly engine and gzips it into build/, where the
// bundle step and the tests read it.
import { execFileSync } from 'node:child_process';
import { mkdirSync, readFileSync, writeFileSync } from 'node:fs';
import { gzipSync } from 'node:zlib';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';

const here = dirname(fileURLToPath(import.meta.url));
const repo = join(here, '..', '..', '..');
const out = join(here, '..', 'build');
mkdirSync(out, { recursive: true });
execFileSync('go', ['build', '-ldflags=-s -w', '-o', join(out, 'calcmark.wasm'), './cmd/calcmark-wasm'], {
	cwd: repo,
	env: { ...process.env, GOOS: 'js', GOARCH: 'wasm' },
	stdio: 'inherit'
});
writeFileSync(join(out, 'calcmark.wasm.gz'), gzipSync(readFileSync(join(out, 'calcmark.wasm')), { level: 9 }));
