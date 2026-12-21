import { defineConfig } from 'vitest/config';

export default defineConfig({
	plugins: [
		{
			// esbuild inlines the gzipped engine as bytes; tests read the file.
			name: 'wasm-gz-bytes',
			load(id) {
				if (!id.endsWith('.wasm.gz')) return null;
				return `import { readFileSync } from 'node:fs';\nexport default new Uint8Array(readFileSync(${JSON.stringify(id)}));`;
			}
		}
	],
	resolve: { alias: { obsidian: new URL('./src/test/obsidian-fake.ts', import.meta.url).pathname } },
	test: { environment: 'jsdom', include: ['src/**/*.test.ts', 'scripts/**/*.test.mjs'] }
});
