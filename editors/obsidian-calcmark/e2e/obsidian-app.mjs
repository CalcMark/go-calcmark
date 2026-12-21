// Runs the built plugin inside the real Obsidian desktop app, so the tests
// see what a person sees: Obsidian's own Markdown renderer, editor and
// settings, not the fake the unit tests use.
//
// Obsidian is downloaded once from its GitHub releases into e2e/.cache.
// Linux only; in CI it runs under xvfb-run.
import { execFileSync, spawn } from 'node:child_process';
import { copyFileSync, existsSync, mkdirSync, mkdtempSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { chromium } from 'playwright-core';

export const OBSIDIAN_VERSION = process.env.OBSIDIAN_VERSION || '1.15.1';

const here = dirname(fileURLToPath(import.meta.url));
const pluginDir = join(here, '..');
const cache = join(here, '.cache');

export const sleep = (ms) => new Promise((r) => setTimeout(r, ms));

/** Returns the path of the Obsidian binary, downloading it if needed. */
export function obsidianBinary(version = OBSIDIAN_VERSION) {
	const dir = join(cache, `obsidian-${version}`);
	const bin = join(dir, 'obsidian');
	if (existsSync(bin)) return bin;
	mkdirSync(cache, { recursive: true });
	const tarball = join(cache, `obsidian-${version}.tar.gz`);
	const url = `https://github.com/obsidianmd/obsidian-releases/releases/download/v${version}/obsidian-${version}.tar.gz`;
	execFileSync('curl', ['-fsSL', '-o', tarball, url], { stdio: 'inherit' });
	execFileSync('tar', ['-xzf', tarball, '-C', cache], { stdio: 'inherit' });
	if (!existsSync(bin)) throw new Error(`no obsidian binary in ${dir}`);
	return bin;
}

/**
 * Makes a vault holding notes. With installed (the default), the built
 * plugin is already in .obsidian/plugins/calcmark/ and turned on; without,
 * the vault is a fresh one a person would install the plugin into.
 */
export function makeVault(notes, { installed = true, name = 'My notes' } = {}) {
	// Obsidian shows the folder's name as the vault's, so give it a plain one.
	const vault = join(mkdtempSync(join(tmpdir(), 'calcmark-vault-')), name);
	mkdirSync(vault);
	for (const [name, text] of Object.entries(notes)) writeFileSync(join(vault, name), text);
	if (!installed) return vault;
	const plugin = join(vault, '.obsidian', 'plugins', 'calcmark');
	mkdirSync(plugin, { recursive: true });
	for (const file of ['main.js', 'manifest.json', 'styles.css']) {
		const from = join(pluginDir, file);
		if (!existsSync(from)) throw new Error(`${file} is missing: run npm run build first`);
		copyFileSync(from, join(plugin, file));
	}
	writeFileSync(join(vault, '.obsidian', 'community-plugins.json'), JSON.stringify(['calcmark']));
	return vault;
}

/** Starts Obsidian on the vault and returns its window. */
export async function launch(vault, port = 9333) {
	// A config dir of its own, so Obsidian opens this vault and nothing else.
	const config = mkdtempSync(join(tmpdir(), 'calcmark-obsidian-config-'));
	mkdirSync(join(config, 'obsidian'), { recursive: true });
	writeFileSync(
		join(config, 'obsidian', 'obsidian.json'),
		JSON.stringify({ vaults: { e2evault: { path: vault, ts: Date.now(), open: true } } })
	);
	const { page, stop } = await start(config, port);
	// Engine panics and plugin errors show in the test output.
	page.on('console', (m) => {
		if (m.type() === 'error' || process.env.E2E_CONSOLE) console.error(`obsidian console: ${m.text()}`);
	});
	page.on('pageerror', (e) => console.error(`obsidian page error: ${e.stack ?? e}`));
	const closer = closeWith(stop, config, vault);
	if (!existsSync(join(vault, '.obsidian', 'community-plugins.json'))) return { page, close: closer };
	// A vault Obsidian hasn't seen asks whether to trust its plugins, as it
	// does for a person opening it for the first time.
	await page
		.getByRole('button', { name: 'Trust author and enable plugins' })
		.click({ timeout: 15000 })
		.catch(() => {});
	await page.waitForFunction(() => window.app.plugins.plugins.calcmark, null, { timeout: 30000 });
	// Trusting the vault is followed by more start-up work in the window; a
	// call made during it can lose its result. Let it finish.
	await sleep(3000);
	await page.waitForFunction(() => window.app?.workspace?.layoutReady && window.app.plugins.plugins.calcmark, null, {
		timeout: 30000
	});
	await focusMainWindow(page);
	return { page, close: closer };
}

function closeWith(stop, config, vault) {
	return async () => {
		await stop();
		const retry = { recursive: true, force: true, maxRetries: 5, retryDelay: 500 };
		rmSync(config, retry);
		rmSync(dirname(vault), retry);
	};
}

/** The Settings window, which Obsidian opens apart from the main one. */
export async function openSettings(page) {
	await page.evaluate(() => window.app.setting.open());
	return eventually(
		() => page.context().pages().find((p) => p !== page && p.url() === 'about:blank'),
		'the Settings window'
	);
}

export async function start(config, port, { waitForVault = true } = {}) {
	const app = spawn(
		obsidianBinary(),
		['--no-sandbox', '--disable-gpu', `--remote-debugging-port=${port}`],
		{ env: { ...process.env, XDG_CONFIG_HOME: config }, stdio: 'ignore', detached: true }
	);
	const exited = new Promise((r) => app.once('exit', r));
	const browser = await connect(port);
	const page = await mainWindow(browser, waitForVault);
	if (waitForVault) await page.waitForFunction(() => window.app?.workspace?.layoutReady, null, { timeout: 30000 });
	const stop = async () => {
		await browser.close().catch(() => {});
		try {
			process.kill(-app.pid);
		} catch {
			// already gone
		}
		await Promise.race([exited, sleep(10000)]);
	};
	return { page, stop };
}

/**
 * Obsidian opens popups (suggestions, modals) in the window that last got
 * focus. Trusting a vault opens Settings in a window of its own, and with no
 * window manager under xvfb the main window never gets a focus event back,
 * as it would when a person clicks it.
 */
export async function focusMainWindow(page) {
	await page.evaluate(() => window.dispatchEvent(new Event('focus')));
}

async function connect(port) {
	for (let i = 0; i < 60; i++) {
		try {
			return await chromium.connectOverCDP(`http://127.0.0.1:${port}`);
		} catch {
			await sleep(500);
		}
	}
	throw new Error('Obsidian did not start');
}

async function mainWindow(browser, vaultWindow = true) {
	for (let i = 0; i < 60; i++) {
		const page = browser.contexts()[0]?.pages().find((p) => !vaultWindow || p.url().includes('obsidian.md/index.html'));
		if (page) return page;
		await sleep(500);
	}
	throw new Error('no Obsidian window');
}

/** Opens a note in Reading view ('preview') or Live Preview ('live'). */
export async function openNote(page, path, mode) {
	await focusMainWindow(page);
	const want = mode === 'preview' ? 'preview' : 'source';
	// Don't hold the open's promise across the CDP call: right after start
	// Obsidian can still be settling, and the call loses its promise.
	await page.evaluate(
		({ path, mode }) => {
			const file = window.app.vault.getAbstractFileByPath(path);
			const state = mode === 'preview' ? { mode: 'preview' } : { mode: 'source', source: false };
			void window.app.workspace.getLeaf(false).openFile(file, { state });
		},
		{ path, mode }
	);
	await page.waitForFunction(
		({ path, want }) => {
			const view = window.app.workspace.activeLeaf?.view;
			return view?.file?.path === path && view.getMode?.() === want;
		},
		{ path, want },
		{ timeout: 15000 }
	);
}

/** Puts the caret at the end of the first line that starts with prefix. */
export async function caretAfter(page, prefix) {
	await page.evaluate((prefix) => {
		const ed = window.app.workspace.activeEditor.editor;
		const line = ed.getValue().split('\n').findIndex((l) => l.startsWith(prefix));
		if (line < 0) throw new Error(`no line starts with ${prefix}`);
		ed.focus();
		ed.setCursor({ line, ch: ed.getLine(line).length });
	}, prefix);
}

let screenshotOnFailure = null;

/** Saves a screenshot to e2e/.cache/failures whenever eventually() times out. */
export function screenshotFailures(page) {
	const dir = join(cache, 'failures');
	mkdirSync(dir, { recursive: true });
	screenshotOnFailure = (what) =>
		page.screenshot({ path: join(dir, `${what.replace(/[^\w]+/g, '-')}.png`) }).catch(() => {});
}

/** Polls fn until it returns a truthy value, or fails with what it last saw. */
export async function eventually(fn, what, timeout = 10000) {
	const end = Date.now() + timeout;
	let last;
	while (Date.now() < end) {
		last = await fn();
		if (last) return last;
		await sleep(200);
	}
	await screenshotOnFailure?.(what);
	throw new Error(`timed out waiting for ${what}`);
}
