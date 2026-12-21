// The install guide on calcmark.org (docs/plugins), step by step, with the
// zip a CalcMark release attaches: a person with a fresh vault must end up
// with results beside their fences, without restarting Obsidian.
//
//   npm run build && xvfb-run -a npm run test:obsidian
import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import { existsSync, mkdirSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { after, before, test } from 'node:test';
import {
	caretAfter,
	eventually,
	launch,
	makeVault,
	openNote,
	openSettings,
	screenshotFailures,
	sleep
} from './obsidian-app.mjs';

const zip = join(dirname(fileURLToPath(import.meta.url)), '..', 'dist', 'calcmark-obsidian.zip');
const NOTE = '# Lunch\n\n```cm\nsandwich = $9\ncoffee = $4\nlunch = sandwich + coffee\n\n```\n';

let obsidian;
let vault;

before(async () => {
	if (!existsSync(zip)) throw new Error('dist/calcmark-obsidian.zip is missing: run npm run package first');
	vault = makeVault({ 'Lunch.md': NOTE }, { installed: false });
	obsidian = await launch(vault);
	screenshotFailures(obsidian.page);
});

after(async () => {
	await obsidian?.close();
});

test('Installing from the release zip, as the guide says, shows results and autocomplete', async () => {
	const { page } = obsidian;
	// 1. Settings → Community plugins → Exit Restricted mode.
	const settings = await openSettings(page);
	await settings.locator('.vertical-tab-nav-item', { hasText: 'Community plugins' }).click();
	await settings.getByRole('button', { name: 'Exit Restricted mode' }).click();
	await eventually(async () => (await settings.locator('[aria-label="Open plugins folder"]').count()) > 0, 'the plugins folder button');

	// 2. Unzip calcmark-obsidian.zip into the plugins folder.
	const plugins = join(vault, '.obsidian', 'plugins');
	mkdirSync(plugins, { recursive: true });
	execFileSync('unzip', ['-q', zip, '-d', plugins]);

	// 3. Reload plugins, then turn on CalcMark.
	await settings.locator('[aria-label="Reload plugins"]').click();
	// The zip's manifest carries the release's version (here the test's).
	await eventually(
		async () => (await settings.locator('.vertical-tab-content').innerText()).includes('CalcMark v0.0.0-e2e'),
		'CalcMark v0.0.0-e2e in Installed plugins'
	);
	await settings.locator('.checkbox-container').last().click();
	await eventually(() => page.evaluate(() => Boolean(window.app.plugins.plugins.calcmark)), 'the plugin to load');
	await settings.close();

	// 4. A note with a cm fence shows its results.
	await openNote(page, 'Lunch.md', 'preview');
	await eventually(
		async () => (await page.evaluate(() => document.querySelector('.markdown-reading-view')?.innerText ?? '')).includes('$13.00'),
		'lunch = $13.00 in Reading view'
	);

	// 5. Autocomplete works straight away, with no restart.
	await openNote(page, 'Lunch.md', 'live');
	await sleep(1000);
	await caretAfter(page, 'lunch = sandwich');
	await page.keyboard.press('Enter');
	await page.keyboard.type('tip = lun', { delay: 50 });
	const selected = await eventually(
		async () => {
			const text = await page.evaluate(() => document.querySelector('.calcmark-suggestion.is-selected')?.textContent);
			return text?.startsWith('lunch') && text;
		},
		'lunch to be suggested'
	);
	assert.match(selected, /\$13/);
});
