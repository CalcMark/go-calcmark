import { describe, it, expect } from 'vitest';
import { fenceAt, NoteResults, type Fence } from './fences';

// spec: embedded and freeform modes — a note is evaluated once as a whole,
// and each fence shows its own part of the result.

const fence = (line: number, result: string): Fence => ({
	index: 0,
	ordinal: 0,
	line,
	lines: [{ source: 'a = 1', result }]
});

describe('fenceAt', () => {
	it('finds the fence whose opening line is the section start', () => {
		const fences = [fence(3, '1'), fence(9, '2')];
		// Obsidian section lines count from 0; fence lines count from 1.
		expect(fenceAt(fences, 8)?.lines[0].result).toBe('2');
		expect(fenceAt(fences, 4)).toBeNull();
	});
});

describe('NoteResults', () => {
	it('evaluates a note once however many fences ask', () => {
		let calls = 0;
		const results = new NoteResults((text) => {
			calls++;
			return { fences: [fence(1, text.length.toString())] };
		});
		results.get('abc');
		results.get('abc');
		expect(calls).toBe(1);
		expect(results.get('abcd').fences[0].lines[0].result).toBe('4');
		expect(calls).toBe(2);
	});

	it('keeps only a few notes', () => {
		let calls = 0;
		const results = new NoteResults(() => {
			calls++;
			return { fences: [] };
		}, 2);
		results.get('a');
		results.get('b');
		results.get('c');
		results.get('a');
		expect(calls).toBe(4);
	});
});
