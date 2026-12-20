import { MarkdownView, Plugin, type MarkdownPostProcessorContext, type TFile } from 'obsidian';
import wasmGz from '../build/calcmark.wasm.gz';
import { startEngine, type Engine } from './engine';
import { fenceAt, NoteResults } from './fences';
import { renderFence } from './render';

/** The info strings CalcMark calculates; any other fence stays code. */
const CALC_LANGUAGES = ['cm', 'calcmark'];

async function gunzip(bytes: Uint8Array): Promise<Uint8Array<ArrayBuffer>> {
	const stream = new Response(bytes as Uint8Array<ArrayBuffer>).body!.pipeThrough(
		new DecompressionStream('gzip')
	);
	return new Uint8Array(await new Response(stream).arrayBuffer());
}

export default class CalcMarkPlugin extends Plugin {
	private engine: Promise<Engine> | null = null;
	private results: NoteResults | null = null;

	async onload(): Promise<void> {
		for (const language of CALC_LANGUAGES) {
			this.registerMarkdownCodeBlockProcessor(language, (source, el, ctx) =>
				this.renderBlock(source, el, ctx)
			);
		}
		// A fence's results depend on the fences above it, so when a note
		// changes, reading views of it render again.
		this.registerEvent(this.app.vault.on('modify', (file) => this.rerenderViewsOf(file as TFile)));
	}

	private loadEngine(): Promise<Engine> {
		this.engine ??= gunzip(wasmGz).then(startEngine);
		return this.engine;
	}

	private async renderBlock(source: string, el: HTMLElement, ctx: MarkdownPostProcessorContext): Promise<void> {
		try {
			const engine = await this.loadEngine();
			this.results ??= new NoteResults((text) =>
				engine.fenceResults(text, { locale: navigator.language })
			);
			const section = ctx.getSectionInfo(el);
			// Without the note (an embed, an export), the fence stands alone.
			const note = section ? section.text : '```cm\n' + source + '\n```\n';
			const line = section ? section.lineStart : 0;
			const evaluation = this.results.get(note);
			renderFence(el, source, fenceAt(evaluation.fences, line), evaluation.error);
		} catch (err) {
			renderFence(el, source, null, `CalcMark could not run: ${String(err)}`);
		}
	}

	private rerenderViewsOf(file: TFile): void {
		for (const leaf of this.app.workspace.getLeavesOfType('markdown')) {
			const view = leaf.view;
			if (view instanceof MarkdownView && view.file?.path === file.path && view.getMode() === 'preview') {
				view.previewMode.rerender(true);
			}
		}
	}
}
