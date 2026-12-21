import { describe, it, expect } from 'vitest';
import { fenceAt, fenceFor, NoteResults, type Fence } from './fences';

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

describe('fenceFor', () => {
	const withText = (line: number, source: string): Fence => ({ index: 0, ordinal: 0, line, lines: [{ source, result: source }] });

	it('finds a fence by its text after lines above it moved it', () => {
		const fences = [withText(3, 'a = 1'), withText(12, 'b = 2')];
		expect(fenceFor(fences, 'b = 2\n', 8)?.line).toBe(12);
	});

	it('picks the copy nearest the old line when two fences have the same text', () => {
		const fences = [withText(3, 'a = 1'), withText(20, 'a = 1')];
		expect(fenceFor(fences, 'a = 1', 18)?.line).toBe(20);
	});

	it('falls back to the line when no fence has the text', () => {
		expect(fenceFor([withText(3, 'a = 1')], 'zzz', 2)?.line).toBe(3);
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
