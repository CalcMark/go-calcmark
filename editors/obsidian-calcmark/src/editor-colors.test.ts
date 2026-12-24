import { EditorState } from '@codemirror/state';
import { EditorView } from '@codemirror/view';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { editorColors, tokenRanges } from './editor-colors';
import type { Fence } from './fences';

const NOTE = 'Prose.\n\n```cm\nrate = 5\ntotal = rate * 2\n```\n';

const FENCES: Fence[] = [
	{
		index: 0,
		ordinal: 0,
		line: 3,
		lines: [{ source: 'rate = 5' }, { source: 'total = rate * 2' }],
		tokens: [
			[{ text: 'rate', kind: 'definition' }, { text: ' = 5' }],
			[{ text: 'total', kind: 'definition' }, { text: ' = ' }, { text: 'rate', kind: 'variable' }, { text: ' * 2' }]
		]
	}
];

describe('tokenRanges', () => {
	it('places each colored part in the note', () => {
		const { doc } = EditorState.create({ doc: NOTE });
		expect(tokenRanges(doc, FENCES).map((r) => [r.kind, NOTE.slice(r.from, r.to)])).toEqual([
			['definition', 'rate'],
			['definition', 'total'],
			['variable', 'rate']
		]);
	});

	it('skips a line whose text is not what was evaluated', () => {
		const { doc } = EditorState.create({ doc: NOTE.replace('total', 'sum') });
		expect(tokenRanges(doc, FENCES)).toHaveLength(1);
	});

	it('skips a fence without tokens or past the end', () => {
		const { doc } = EditorState.create({ doc: 'x' });
		expect(tokenRanges(doc, FENCES)).toEqual([]);
		expect(tokenRanges(doc, [{ ...FENCES[0], tokens: undefined }])).toEqual([]);
	});
});

describe('editorColors', () => {
	let view: EditorView;
	afterEach(() => view.destroy());

	const open = (doc: string, evaluate: (text: string) => Promise<Fence[]>) => {
		view = new EditorView({ state: EditorState.create({ doc, extensions: [editorColors(evaluate, 0)] }), parent: document.body });
	};
	const colored = () => [...view.contentDOM.querySelectorAll('[class^="calcmark-"]')].map((e) => [e.className, e.textContent]);

	it('colors a fence once the engine has read the note', async () => {
		open(NOTE, async () => FENCES);
		await vi.waitFor(() =>
			expect(colored()).toEqual([
				['calcmark-definition', 'rate'],
				['calcmark-definition', 'total'],
				['calcmark-variable', 'rate']
			])
		);
	});

	it('keeps colors on their text while typing, and asks again after', async () => {
		const evaluate = vi.fn(async (text: string) => (text === NOTE ? FENCES : []));
		open(NOTE, evaluate);
		await vi.waitFor(() => expect(colored()).toHaveLength(3));
		view.dispatch({ changes: { from: 0, insert: 'More ' } });
		expect(colored()[0]).toEqual(['calcmark-definition', 'rate']);
		await vi.waitFor(() => expect(colored()).toEqual([]));
		expect(evaluate).toHaveBeenLastCalledWith('More ' + NOTE);
	});

	it('ignores an answer about text that has changed since', async () => {
		let answer!: (fences: Fence[]) => void;
		open(NOTE, (text) => (text === NOTE ? new Promise((r) => (answer = r)) : new Promise(() => {})));
		await vi.waitFor(() => expect(answer).toBeDefined());
		view.dispatch({ changes: { from: 0, insert: 'More\n' } });
		answer(FENCES);
		await new Promise((r) => setTimeout(r, 5));
		expect(colored()).toEqual([]);
	});

	it('never evaluates a note without a cm fence', async () => {
		const evaluate = vi.fn(async () => []);
		open('Just prose.', evaluate);
		await new Promise((r) => setTimeout(r, 5));
		expect(evaluate).not.toHaveBeenCalled();
	});
});
