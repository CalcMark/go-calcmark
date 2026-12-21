import { EditorSuggest, type Editor, type EditorPosition, type EditorSuggestContext, type EditorSuggestTriggerInfo, type App, type TFile } from 'obsidian';
import { calcLines } from './calc-lines';
import { noteUri, type CompletionItem, type LanguageClient } from './language-client';
import { expandSnippet } from './snippet';

/** The word being typed at the caret: a name, @globals.x, or a unit. */
const WORD_BEFORE_CARET = /[A-Za-z_@$€£¥][\w.]*$/;
const MAX_SHOWN = 40;
const SNIPPET_FORMAT = 2;

/**
 * Completion inside cm fences, in Obsidian's own suggestion popup:
 * variables defined above, @globals, functions (with their arguments
 * ready to type over), units and keywords, as the language server offers.
 */
export class CalcSuggest extends EditorSuggest<CompletionItem> {
	constructor(
		app: App,
		private readonly client: () => LanguageClient | null
	) {
		super(app);
	}

	onTrigger(cursor: EditorPosition, editor: Editor, file: TFile | null): EditorSuggestTriggerInfo | null {
		if (!file || !this.client()) return null;
		if (!calcLines(editor.getValue()).has(cursor.line)) return null;
		const word = WORD_BEFORE_CARET.exec(editor.getLine(cursor.line).slice(0, cursor.ch))?.[0];
		if (!word) return null;
		return { start: { line: cursor.line, ch: cursor.ch - word.length }, end: cursor, query: word };
	}

	getSuggestions(context: EditorSuggestContext): CompletionItem[] {
		const client = this.client();
		if (!client || !context.file) return [];
		const uri = noteUri(context.file.path);
		client.sync(uri, context.editor.getValue());
		const items = client.complete(uri, { line: context.end.line, character: context.end.ch });
		return items.filter((item) => item.label !== context.query).slice(0, MAX_SHOWN);
	}

	renderSuggestion(item: CompletionItem, el: HTMLElement): void {
		el.addClass('calcmark-suggestion');
		const label = el.createDiv({ cls: 'calcmark-suggestion-label', text: item.label });
		if (item.detail) label.createSpan({ cls: 'calcmark-suggestion-detail', text: item.detail });
	}

	selectSuggestion(item: CompletionItem): void {
		const context = this.context;
		if (!context) return;
		const raw = item.insertText ?? item.label;
		const { text, selectFrom, selectTo } =
			item.insertTextFormat === SNIPPET_FORMAT ? expandSnippet(raw) : { text: raw, selectFrom: raw.length, selectTo: raw.length };
		const { editor, start, end } = context;
		editor.replaceRange(text, start, end);
		const base = editor.posToOffset(start);
		editor.setSelection(editor.offsetToPos(base + selectFrom), editor.offsetToPos(base + selectTo));
		this.close();
	}
}
