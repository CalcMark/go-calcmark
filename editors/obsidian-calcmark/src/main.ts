import { Plugin, type Editor, type MarkdownFileInfo, type MarkdownPostProcessorContext, type TFile } from 'obsidian';
import wasmGz from '../build/calcmark.wasm.gz';
import { startEngine, type Engine } from './engine';
import { fenceFor, NoteResults } from './fences';
import { renderFence } from './render';

/** The info strings CalcMark calculates; any other fence stays code. */
const CALC_LANGUAGES = ['cm', 'calcmark'];

/** How long typing pauses before fences on screen are redrawn. */
const REDRAW_DELAY_MS = 250;

/** A fence drawn on screen, kept so it can be redrawn when its note changes. */
interface DrawnFence {
	el: HTMLElement;
	source: string;
	path: string;
	lineHint: number;
}

async function gunzip(bytes: Uint8Array): Promise<Uint8Array<ArrayBuffer>> {
	const stream = new Response(bytes as Uint8Array<ArrayBuffer>).body!.pipeThrough(
		new DecompressionStream('gzip')
	);
	return new Uint8Array(await new Response(stream).arrayBuffer());
}

export default class CalcMarkPlugin extends Plugin {
	private engine: Promise<Engine> | null = null;
	private results: NoteResults | null = null;
	/** The newest text of each note, by path, from the editor or the vault. */
	private readonly noteText = new Map<string, string>();
	private readonly drawn = new Set<DrawnFence>();
	private readonly pendingRedraws = new Map<string, ReturnType<typeof setTimeout>>();

	async onload(): Promise<void> {
		for (const language of CALC_LANGUAGES) {
			this.registerMarkdownCodeBlockProcessor(language, (source, el, ctx) =>
				this.renderBlock(source, el, ctx)
			);
		}
		// A fence's results depend on the fences above it, but Obsidian only
		// re-renders the block that changed. So when a note changes, every
		// fence of it on screen is redrawn from the note's new text.
		this.registerEvent(
			this.app.workspace.on('editor-change', (editor: Editor, info: MarkdownFileInfo) =>
				this.noteChanged(info.file?.path, editor.getValue())
			)
		);
		this.registerEvent(
			this.app.vault.on('modify', async (file) =>
				this.noteChanged(file.path, await this.app.vault.cachedRead(file as TFile))
			)
		);
		this.register(() => this.pendingRedraws.forEach((timer) => clearTimeout(timer)));
	}

	private loadEngine(): Promise<Engine> {
		this.engine ??= gunzip(wasmGz).then(startEngine);
		return this.engine;
	}

	private async renderBlock(source: string, el: HTMLElement, ctx: MarkdownPostProcessorContext): Promise<void> {
		const section = ctx.getSectionInfo(el);
		if (!section) {
			// Without the note (an embed, an export), the fence stands alone.
			await this.draw({ el, source, path: '', lineHint: 0 }, '```cm\n' + source + '\n```\n');
			return;
		}
		this.noteText.set(ctx.sourcePath, section.text);
		const fence = { el, source, path: ctx.sourcePath, lineHint: section.lineStart };
		this.drawn.add(fence);
		await this.draw(fence, section.text);
	}

	private async draw(fence: DrawnFence, note: string): Promise<void> {
		try {
			const engine = await this.loadEngine();
			this.results ??= new NoteResults((text) => engine.fenceResults(text, { locale: navigator.language }));
			const evaluation = this.results.get(note);
			renderFence(fence.el, fence.source, fenceFor(evaluation.fences, fence.source, fence.lineHint), evaluation.error);
		} catch (err) {
			renderFence(fence.el, fence.source, null, `CalcMark could not run: ${String(err)}`);
		}
	}

	private noteChanged(path: string | undefined, text: string): void {
		if (!path || this.noteText.get(path) === text) return;
		this.noteText.set(path, text);
		clearTimeout(this.pendingRedraws.get(path));
		this.pendingRedraws.set(
			path,
			setTimeout(() => {
				this.pendingRedraws.delete(path);
				void this.redraw(path);
			}, REDRAW_DELAY_MS)
		);
	}

	private async redraw(path: string): Promise<void> {
		const note = this.noteText.get(path);
		if (note === undefined) return;
		for (const fence of [...this.drawn]) {
			if (!fence.el.isConnected) this.drawn.delete(fence);
			else if (fence.path === path) await this.draw(fence, note);
		}
	}
}
