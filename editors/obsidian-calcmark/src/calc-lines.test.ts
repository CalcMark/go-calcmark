import { describe, it, expect } from 'vitest';
import { calcLines } from './calc-lines';

// Editor help (completion, hover, squiggles) applies only inside closed
// ```cm and ```calcmark fences; everything else in a note is Markdown.

describe('calcLines', () => {
	it('lists the body lines of closed cm and calcmark fences', () => {
		const note = '# T\n```cm\na = 1\n```\ntext\n```calcmark\nb = 2\nc = 3\n```\n';
		expect([...calcLines(note)]).toEqual([2, 6, 7]);
	});

	it('leaves other fences and an unclosed fence alone', () => {
		const note = '```python\nx = 1\n```\n```cm\nopen = 1\n';
		expect(calcLines(note).size).toBe(0);
	});

	it('needs a closer at least as long as the opener', () => {
		const note = '````cm\na = 1\n```\nb = 2\n````\n';
		expect([...calcLines(note)]).toEqual([1, 2, 3]);
	});
});
