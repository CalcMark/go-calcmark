import { describe, it, expect } from 'vitest';
import { colorCss, DEFAULT_COLORS, readColors } from './colors';

// Settings → CalcMark: a color for each part of a calc line, or none.

describe('readColors', () => {
	it('uses the defaults when nothing is saved', () => {
		expect(readColors(null)).toEqual(DEFAULT_COLORS);
		expect(readColors({})).toEqual(DEFAULT_COLORS);
	});

	it('keeps saved choices and defaults the rest', () => {
		const colors = readColors({ colors: { variable: { on: false }, function: { on: true, color: '#112233' } } });
		expect(colors.variable).toEqual({ on: false });
		expect(colors.function).toEqual({ on: true, color: '#112233' });
		expect(colors.keyword).toEqual({ on: true });
	});

	it('drops anything that is not a color, so a data file cannot add CSS', () => {
		const colors = readColors({ colors: { variable: { on: true, color: 'red; } body { display: none' }, keyword: 'x' } });
		expect(colors.variable).toEqual({ on: true });
		expect(colors.keyword).toEqual({ on: true });
	});
});

describe('colorCss', () => {
	it('is empty for the defaults, so a CSS snippet can still set the variables', () => {
		expect(colorCss(DEFAULT_COLORS)).toBe('');
	});

	it('sets only the parts that were changed', () => {
		const css = colorCss({ ...DEFAULT_COLORS, variable: { on: true, color: '#112233' } });
		expect(css).toBe('body { --calcmark-variable-color: #112233; }');
	});

	it('tints behind a definition, so its text stays readable', () => {
		const css = colorCss({ ...DEFAULT_COLORS, definition: { on: true, color: '#112233' } });
		expect(css).toContain('--calcmark-definition-color: color-mix(in srgb, #112233 25%, transparent);');
	});

	it('gives a part that is turned off the look of the text around it, and keeps its color for later', () => {
		const css = colorCss({
			definition: { on: false },
			variable: { on: false, color: '#112233' },
			function: { on: false },
			keyword: { on: true }
		});
		expect(css).toContain('--calcmark-definition-color: transparent;');
		expect(css).toContain('--calcmark-variable-color: currentcolor;');
		expect(css).toContain('--calcmark-function-color: currentcolor;');
		expect(css).toContain('--calcmark-function-weight: normal;');
		expect(css).not.toContain('keyword');
		expect(css).not.toContain('#112233');
	});
});
