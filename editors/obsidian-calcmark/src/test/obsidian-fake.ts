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
export class MarkdownRenderer {
	static async render(): Promise<void> {}
}
export class Notice {
	constructor(public message: string) {}
}
export class Modal {
	constructor(public app: unknown) {}
	open(): void {}
	close(): void {}
}
export class Setting {}
export class PluginSettingTab {
	containerEl = document.createElement('div');
	constructor(
		public app: unknown,
		public plugin: unknown
	) {}
}
export class EditorSuggest<T> {
	context: unknown = null;
	constructor(public app: unknown) {}
	close(): void {}
	declare _item?: T;
}
/** Stands in for Obsidian's CM6 field naming the note an editor shows. */
export const editorInfoField = {};

/** Note texts the fake vault reads back, by path. */
export const files = new Map<string, string>();
export type TFile = { path: string };

export class Plugin {
	processors = new Map<string, Processor>();
	app = {
		vault: Object.assign(new Events(), { cachedRead: async (file: TFile) => files.get(file.path) ?? '' }),
		workspace: Object.assign(new Events(), {
			getActiveViewOfType: () => null,
			getActiveFile: () => null,
			getLeavesOfType: () => [],
			onLayoutReady: (cb: () => void) => cb()
		})
	};
	commands: { id: string }[] = [];
	addCommand(command: { id: string }): void {
		this.commands.push(command);
	}
	registerEditorSuggest(): void {}
	registerEditorExtension(): void {}
	registerMarkdownCodeBlockProcessor(language: string, processor: Processor): void {
		this.processors.set(language, processor);
	}
	registerEvent(): void {}
	addSettingTab(): void {}
	/** What the plugin saved in its data.json. */
	data: unknown = null;
	async loadData(): Promise<unknown> {
		return this.data;
	}
	async saveData(data: unknown): Promise<void> {
		this.data = JSON.parse(JSON.stringify(data));
	}
	private readonly cleanups: (() => void)[] = [];
	register(cleanup: () => void): void {
		this.cleanups.push(cleanup);
	}
	/** Turns the plugin off, as Obsidian would. */
	unload(): void {
		this.cleanups.splice(0).forEach((cleanup) => cleanup());
	}
}
