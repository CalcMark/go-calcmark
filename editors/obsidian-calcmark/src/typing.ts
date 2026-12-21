import { calcLines } from './calc-lines';

/** Characters Obsidian pairs as Markdown that mean something else in CalcMark. */
const PLAIN_IN_CALC = new Set(['*']);

/**
 * Whether typing text on this 0-based line should insert it as is, instead
 * of letting Obsidian pair it: * is multiplication inside a cm fence, not
 * emphasis. Pure; O(lines).
 */
export function typesPlainly(note: string, line: number, text: string): boolean {
	return PLAIN_IN_CALC.has(text) && calcLines(note).has(line);
}
