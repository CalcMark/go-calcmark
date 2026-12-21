/** Text to insert for an LSP snippet, with the first placeholder to select. */
export interface Expanded {
	text: string;
	selectFrom: number;
	selectTo: number;
}

const TAB_STOP = /\$\{(\d+):([^}]*)\}|\$(\d+)/g;

/**
 * Turns an LSP snippet (`sqrt(${1:value})$0`) into plain text and the range
 * of its first placeholder, so accepting a function leaves its argument
 * selected for typing over. Pure.
 */
export function expandSnippet(snippet: string): Expanded {
	let text = '';
	let last = 0;
	let first: { from: number; to: number } | null = null;
	for (const m of snippet.matchAll(TAB_STOP)) {
		text += snippet.slice(last, m.index);
		const placeholder = m[2] ?? '';
		if (!first && m[1] !== undefined) first = { from: text.length, to: text.length + placeholder.length };
		text += placeholder;
		last = m.index! + m[0].length;
	}
	text += snippet.slice(last);
	return first ? { text, selectFrom: first.from, selectTo: first.to } : { text, selectFrom: text.length, selectTo: text.length };
}
