// What a person must see when they use CalcMark in Obsidian. Each test runs
// the built plugin (main.js) inside the real Obsidian app.
//
//   npm run build && xvfb-run -a npm run test:obsidian
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { after, before, test } from 'node:test';
import { caretAfter, eventually, launch, makeVault, openNote, screenshotFailures, sleep } from './obsidian-app.mjs';

const TRIP = `---
tags:
  - travel
calcmark:
  globals:
    gas_price: $3.40/gallon
    trip_miles: 1200 miles
---

# Road trip

\`\`\`cm
mpg = 32 miles/gallon
fuel = @globals.trip_miles / mpg
fuel_cost = fuel * @globals.gas_price
\`\`\`

Some prose, and a code block that stays code:

\`\`\`python
print("not calcmark")
\`\`\`

\`\`\`calcmark
hotel = 3 * $140
total = fuel_cost + hotel
\`\`\`
`;

const EMPTY_FENCE = '# Scratch\n\n```cm\nlunch = $12\n\n```\n';

let obsidian;
let vault;

before(async () => {
	vault = makeVault({ 'Trip.md': TRIP, 'Scratch.md': EMPTY_FENCE, 'Errors.md': EMPTY_FENCE, 'Times.md': EMPTY_FENCE + '\nplain\n' });
	obsidian = await launch(vault);
	screenshotFailures(obsidian.page);
});

after(async () => {
	await obsidian?.close();
});

const readingText = (page) => page.evaluate(() => document.querySelector('.markdown-reading-view')?.innerText ?? '');
const editorText = (page) => page.evaluate(() => document.querySelector('.markdown-source-view')?.innerText ?? '');

test('Reading view shows results beside every fence, with one shared scope', async () => {
	const { page } = obsidian;
	await openNote(page, 'Trip.md', 'preview');
	// fuel = 1200 miles / 32 mpg; fuel_cost = 37.5 gal * $3.40; total uses
	// fuel_cost from the fence above.
	const text = await eventually(async () => {
		const t = await readingText(page);
		return t.includes('$547.50') && t;
	}, 'the second fence to show total = $547.50');
	assert.match(text, /37\.5 gal/);
	assert.match(text, /\$127\.50/);
	assert.match(text, /\$420\.00/);
	// A non-CalcMark fence stays an ordinary code block.
	assert.match(text, /print\("not calcmark"\)/);
	assert.equal(await page.locator('.markdown-reading-view .calcmark-fence').count(), 2);
});

test('Live Preview shows the same results', async () => {
	const { page } = obsidian;
	await openNote(page, 'Trip.md', 'live');
	await eventually(async () => (await editorText(page)).includes('$547.50'), 'Live Preview results');
});

test('Editing an earlier fence updates the results of later fences', async () => {
	const { page } = obsidian;
	await openNote(page, 'Trip.md', 'live');
	await eventually(async () => (await editorText(page)).includes('$547.50'), 'results before the edit');
	await caretAfter(page, 'mpg = 32');
	// "32 miles/gallon" becomes "40 miles/gallon": fuel 30 gal, $102.00, total $522.00.
	await page.evaluate(() => {
		const ed = window.app.workspace.activeEditor.editor;
		const { line } = ed.getCursor();
		ed.setCursor({ line, ch: 'mpg = '.length + 2 });
	});
	await page.keyboard.press('Backspace');
	await page.keyboard.press('Backspace');
	await page.keyboard.type('40');
	// Move the caret out of the fences so Live Preview renders them.
	await caretAfter(page, '# Road trip');
	await eventually(async () => (await editorText(page)).includes('$522.00'), 'total to become $522.00');
	await openNote(page, 'Trip.md', 'preview');
	await eventually(async () => (await readingText(page)).includes('$522.00'), 'Reading view to show $522.00');
	assert.doesNotMatch(await readingText(page), /\$547\.50/);
});

