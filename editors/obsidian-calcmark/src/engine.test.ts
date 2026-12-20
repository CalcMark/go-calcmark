import { describe, it, expect, beforeAll } from 'vitest';
import { readFileSync } from 'node:fs';
import { gunzipSync } from 'node:zlib';
import { join } from 'node:path';
import { startEngine, type Engine } from './engine';

// The real CalcMark engine, compiled to WebAssembly by `npm run build:wasm`.

let engine: Engine;

beforeAll(async () => {
	const gz = readFileSync(join(__dirname, '..', 'build', 'calcmark.wasm.gz'));
	engine = await startEngine(new Uint8Array(gunzipSync(gz)));
}, 60_000);

describe('engine', () => {
	it('evaluates a note in one shared top-down scope', () => {
		const note = '---\ncalcmark:\n  globals:\n    months: 12\n---\n# Rent\n\n```cm\nrent = $1000\n```\n\nText.\n\n```cm\nyear = rent * @globals.months\n```\n';
		const { fences, error } = engine.fenceResults(note);
		expect(error).toBeUndefined();
		expect(fences).toHaveLength(2);
		expect(fences[0].line).toBe(8);
		expect(fences[1].lines[0].result).toBe('$12,000.00');
	});

	it('passes the locale through', () => {
		const { fences } = engine.fenceResults('```cm\nx = 1234.5\n```\n', { locale: 'de-DE' });
		expect(fences[0].lines[0].result).toBe('1.234,5');
	});
});
