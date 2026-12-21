import type { Engine } from './engine';

export interface Position {
	line: number;
	character: number;
}

export interface CompletionItem {
	label: string;
	kind?: number;
	detail?: string;
	insertText?: string;
	/** 2 means insertText is a snippet with ${1:placeholders}. */
	insertTextFormat?: number;
	documentation?: string | { value: string };
}

export interface Diagnostic {
	range: { start: Position; end: Position };
	severity?: number;
	message: string;
}

export interface SignatureHelp {
	signatures: { label: string; parameters?: { label: string }[]; documentation?: { value: string } }[];
	activeSignature?: number;
	activeParameter?: number;
}

/** A note's URI for the server; ".md" makes it read the note as embedded. */
export function noteUri(path: string): string {
	return 'obsidian://vault/' + encodeURI(path);
}

/**
 * The plugin's side of the in-process language server: keeps each open
 * note's text in sync and asks for completion, hover and signature help.
 * Diagnostics arrive by notification and go to the listener.
 */
export class LanguageClient {
	private readonly versions = new Map<string, number>();
	private readonly texts = new Map<string, string>();

	constructor(
		private readonly engine: Engine,
		onDiagnostics: (uri: string, diagnostics: Diagnostic[]) => void
	) {
		engine.onNotify((method, params) => {
			if (method !== 'textDocument/publishDiagnostics') return;
			const p = params as { uri: string; diagnostics: Diagnostic[] | null };
			// The engine sends this while it handles a sync, which may come
			// from inside a CodeMirror update. Hand it over once that call has
			// returned, and keep a failing listener away from the engine.
			queueMicrotask(() => {
				try {
					onDiagnostics(p.uri, p.diagnostics ?? []);
				} catch (err) {
					console.error('CalcMark: showing diagnostics failed', err);
				}
			});
		});
	}

	/** Sends the note's text: didOpen the first time, didChange after. */
	sync(uri: string, text: string): void {
		if (this.texts.get(uri) === text) return;
		this.texts.set(uri, text);
		const version = (this.versions.get(uri) ?? 0) + 1;
		this.versions.set(uri, version);
		if (version === 1) {
			this.engine.lsp('textDocument/didOpen', { textDocument: { uri, languageId: 'markdown', version, text } });
		} else {
			this.engine.lsp('textDocument/didChange', { textDocument: { uri, version }, contentChanges: [{ text }] });
		}
	}

	complete(uri: string, position: Position): CompletionItem[] {
		const { result } = this.engine.lsp('textDocument/completion', { textDocument: { uri }, position });
		return Array.isArray(result) ? (result as CompletionItem[]) : [];
	}

	/** Hover text as Markdown, or null. */
	hover(uri: string, position: Position): string | null {
		const { result } = this.engine.lsp('textDocument/hover', { textDocument: { uri }, position });
		const contents = (result as { contents?: { value?: string } } | null)?.contents;
		return contents?.value || null;
	}

	signatureHelp(uri: string, position: Position): SignatureHelp | null {
		const { result } = this.engine.lsp('textDocument/signatureHelp', { textDocument: { uri }, position });
		const help = result as SignatureHelp | null;
		return help?.signatures?.length ? help : null;
	}
}
