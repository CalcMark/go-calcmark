/**
 * Just enough of Obsidian's API for the plugin's tests: the real `obsidian`
 * package ships types only. Processors registered by the plugin are kept so
 * a test can render a block the way Obsidian would.
 */
export type Processor = (source: string, el: HTMLElement, ctx: MarkdownPostProcessorContext) => Promise<void> | void;

export interface MarkdownPostProcessorContext {
	getSectionInfo(el: HTMLElement): { text: string; lineStart: number; lineEnd: number } | null;
}

export class MarkdownView {}
export type TFile = { path: string };

export class Plugin {
	processors = new Map<string, Processor>();
	app = {
		vault: { on: () => ({}) },
		workspace: { getLeavesOfType: () => [] }
	};
	registerMarkdownCodeBlockProcessor(language: string, processor: Processor): void {
		this.processors.set(language, processor);
	}
	registerEvent(): void {}
}
