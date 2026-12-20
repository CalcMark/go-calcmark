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
