import { describe, it, expect } from 'vitest';
import CalcMarkPlugin from './main';
import { SAMPLE } from './settings-tab';
import { files, type Plugin as FakePlugin } from './test/obsidian-fake';

// spec: embedded and freeform modes — in Obsidian each fence shows results
// from the whole note, evaluated top to bottom; nothing is written to it.

const NOTE = '# Trip\n\n```cm\nhotel = $180\nstay = hotel * 4\n```\n\nSome prose.\n\n```calcmark\ntotal = stay + $100\n```\n';

const PATH = 'Trip.md';

async function render(plugin: CalcMarkPlugin, language: string, source: string, lineStart: number | null, note = NOTE) {
	const el = document.createElement('div');
	document.body.appendChild(el);
	const processor = (plugin as unknown as FakePlugin).processors.get(language)!;
	await processor(source, el, {
		sourcePath: PATH,
		getSectionInfo: () => (lineStart === null ? null : { text: note, lineStart, lineEnd: lineStart + 3 })
	});
	return el;
}

const values = (el: HTMLElement) => [...el.querySelectorAll('.calcmark-value')].map((e) => e.textContent);
const fake = (plugin: CalcMarkPlugin) => plugin as unknown as FakePlugin;
const settle = () => new Promise((r) => setTimeout(r, 600));

describe('CalcMark plugin', () => {
	it('shows a later fence using names from an earlier one', async () => {
		const plugin = new CalcMarkPlugin({} as never, {} as never);
		await plugin.onload();
		const first = await render(plugin, 'cm', 'hotel = $180\nstay = hotel * 4', 2);
		expect([...first.querySelectorAll('.calcmark-value')].map((e) => e.textContent)).toEqual([
			'$180.00',
			'$720.00'
		]);
		const second = await render(plugin, 'calcmark', 'total = stay + $100', 9);
		expect(second.querySelector('.calcmark-value')?.textContent).toBe('$820.00');
	}, 60_000);

	it('evaluates a fence on its own when the note is not available', async () => {
		const plugin = new CalcMarkPlugin({} as never, {} as never);
		await plugin.onload();
		const el = await render(plugin, 'cm', 'a = 2 * 3', null);
		expect(el.querySelector('.calcmark-value')?.textContent).toBe('6');
	}, 60_000);

	// Obsidian re-renders only the block that changed, so a later fence on
	// screen has to be redrawn by the plugin when an earlier one changes.
	it('updates a later fence when an earlier fence is edited in the editor', async () => {
		const plugin = new CalcMarkPlugin({} as never, {} as never);
		await plugin.onload();
		await render(plugin, 'cm', 'hotel = $180\nstay = hotel * 4', 2);
		const second = await render(plugin, 'calcmark', 'total = stay + $100', 9);
		expect(values(second)).toEqual(['$820.00']);

		// The edit also adds a line, so the second fence moves down one line.
		const edited = NOTE.replace('# Trip\n', '# Trip\nA new line.\n').replace('hotel = $180', 'hotel = $100');
		await fake(plugin).app.workspace.trigger('editor-change', { getValue: () => edited }, { file: { path: PATH } });
		await settle();
		expect(values(second)).toEqual(['$500.00']);
	}, 60_000);

	it('updates fences when the note changes on disk', async () => {
		const plugin = new CalcMarkPlugin({} as never, {} as never);
		await plugin.onload();
		const second = await render(plugin, 'calcmark', 'total = stay + $100', 9);
		files.set(PATH, NOTE.replace('hotel = $180', 'hotel = $200'));
		await fake(plugin).app.vault.trigger('modify', { path: PATH });
		await settle();
		expect(values(second)).toEqual(['$900.00']);
	}, 60_000);

	it('colors the parts of a line, from the engine', async () => {
		const plugin = new CalcMarkPlugin({} as never, {} as never);
		await plugin.onload();
		const el = await render(plugin, 'calcmark', 'total = stay + $100', 9);
		expect(el.querySelector('.calcmark-definition')?.textContent).toBe('total');
		expect(el.querySelector('.calcmark-variable')?.textContent).toBe('stay');
	}, 60_000);

	it('shows a sample in Settings that is what the engine makes of it', async () => {
		const plugin = new CalcMarkPlugin({} as never, {} as never);
		await plugin.onload();
		const source = SAMPLE.lines.map((l) => l.source).join('\n');
		const el = await render(plugin, 'cm', source, null);
		expect(values(el)).toEqual(SAMPLE.lines.map((l) => l.result));
		const parts = [...el.querySelectorAll('.calcmark-source span')].map((s) => [s.className, s.textContent]);
		expect(parts).toEqual(SAMPLE.tokens!.flat().filter((t) => t.kind).map((t) => [`calcmark-${t.kind}`, t.text]));
	}, 60_000);

	it('applies saved colors, saves a new choice, and cleans up when turned off', async () => {
		const plugin = new CalcMarkPlugin({} as never, {} as never);
		fake(plugin).data = { colors: { variable: { on: true, color: '#112233' } } };
		await plugin.onload();
		const css = () => [...document.head.querySelectorAll('style')].map((s) => s.textContent).join('\n');
		expect(css()).toContain('--calcmark-variable-color: #112233');
		await plugin.setColors({ ...plugin.colors, keyword: { on: false } });
		expect(css()).toContain('--calcmark-keyword-color: currentcolor');
		expect(fake(plugin).data).toEqual({
			colors: {
				definition: { on: true },
				variable: { on: true, color: '#112233' },
				function: { on: true },
				keyword: { on: false }
			}
		});
		fake(plugin).unload();
		expect(css()).not.toContain('--calcmark-');
	});

	it('offers a command to edit the note’s CalcMark settings', async () => {
		const plugin = new CalcMarkPlugin({} as never, {} as never);
		await plugin.onload();
		expect(fake(plugin).commands.map((c) => c.id)).toContain('edit-settings');
	});
});
