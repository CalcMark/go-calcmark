// Builds CalcMark's WebAssembly engine and gzips it into build/, where the
// bundle step and the tests read it, next to the wasm_exec.js of the same
// Go toolchain (the two must match).
import { execFileSync } from 'node:child_process';
import { copyFileSync, existsSync, mkdirSync, readFileSync, writeFileSync } from 'node:fs';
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

const goroot = execFileSync('go', ['env', 'GOROOT'], { cwd: repo }).toString().trim();
const support = [join(goroot, 'lib', 'wasm', 'wasm_exec.js'), join(goroot, 'misc', 'wasm', 'wasm_exec.js')];
const wasmExec = support.find((p) => existsSync(p));
if (!wasmExec) throw new Error(`wasm_exec.js not found under ${goroot}`);
copyFileSync(wasmExec, join(out, 'wasm_exec.js'));
