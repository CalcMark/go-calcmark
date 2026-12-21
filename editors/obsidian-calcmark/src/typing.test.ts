import { describe, it, expect } from 'vitest';
import { typesPlainly } from './typing';

const NOTE = 'Prose *here*\n\n```cm\nx = 2\n```\n\n```python\ny = 3\n```\n';

// Obsidian pairs * as Markdown emphasis even inside code fences, so typing
// "2 * 3" in a cm fence gave "2 * 3*".
describe('typesPlainly', () => {
	it('types * plainly on a line inside a cm fence', () => {
		expect(typesPlainly(NOTE, 3, '*')).toBe(true);
	});

	it('leaves * to Obsidian in prose and other fences', () => {
		expect(typesPlainly(NOTE, 0, '*')).toBe(false);
		expect(typesPlainly(NOTE, 7, '*')).toBe(false);
	});

	it('only handles *', () => {
		expect(typesPlainly(NOTE, 3, '(')).toBe(false);
		expect(typesPlainly(NOTE, 3, 'x')).toBe(false);
	});
});
