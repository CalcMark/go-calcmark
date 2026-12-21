import { describe, it, expect, beforeAll } from 'vitest';
import { readFileSync } from 'node:fs';
import { gunzipSync } from 'node:zlib';
import { join } from 'node:path';
import { startEngine, type Engine } from './engine';
import { LanguageClient, noteUri, type Diagnostic } from './language-client';

// The real language server, compiled into the plugin's WebAssembly engine.

let engine: Engine;
beforeAll(async () => {
	const gz = readFileSync(join(__dirname, '..', 'build', 'calcmark.wasm.gz'));
	engine = await startEngine(new Uint8Array(gunzipSync(gz)));
}, 60_000);

const NOTE = '---\ncalcmark:\n  globals:\n    rate: $20\n---\n# Pay\n\n```cm\nhours = 3\npay = hours * @globals.rate\n```\n';

describe('LanguageClient', () => {
	it('completes a name defined in an earlier line', () => {
		const client = new LanguageClient(engine, () => {});
		const uri = noteUri('Pay.md');
		client.sync(uri, NOTE.replace('pay = hours', 'pay = ho'));
		const labels = client.complete(uri, { line: 9, character: 8 }).map((i) => i.label);
		expect(labels).toContain('hours');
	});

	it('shows a value on hover', () => {
		const client = new LanguageClient(engine, () => {});
		const uri = noteUri('Hover.md');
		client.sync(uri, NOTE);
		expect(client.hover(uri, { line: 9, character: 1 })).toContain('$60');
	});

	it('gives the signature of the function being typed', () => {
		const client = new LanguageClient(engine, () => {});
		const uri = noteUri('Sig.md');
		client.sync(uri, '```cm\nx = sqrt(\n```\n');
		expect(client.signatureHelp(uri, { line: 1, character: 9 })?.signatures[0].label).toBe('sqrt(value)');
	});

	it('reports an error in a fence as a diagnostic', async () => {
		const got: Diagnostic[][] = [];
		const client = new LanguageClient(engine, (_uri, d) => got.push(d));
		const uri = noteUri('Bad.md');
		client.sync(uri, '```cm\na = nope + 1\n```\n');
		await expect.poll(() => got.flat().map((d) => d.message).join(' '), { timeout: 3000 }).toContain('nope');
		expect(got.flat()[0].range.start.line).toBe(1);
	});

	// The engine reports diagnostics while it handles a sync. A sync made from
	// inside a CodeMirror update must not have the listener update the editor
	// then: CodeMirror throws, and the engine stops for the session.
	it('delivers diagnostics after the sync that caused them has returned', async () => {
		let syncing = false;
		const during: boolean[] = [];
		const client = new LanguageClient(engine, () => during.push(syncing));
		const uri = noteUri('During.md');
		syncing = true;
		client.sync(uri, '```cm\na = nope + 1\n```\n');
		syncing = false;
		await expect.poll(() => during.length, { timeout: 3000 }).toBeGreaterThan(0);
		expect(during).not.toContain(true);
	});

	it('keeps answering after a diagnostics listener throws', async () => {
		let thrown = 0;
		const client = new LanguageClient(engine, () => {
			thrown++;
			throw new Error('Calls to EditorView.update are not allowed while an update is in progress');
		});
		const uri = noteUri('Throws.md');
		client.sync(uri, '```cm\nlunch = $12\nb = nope\n```\n');
		await expect.poll(() => thrown, { timeout: 3000 }).toBeGreaterThan(0);
		client.sync(uri, '```cm\nlunch = $12\nb = lu\n```\n');
		expect(client.complete(uri, { line: 2, character: 6 }).map((i) => i.label)).toContain('lunch');
	});
});