test('Typing in a fence suggests names defined above, and Enter inserts one', async () => {
	const { page } = obsidian;
	await openNote(page, 'Scratch.md', 'live');
	await sleep(1000);
	await caretAfter(page, 'lunch = $12');
	await page.keyboard.press('Enter');
	await page.keyboard.type('dinner = lu', { delay: 50 });
	// Wait until the list has caught up with "lu" and offers lunch first.
	const selected = await eventually(
		() => page.evaluate(() => document.querySelector('.calcmark-suggestion.is-selected')?.textContent),
		'the suggestion list'
	);
	await eventually(
		async () => (await page.evaluate(() => document.querySelector('.calcmark-suggestion.is-selected')?.textContent))?.startsWith('lunch'),
		`lunch to be the selected suggestion (first was ${selected})`
	);
	await page.keyboard.press('Enter');
	const line = await page.evaluate(() => {
		const ed = window.app.workspace.activeEditor.editor;
		return ed.getLine(ed.getCursor().line);
	});
	assert.equal(line.trim(), 'dinner = lunch');
});

test('An undefined name is underlined, and hovering shows why', async () => {
	const { page } = obsidian;
	await openNote(page, 'Errors.md', 'live');
	await sleep(1000);
	await caretAfter(page, 'lunch = $12');
	await page.keyboard.press('Enter');
	await page.keyboard.type('snack = nope + 1', { delay: 30 });
	const squiggle = page.locator('.calcmark-squiggle', { hasText: 'nope' }).first();
	await eventually(async () => (await squiggle.count()) > 0, 'a squiggle under "nope"');
	const box = await squiggle.boundingBox();
	await page.mouse.move(box.x + 4, box.y + box.height / 2);
	const hover = await eventually(
		() => page.evaluate(() => document.querySelector('.calcmark-hover')?.textContent),
		'the hover message'
	);
	assert.match(hover, /nope/);
});

test('The settings form saves values under calcmark: and keeps other frontmatter', async () => {
	const { page } = obsidian;
	await openNote(page, 'Trip.md', 'live');
	await sleep(1000);
	await page.locator('.view-action[aria-label="CalcMark settings"]').first().click();
	const values = page.locator('.calcmark-global-row input[placeholder="value"]');
	await eventually(async () => (await values.count()) === 2, 'two value rows');
	// A value CalcMark can't read is flagged as you type.
	await values.nth(0).fill('3rd of Jan');
	await eventually(
		async () => /can't|cannot|not/i.test((await page.locator('.calcmark-reads').nth(0).textContent()) ?? ''),
		'the bad value to be flagged'
	);
	await values.nth(0).fill('$3.10/gallon');
	await page.getByText('Add a value').click();
	await page.locator('.calcmark-global-row input[placeholder="name"]').nth(2).fill('travellers');
	await page.locator('.calcmark-global-row input[placeholder="value"]').nth(2).fill('2');
	await page.getByRole('button', { name: 'Save' }).click();
	const saved = await eventually(() => {
		const text = readFileSync(`${vault}/Trip.md`, 'utf8');
		return text.includes('travellers') && text;
	}, 'the note to be saved');
	const frontmatter = saved.split('---')[1];
	assert.match(frontmatter, /calcmark:\n\s+globals:\n[\s\S]*gas_price: \$3\.10\/gallon/);
	assert.match(frontmatter, /travellers: 2/);
	assert.match(frontmatter, /tags:\n\s+- travel/);
	// The body is untouched.
	assert.ok(saved.includes('mpg = 40 miles/gallon') || saved.includes('mpg = 32 miles/gallon'));
});

// Obsidian pairs * as Markdown emphasis, even inside a code fence: typing
// "2 * 3" gives "2 * 3*". In a cm fence * is multiplication.
test('Typing * in a fence inserts one *, and prose still pairs it', async () => {
	const { page } = obsidian;
	await openNote(page, 'Times.md', 'live');
	await sleep(1000);
	await caretAfter(page, 'lunch = $12');
	await page.keyboard.press('Enter');
	await page.keyboard.type('x = 2 * 3', { delay: 40 });
	await caretAfter(page, 'plain');
	await page.keyboard.press('Enter');
	await page.keyboard.type('*', { delay: 40 });
	const lines = await page.evaluate(() => window.app.workspace.activeEditor.editor.getValue().split('\n'));
	assert.ok(lines.includes('x = 2 * 3'), `fence lines were ${JSON.stringify(lines)}`);
	// Outside the fence Obsidian's own pairing is untouched.
	assert.ok(lines.includes('**'), `prose lines were ${JSON.stringify(lines)}`);
});
