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
}

interface GoRuntime {
	importObject: WebAssembly.Imports;
	run(instance: WebAssembly.Instance): Promise<void>;
}

type Globals = typeof globalThis & {
	Go: new () => GoRuntime;
	calcmarkReady?: () => void;
	calcmarkFenceResults?: (source: string, options: string) => string;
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
	if (!call) throw new Error('CalcMark engine did not start');
	return {
		fenceResults(note, options = {}) {
			return JSON.parse(call(note, JSON.stringify(options))) as NoteEvaluation;
		}
	};
}
