import { describe, it, expect } from 'vitest';
import { renderFence } from './render';

describe('renderFence', () => {
	it('shows each line with its result or error', () => {
		const el = document.createElement('div');
		renderFence(el, 'a = 1\nb = nope', {
			index: 0,
			ordinal: 0,
			line: 1,
			lines: [
				{ source: 'a = 1', result: '1', variable: 'a' },
				{ source: 'b = nope', error: 'undefined variable "nope"' }
			]
		});
		const rows = el.querySelectorAll('tr');
		expect(rows).toHaveLength(2);
		expect(rows[0].querySelector('.calcmark-source')?.textContent).toBe('a = 1');
		expect(rows[0].querySelector('.calcmark-value')?.textContent).toBe('1');
		expect(rows[1].querySelector('.calcmark-error')?.textContent).toContain('nope');
	});

	it('shows the fence as plain code when there are no results', () => {
		const el = document.createElement('div');
		renderFence(el, 'a = 1', null, 'engine failed');
		expect(el.querySelector('pre code')?.textContent).toBe('a = 1');
		expect(el.querySelector('.calcmark-error')?.textContent).toBe('engine failed');
	});

	it('marks definitions, variables, functions and keywords', () => {
		const el = document.createElement('div');
		const tokens = [
			{ text: 'b', kind: 'definition' as const },
			{ text: ' = ' },
			{ text: 'avg', kind: 'function' as const },
			{ text: '(' },
			{ text: 'a', kind: 'variable' as const },
			{ text: ', 2) ' },
			{ text: 'as', kind: 'keyword' as const },
			{ text: ' napkin' }
		];
		const source = 'b = avg(a, 2) as napkin';
		renderFence(el, source, { index: 0, ordinal: 0, line: 1, lines: [{ source, result: '~2' }], tokens: [tokens] });
		const code = el.querySelector('.calcmark-source code')!;
		expect(code.textContent).toBe(source);
		expect([...code.querySelectorAll('span')].map((s) => [s.className, s.textContent])).toEqual([
			['calcmark-definition', 'b'],
			['calcmark-function', 'avg'],
			['calcmark-variable', 'a'],
			['calcmark-keyword', 'as']
		]);
	});

	it('never puts note text into HTML', () => {
		const el = document.createElement('div');
		renderFence(el, '<img src=x onerror=alert(1)>', {
			index: 0,
			ordinal: 0,
			line: 1,
			lines: [{ source: '<img src=x onerror=alert(1)>', error: '<b>bad</b>' }]
		});
		expect(el.querySelector('img')).toBeNull();
		expect(el.querySelector('b')).toBeNull();
	});
});
