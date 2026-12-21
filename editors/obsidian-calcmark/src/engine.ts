// Go's WebAssembly support, copied from the toolchain by build:wasm.
import '../build/wasm_exec.js';
import type { NoteEvaluation } from './fences';

export interface EngineOptions {
	locale?: string;
	dateFormat?: string;
	periodDateFormat?: string;
}

export interface Engine {
	fenceResults(note: string, options?: EngineOptions): NoteEvaluation;
	/** Runs one language server request in process; see lsp/local.go. */
	lsp(method: string, params: unknown): { result?: unknown; error?: string };
	/** Receives the server's notifications, such as diagnostics. */
	onNotify(handler: (method: string, params: unknown) => void): void;
}

interface GoRuntime {
	importObject: WebAssembly.Imports;
	run(instance: WebAssembly.Instance): Promise<void>;
}

type Globals = typeof globalThis & {
	Go: new () => GoRuntime;
	calcmarkReady?: () => void;
	calcmarkFenceResults?: (source: string, options: string) => string;
	calcmarkLSP?: (method: string, params: string) => string;
	calcmarkLSPNotify?: (method: string, params: string) => void;
};

/**
 * Starts the CalcMark WebAssembly engine (cmd/calcmark-wasm) and resolves
 * once it has registered calcmarkFenceResults.
 */
export async function startEngine(wasm: Uint8Array<ArrayBuffer>): Promise<Engine> {
	const g = globalThis as Globals;
	const go = new g.Go();
	const ready = new Promise<void>((resolve) => {
		g.calcmarkReady = resolve;
	});
	const { instance } = await WebAssembly.instantiate(wasm.buffer, go.importObject);
	void go.run(instance);
	await ready;
	const call = g.calcmarkFenceResults;
	const lsp = g.calcmarkLSP;
	if (!call || !lsp) throw new Error('CalcMark engine did not start');
	return {
		fenceResults(note, options = {}) {
			return JSON.parse(call(note, JSON.stringify(options))) as NoteEvaluation;
		},
		lsp(method, params) {
			return JSON.parse(lsp(method, JSON.stringify(params ?? {})));
		},
		onNotify(handler) {
			g.calcmarkLSPNotify = (method, params) => handler(method, JSON.parse(params));
		}
	};
}
