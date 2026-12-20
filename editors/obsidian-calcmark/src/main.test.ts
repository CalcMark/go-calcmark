import { describe, it, expect } from 'vitest';
import CalcMarkPlugin from './main';
import type { Plugin as FakePlugin } from './test/obsidian-fake';

// spec: embedded and freeform modes — in Obsidian each fence shows results
// from the whole note, evaluated top to bottom; nothing is written to it.

const NOTE = '# Trip\n\n```cm\nhotel = $180\nstay = hotel * 4\n```\n\nSome prose.\n\n```calcmark\ntotal = stay + $100\n```\n';

async function render(plugin: CalcMarkPlugin, language: string, source: string, lineStart: number | null) {
	const el = document.createElement('div');
	const processor = (plugin as unknown as FakePlugin).processors.get(language)!;
	await processor(source, el, {
		getSectionInfo: () => (lineStart === null ? null : { text: NOTE, lineStart, lineEnd: lineStart + 3 })
	});
	return el;
}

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
});
