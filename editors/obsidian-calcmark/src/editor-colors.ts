import { Prec, StateEffect, StateField, type Extension, type Text } from '@codemirror/state';
import { Decoration, EditorView, ViewPlugin, type DecorationSet, type ViewUpdate } from '@codemirror/view';
import { calcLines } from './calc-lines';
import { lineTokens, type Fence, type TokenKind } from './fences';

/** How long typing pauses before the note's colors are worked out again. */
const RECOLOR_DELAY_MS = 250;

export interface TokenRange {
	from: number;
	to: number;
	kind: TokenKind;
}

/**
 * Where each colored part of the fences stands in doc, in order. A line
 * that doesn't hold the text that was evaluated is skipped. Pure.
 */
export function tokenRanges(doc: Text, fences: readonly Fence[]): TokenRange[] {
	const ranges: TokenRange[] = [];
	for (const fence of fences) {
		fence.lines.forEach((line, i) => {
			const number = fence.line + 1 + i; // the opener is fence.line
			if (number > doc.lines) return;
			const { from, text } = doc.line(number);
			if (text !== line.source) return;
			let at = from;
			for (const token of lineTokens(fence, i)) {
				const to = at + token.text.length;
				if (token.kind) ranges.push({ from: at, to, kind: token.kind });
				at = to;
			}
		});
	}
	return ranges;
}

const setRanges = StateEffect.define<TokenRange[]>();

const marks: Record<TokenKind, Decoration> = {
	definition: Decoration.mark({ class: 'calcmark-definition' }),
	variable: Decoration.mark({ class: 'calcmark-variable' }),
	function: Decoration.mark({ class: 'calcmark-function' }),
	keyword: Decoration.mark({ class: 'calcmark-keyword' })
};

const colored = StateField.define<DecorationSet>({
	create: () => Decoration.none,
	update(value, tr) {
		for (const effect of tr.effects) {
			if (effect.is(setRanges)) return Decoration.set(effect.value.map((r) => marks[r.kind].range(r.from, r.to)));
		}
		return value.map(tr.changes);
	},
	provide: (field) => EditorView.decorations.from(field)
});

/**
 * Colors the cm fences of the note being edited like the drawn ones.
 * Evaluating a note takes time, so colors move with their text while you
 * type and are worked out again when typing pauses.
 */
export function editorColors(evaluate: (note: string) => Promise<readonly Fence[]>, delay = RECOLOR_DELAY_MS): Extension {
	const recolor = ViewPlugin.fromClass(
		class {
			private timer: ReturnType<typeof setTimeout> | undefined;
			private destroyed = false;

			constructor(private readonly view: EditorView) {
				this.schedule();
			}

			update(update: ViewUpdate) {
				if (update.docChanged) this.schedule();
			}

			destroy() {
				this.destroyed = true;
				clearTimeout(this.timer);
			}

			private schedule() {
				clearTimeout(this.timer);
				this.timer = setTimeout(() => void this.run(), delay);
			}

			private async run() {
				const { doc } = this.view.state;
				const text = doc.toString();
				// When the engine can't run, the drawn fences say so; here the
				// text just stays plain.
				const fences = calcLines(text).size > 0 ? await evaluate(text).catch(() => []) : [];
				if (this.destroyed || this.view.state.doc !== doc) return;
				// Changing the text's elements would break off an input
				// method's composition, so wait until it is done.
				if (this.view.composing) return this.schedule();
				const ranges = tokenRanges(doc, fences);
				if (ranges.length === 0 && this.view.state.field(colored).size === 0) return;
				this.view.dispatch({ effects: setRanges.of(ranges) });
			}
		}
	);
	// Highest puts these marks inside Obsidian's own, so their color wins.
	return [Prec.highest(colored), recolor];
}
