// Takes the screenshots on calcmark.org's Plugins page from the real
// Obsidian app, following the install guide step by step, and writes them
// to site/static/images/obsidian/. Run it again whenever the plugin's look
// or the install steps change:
//
//   npm run build && xvfb-run -a npm run docs:screenshots
import { execFileSync } from 'node:child_process';
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { caretAfter, eventually, focusMainWindow, launch, makeVault, openNote, openSettings, screenshotFailures, sleep, start } from './obsidian-app.mjs';

const here = dirname(fileURLToPath(import.meta.url));
const zip = join(here, '..', 'dist', 'calcmark-obsidian.zip');
const out = join(here, '..', '..', '..', 'site', 'static', 'images', 'obsidian');
mkdirSync(out, { recursive: true });

const NOTE = `What a work lunch costs over a month.

\`\`\`cm
sandwich = $9
coffee = $4
lunch = sandwich + coffee
\`\`\`

I buy lunch three days a week.

\`\`\`cm
month = lunch * 3 * 4
\`\`\`
`;

/** Draws a ring around what the reader should click. */
async function ring(page, selector) {
	await page.locator(selector).first().evaluate((el) => {
		el.style.outline = '3px solid #e5484d';
		el.style.outlineOffset = '3px';
		el.style.borderRadius = '6px';
	});
}

async function clearRings(page) {
	await page.evaluate(() => document.querySelectorAll('[style*="outline"]').forEach((el) => (el.style.outline = '')));
}

/** Hides what would go stale or confuse: version numbers and pop-up notices. */
async function tidy(page) {
	await page.evaluate(() => {
		document.querySelectorAll('.setting-item-name *').forEach((el) => {
			if (/^v\d/.test(el.textContent.trim())) el.remove();
		});
		document.querySelectorAll('.notice-container').forEach((el) => el.remove());
	});
}

async function shot(page, name) {
	await tidy(page);
	await sleep(300);
	await page.screenshot({ path: join(out, `${name}.png`) });
	console.log(`wrote ${name}.png`);
}

// 1. The first screen of a fresh Obsidian, with Create new vault.
{
	const config = mkdtempSync(join(tmpdir(), 'calcmark-obsidian-config-'));
	mkdirSync(join(config, 'obsidian'), { recursive: true });
	writeFileSync(join(config, 'obsidian', 'obsidian.json'), JSON.stringify({ vaults: {} }));
	const { page, stop } = await start(config, 9333, { waitForVault: false });
	await sleep(3000);
	await ring(page, 'button:has-text("Create")');
	await shot(page, '1-create-vault');
	await stop();
	rmSync(config, { recursive: true, force: true });
}

// 2–5. Settings → Community plugins, in a vault without the plugin.
const vault = makeVault({ 'Lunch.md': NOTE }, { installed: false });
const { page, close } = await launch(vault);
screenshotFailures(page);
await page.setViewportSize({ width: 1100, height: 760 }).catch(() => {});
await ring(page, '.workspace-drawer-vault-actions .clickable-icon:last-child');
await shot(page, '2-settings-gear');
await clearRings(page);

const settings = await openSettings(page);
await settings.locator('.vertical-tab-nav-item', { hasText: 'Community plugins' }).click();
await sleep(800);
await ring(settings, 'button:has-text("Exit Restricted mode")');
await ring(settings, '.vertical-tab-nav-item.is-active');
await shot(settings, '3-restricted-mode');

await settings.getByRole('button', { name: 'Exit Restricted mode' }).click();
await sleep(1200);
await ring(settings, '[aria-label="Open plugins folder"]');
await shot(settings, '4-open-plugins-folder');
await clearRings(settings);

// The reader moves the unzipped calcmark folder into the plugins folder.
mkdirSync(join(vault, '.obsidian', 'plugins'), { recursive: true });
execFileSync('unzip', ['-q', zip, '-d', join(vault, '.obsidian', 'plugins')]);
await settings.locator('[aria-label="Reload plugins"]').click();
await eventually(async () => (await settings.locator('.vertical-tab-content').innerText()).includes('CalcMark'), 'CalcMark listed');
await sleep(800);
await ring(settings, '[aria-label="Reload plugins"]');
await ring(settings, '.checkbox-container >> nth=-1');
await shot(settings, '5-reload-and-turn-on');
await clearRings(settings);
await settings.locator('.checkbox-container').last().click();
await eventually(() => page.evaluate(() => Boolean(window.app.plugins.plugins.calcmark)), 'the plugin to load');
await sleep(1500);
await shot(settings, '6-turned-on');
await settings.close();

// 7–8. The note: Reading view with results, then editing with the book icon.
await openNote(page, 'Lunch.md', 'live');
await sleep(1500);
await ring(page, '.view-action:has(svg.lucide-book-open)');
await shot(page, '7-switch-to-reading-view');
await clearRings(page);
await openNote(page, 'Lunch.md', 'preview');
await eventually(
	async () => (await page.evaluate(() => document.querySelector('.markdown-reading-view')?.innerText ?? '')).includes('$156.00'),
	'results'
);
await sleep(800);
await shot(page, '8-results');

// 9–10. Typing in a fence: suggestions, then an error underline with its reason.
await openNote(page, 'Lunch.md', 'live');
await sleep(1000);
await caretAfter(page, 'lunch = sandwich');
await page.keyboard.press('Enter');
await page.keyboard.type('tip = lun', { delay: 60 });
await eventually(
	async () => (await page.evaluate(() => document.querySelector('.calcmark-suggestion.is-selected')?.textContent))?.startsWith('lunch'),
	'the lunch suggestion'
);
await shot(page, '9-autocomplete');
await page.keyboard.press('Enter');
await page.keyboard.type(' * 15%', { delay: 40 });
await page.keyboard.press('Enter');
await page.keyboard.type('snack = chips + 2', { delay: 40 });
const squiggle = page.locator('.calcmark-squiggle', { hasText: 'chips' }).first();
await eventually(async () => (await squiggle.count()) > 0, 'the squiggle');
const box = await squiggle.boundingBox();
await page.mouse.move(box.x + 6, box.y + box.height / 2);
await eventually(() => page.evaluate(() => document.querySelector('.calcmark-hover')?.textContent), 'the hover');
await shot(page, '10-error');
await page.mouse.move(0, 0);

// 11. The note's CalcMark settings.
await focusMainWindow(page);
await page.keyboard.press('Escape');
await ring(page, '.view-action[aria-label="CalcMark settings"]');
await shot(page, '11-settings-button');
await clearRings(page);
await page.locator('.view-action[aria-label="CalcMark settings"]').first().click();
await sleep(1000);
await page.getByText('Add a value').click();
await page.locator('.calcmark-global-row input[placeholder="name"]').last().fill('days_a_week');
await page.locator('.calcmark-global-row input[placeholder="value"]').last().fill('3');
await sleep(800);
await shot(page, '12-settings-form');
await page.keyboard.press('Escape');

// 13. The colors, in Obsidian's Settings.
const colorSettings = await openSettings(page);
await colorSettings.locator('.vertical-tab-nav-item', { hasText: 'CalcMark' }).click();
await colorSettings.locator('.calcmark-color-row').first().waitFor();
await sleep(500);
await shot(colorSettings, '13-color-settings');
await colorSettings.close();

await close();
