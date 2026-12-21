import { Prec, StateEffect, StateField, type Extension, type Text } from '@codemirror/state';
import { Decoration, EditorView, ViewPlugin, hoverTooltip, showTooltip, type DecorationSet, type Tooltip, type ViewUpdate } from '@codemirror/view';
import { editorInfoField } from 'obsidian';
import { calcLines } from './calc-lines';
import { noteUri, type Diagnostic, type LanguageClient, type Position } from './language-client';
import { typesPlainly } from './typing';

/** Diagnostics for the note in a view, from the language server. */
export const setDiagnostics = StateEffect.define<Diagnostic[]>();

/** Document offset of an LSP position, clamped to its line. Pure. */
export function offsetOf(doc: Text, p: Position): number {
	const line = doc.line(Math.min(Math.max(p.line + 1, 1), doc.lines));
	return Math.min(line.from + p.character, line.to);
}

function positionOf(doc: Text, offset: number): Position {
	const line = doc.lineAt(offset);
	return { line: line.number - 1, character: offset - line.from };
}

interface Squiggles {
	decorations: DecorationSet;
	diagnostics: { from: number; to: number; message: string }[];
}

/** Error underlines; their messages show on hover. */
const squiggles = StateField.define<Squiggles>({
	create: () => ({ decorations: Decoration.none, diagnostics: [] }),
	update(value, tr) {
		for (const effect of tr.effects) {
			if (!effect.is(setDiagnostics)) continue;
			const diagnostics = effect.value
				.map((d) => {
					const from = offsetOf(tr.state.doc, d.range.start);
					const to = Math.max(offsetOf(tr.state.doc, d.range.end), from);
					return { from, to, message: d.message };
				})
				.filter((d) => d.to > d.from)
				.sort((a, b) => a.from - b.from);
			const marks = diagnostics.map((d) => Decoration.mark({ class: 'calcmark-squiggle' }).range(d.from, d.to));
			return { decorations: Decoration.set(marks, true), diagnostics };
		}
		if (!tr.docChanged) return value;
		return {
			decorations: value.decorations.map(tr.changes),
			diagnostics: value.diagnostics.map((d) => ({ ...d, from: tr.changes.mapPos(d.from), to: tr.changes.mapPos(d.to) }))
		};
	},
	provide: (field) => EditorView.decorations.from(field, (value) => value.decorations)
});

const setSignature = StateEffect.define<Tooltip | null>();

const signatureTooltip = StateField.define<Tooltip | null>({
	create: () => null,
	update(value, tr) {
		for (const effect of tr.effects) if (effect.is(setSignature)) return effect.value;
		return tr.docChanged || tr.selection ? null : value;
	},
	provide: (field) => showTooltip.from(field)
});

function noteOf(view: EditorView): string | null {
	const file = view.state.field(editorInfoField, false)?.file;
	return file ? file.path : null;
}

function tooltipDom(className: string, build: (el: HTMLElement) => void): { dom: HTMLElement } {
	const dom = document.createElement('div');
	dom.className = `calcmark-tooltip ${className}`;
	build(dom);
	return { dom };
}

/**
 * Hover help, error underlines and function signatures inside cm fences,
 * all from the language server running in the plugin.
 */
export function editorHelp(client: () => LanguageClient | null, renderMarkdown: (markdown: string, el: HTMLElement, path: string) => void): Extension {
	const hover = hoverTooltip((view, pos) => {
		const path = noteOf(view);
		const c = client();
		if (!path || !c) return null;
		const text = view.state.doc.toString();
		const at = positionOf(view.state.doc, pos);
		if (!calcLines(text).has(at.line)) return null;
		const problems = view.state.field(squiggles).diagnostics.filter((d) => d.from <= pos && pos <= d.to);
		const uri = noteUri(path);
		c.sync(uri, text);
		const help = c.hover(uri, at);
		if (!help && problems.length === 0) return null;
		return {
			pos,
			above: true,
			create: () =>
				tooltipDom('calcmark-hover', (el) => {
					for (const p of problems) el.createDiv({ cls: 'calcmark-tooltip-error', text: p.message });
					if (help) renderMarkdown(help, el.createDiv(), path);
				})
		};
	});

	const signatures = ViewPlugin.fromClass(
		class {
			update(update: ViewUpdate) {
				if (!update.docChanged && !update.selectionSet) return;
				const view = update.view;
				const path = noteOf(view);
				const c = client();
				if (!path || !c) return;
				const head = view.state.selection.main.head;
				const at = positionOf(view.state.doc, head);
				const text = view.state.doc.toString();
				if (!calcLines(text).has(at.line)) return;
				const uri = noteUri(path);
				c.sync(uri, text);
				const help = c.signatureHelp(uri, at);
				// A transaction can't start inside update; dispatch just after.
				queueMicrotask(() => {
					if (!help) return;
					const sig = help.signatures[help.activeSignature ?? 0];
					const active = sig.parameters?.[help.activeParameter ?? 0]?.label;
					view.dispatch({
						effects: setSignature.of({
							pos: head,
							above: true,
							create: () =>
								tooltipDom('calcmark-signature', (el) => {
									const label = el.createDiv({ cls: 'calcmark-signature-label' });
									const i = active ? sig.label.indexOf(active, sig.label.indexOf('(')) : -1;
									if (i < 0) label.setText(sig.label);
									else {
										label.appendText(sig.label.slice(0, i));
										label.createEl('strong', { text: active });
										label.appendText(sig.label.slice(i + (active?.length ?? 0)));
									}
									if (sig.documentation?.value) el.createDiv({ cls: 'calcmark-signature-doc', text: sig.documentation.value });
								})
						})
					});
				});
			}
		}
	);

	// In a cm fence * is multiplication: insert it as typed, before
	// Obsidian's Markdown pairing turns "2 * 3" into "2 * 3*".
	const plainTyping = Prec.highest(
		EditorView.inputHandler.of((view, from, to, text) => {
			if (!typesPlainly(view.state.doc.toString(), view.state.doc.lineAt(from).number - 1, text)) return false;
			view.dispatch({ changes: { from, to, insert: text }, selection: { anchor: from + text.length }, userEvent: 'input.type' });
			return true;
		})
	);

	return [squiggles, signatureTooltip, hover, signatures, plainTyping];
}
