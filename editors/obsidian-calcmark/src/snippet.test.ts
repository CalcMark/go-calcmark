import { describe, it, expect } from 'vitest';
import { expandSnippet } from './snippet';

describe('expandSnippet', () => {
	it('keeps placeholder text and selects the first placeholder', () => {
		expect(expandSnippet('sqrt(${1:value})$0')).toEqual({ text: 'sqrt(value)', selectFrom: 5, selectTo: 10 });
	});

	it('puts the caret at the end when there is no placeholder', () => {
		expect(expandSnippet('rate')).toEqual({ text: 'rate', selectFrom: 4, selectTo: 4 });
	});

	it('drops bare tab stops', () => {
		expect(expandSnippet('max(${1:a}, ${2:b})$0').text).toBe('max(a, b)');
	});
});
