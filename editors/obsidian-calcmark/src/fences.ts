/** One line inside a fence and its result, as the engine returns it. */
export interface FenceLine {
	source: string;
	result?: string;
	variable?: string;
	error?: string;
	blank?: boolean;
}

/** One ```cm fence of a note, as calcmark.FenceResults returns it. */
export interface Fence {
	index: number;
	ordinal: number;
	/** 1-based line of the opening fence. */
	line: number;
	lines: FenceLine[];
	error?: string;
}

export interface NoteEvaluation {
	fences: Fence[];
	error?: string;
}

/** The fence that opens on Obsidian's 0-based section start line. Pure. */
export function fenceAt(fences: readonly Fence[], sectionLineStart: number): Fence | null {
	return fences.find((f) => f.line === sectionLineStart + 1) ?? null;
}

/**
 * The fence whose text is source, nearest to the 0-based line hint. A fence
 * on screen keeps its text when lines above it are added or removed, so
 * matching by text finds it after an edit moves it. Falls back to the
 * fence at the hint. Pure.
 */
export function fenceFor(fences: readonly Fence[], source: string, lineHint: number): Fence | null {
	const text = source.replace(/\n$/, '');
	const matches = fences.filter((f) => f.lines.map((l) => l.source).join('\n') === text);
	if (matches.length === 0) return fenceAt(fences, lineHint);
	const distance = (f: Fence) => Math.abs(f.line - 1 - lineHint);
	return matches.reduce((best, f) => (distance(f) < distance(best) ? f : best));
}

const DEFAULT_NOTES_KEPT = 8;

/**
 * Evaluates each note text once. Every fence of a note asks for the same
 * text while the note renders, so only the first asks the engine.
 */
export class NoteResults {
	private readonly cache = new Map<string, NoteEvaluation>();

	constructor(
		private readonly evaluate: (text: string) => NoteEvaluation,
		private readonly kept = DEFAULT_NOTES_KEPT
	) {}

	get(text: string): NoteEvaluation {
		const hit = this.cache.get(text);
		if (hit) return hit;
		const result = this.evaluate(text);
		this.cache.set(text, result);
		if (this.cache.size > this.kept) {
			const oldest = this.cache.keys().next().value as string;
			this.cache.delete(oldest);
		}
		return result;
	}
}
