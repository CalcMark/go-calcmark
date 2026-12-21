import { describe, it, expect, beforeAll } from 'vitest';
import { readFileSync } from 'node:fs';
import { gunzipSync } from 'node:zlib';
import { join } from 'node:path';
import { startEngine, type Engine } from './engine';
import { checkGlobal, readSettings, writeSettings } from './settings';

// The settings panel edits a note's `calcmark:` frontmatter as a form
// instead of Obsidian's raw view of a nested property.

let engine: Engine;
beforeAll(async () => {
	const gz = readFileSync(join(__dirname, '..', 'build', 'calcmark.wasm.gz'));
	engine = await startEngine(new Uint8Array(gunzipSync(gz)));
}, 60_000);

describe('readSettings / writeSettings', () => {
	it('round-trips globals, rates and units under calcmark:', () => {
		const fm: Record<string, unknown> = {
			tags: ['travel'],
			calcmark: { globals: { rate: '$20', months: 12 }, exchange: { USD_EUR: 0.92 }, convert_to: 'si', mode: 'embedded' }
		};
		const s = readSettings(fm);
		expect(s.globals).toEqual([{ name: 'rate', value: '$20' }, { name: 'months', value: '12' }]);
		expect(s.exchange).toEqual([{ from: 'USD', to: 'EUR', rate: '0.92' }]);
		s.globals.push({ name: 'start', value: 'Jan 3, 2027' });
		writeSettings(fm, s);
		expect(fm).toEqual({
			tags: ['travel'],
			calcmark: { globals: { rate: '$20', months: 12, start: 'Jan 3, 2027' }, exchange: { USD_EUR: 0.92 }, convert_to: 'si', mode: 'embedded' }
		});
	});

	it('moves legacy top-level keys under calcmark: and drops emptied ones', () => {
		const fm: Record<string, unknown> = { title: 'x', globals: { a: 1 }, scale: 2 };
		const s = readSettings(fm);
		expect(s.scale).toBe('2');
		s.scale = '';
		writeSettings(fm, s);
		expect(fm).toEqual({ title: 'x', calcmark: { globals: { a: 1 } } });
	});

	it('leaves a setting it can not show as written', () => {
		const fm: Record<string, unknown> = { calcmark: { scale: { factor: 2, unit_categories: ['Length'] } } };
		const s = readSettings(fm);
		expect(s.keptAsWritten).toEqual(['scale']);
		writeSettings(fm, s);
		expect(fm).toEqual({ calcmark: { scale: { factor: 2, unit_categories: ['Length'] } } });
	});

	it('removes calcmark: when nothing is left in it', () => {
		const fm: Record<string, unknown> = { calcmark: { globals: { a: 1 } } };
		const s = readSettings(fm);
		s.globals = [];
		writeSettings(fm, s);
		expect(fm).toEqual({});
	});
});

describe('checkGlobal', () => {
	it('says what a value reads as', () => {
		expect(checkGlobal(engine, 'rate', '$20').reads).toBe('$20.00');
	});

	it('says why a value can not be read', () => {
		expect(checkGlobal(engine, 'start', '3rd of Jan').problem).toMatch(/^CalcMark can't read "3rd of Jan"/);
	});

	it('flags a name CalcMark can not use', () => {
		expect(checkGlobal(engine, 'hourly-rate', '$20').problem).toMatch(/letters, digits and _/);
	});
});
