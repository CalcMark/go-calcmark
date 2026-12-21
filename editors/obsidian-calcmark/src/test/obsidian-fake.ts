/**
 * Just enough of Obsidian's API for the plugin's tests: the real `obsidian`
 * package ships types only. Processors registered by the plugin are kept so
 * a test can render a block the way Obsidian would.
 */
export type Processor = (source: string, el: HTMLElement, ctx: MarkdownPostProcessorContext) => Promise<void> | void;

export interface MarkdownPostProcessorContext {
	sourcePath: string;
	getSectionInfo(el: HTMLElement): { text: string; lineStart: number; lineEnd: number } | null;
}

type Handler = (...args: unknown[]) => unknown;

/** Event hub: tests fire what Obsidian would fire. */
export class Events {
	handlers = new Map<string, Handler[]>();
	on(name: string, handler: Handler) {
		this.handlers.set(name, [...(this.handlers.get(name) ?? []), handler]);
		return {};
	}
	async trigger(name: string, ...args: unknown[]) {
		for (const h of this.handlers.get(name) ?? []) await h(...args);
	}
}

export class MarkdownView {}

/** Note texts the fake vault reads back, by path. */
export const files = new Map<string, string>();
export type TFile = { path: string };

export class Plugin {
	processors = new Map<string, Processor>();
	app = {
		vault: Object.assign(new Events(), { cachedRead: async (file: TFile) => files.get(file.path) ?? '' }),
		workspace: new Events()
	};
	registerMarkdownCodeBlockProcessor(language: string, processor: Processor): void {
		this.processors.set(language, processor);
	}
	registerEvent(): void {}
	register(): void {}
}
