// Bundles the plugin into main.js with the gzipped engine inlined, since an
// Obsidian plugin ships as main.js, manifest.json and styles.css only.
import { build } from 'esbuild';

await build({
	entryPoints: ['src/main.ts'],
	bundle: true,
	format: 'cjs',
	platform: 'browser',
	target: 'es2022',
	// Obsidian provides these at runtime; bundling a second copy breaks CM6.
	external: ['obsidian', 'electron', '@codemirror/state', '@codemirror/view'],
	loader: { '.gz': 'binary' },
	outfile: 'main.js',
	minify: true,
	logLevel: 'info'
});
