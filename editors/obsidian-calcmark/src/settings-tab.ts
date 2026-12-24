import { PluginSettingTab, Setting, type App } from 'obsidian';
import { COLOR_KINDS, type ColorChoice } from './colors';
import type { Fence, TokenKind } from './fences';
import type CalcMarkPlugin from './main';
import { renderFence } from './render';

/** Each part's name, an example, and what its picker shows until a color is picked. */
const PARTS: Record<TokenKind, { name: string; desc: string; shown: string }> = {
	definition: { name: 'Definitions', desc: 'A light tint behind a name where it gets its value.', shown: '#22a06b' },
	variable: { name: 'Variables', desc: 'A name where it is used, such as coffee.', shown: '#1f9d3a' },
	function: { name: 'Functions', desc: 'Named functions, such as avg and compound.', shown: '#8e5fc7' },
	keyword: { name: 'Keywords', desc: 'Words with a meaning in CalcMark, such as over and napkin.', shown: '#8e5fc7' }
};

/** A fence with every colored part in it, drawn above the pickers. */
export const SAMPLE: Fence = {
	index: 0,
	ordinal: 0,
	line: 1,
	lines: [
		{ source: 'coffee = $4', result: '$4.00' },
		{ source: 'usual = avg(coffee, $9) as napkin', result: '~$6.50' }
	],
	tokens: [
		[{ text: 'coffee', kind: 'definition' }, { text: ' = $4' }],
		[
			{ text: 'usual', kind: 'definition' },
			{ text: ' = ' },
			{ text: 'avg', kind: 'function' },
			{ text: '(' },
			{ text: 'coffee', kind: 'variable' },
			{ text: ', $9) ' },
			{ text: 'as', kind: 'keyword' },
			{ text: ' ' },
			{ text: 'napkin', kind: 'keyword' }
		]
	]
};

/** Settings → CalcMark: the colors used in every note. */
export class ColorSettingsTab extends PluginSettingTab {
	constructor(
		app: App,
		private readonly calcmark: CalcMarkPlugin
	) {
		super(app, calcmark);
	}

	display(): void {
		const el = this.containerEl;
		el.empty();
		new Setting(el)
			.setName('Colors in cm fences')
			.setDesc('A color you pick is used in both light and dark themes. The default colors adjust to the theme.')
			.setHeading();
		renderFence(el.createDiv({ cls: 'calcmark-color-sample' }), '', SAMPLE);
		for (const kind of COLOR_KINDS) this.addRow(el, kind);
	}

	private addRow(el: HTMLElement, kind: TokenKind): void {
		const { name, desc, shown } = PARTS[kind];
		const choice = this.calcmark.colors[kind];
		const setting = new Setting(el).setName(name).setDesc(desc).setClass('calcmark-color-row');
		if (choice.on) {
			if (choice.color) {
				setting.addExtraButton((b) =>
					b
						.setIcon('rotate-ccw')
						.setTooltip('Use the default color')
						.onClick(() => this.choose(kind, { on: true }, true))
				);
			}
			setting.addColorPicker((c) =>
				c.setValue(choice.color ?? shown).onChange((color) => this.choose(kind, { on: true, color }, !choice.color))
			);
		}
		setting.addToggle((t) => t.setValue(choice.on).onChange((on) => this.choose(kind, { ...this.calcmark.colors[kind], on }, true)));
	}

	/** Saves one choice; redraws the tab when its controls change with it. */
	private async choose(kind: TokenKind, choice: ColorChoice, redraw: boolean): Promise<void> {
		await this.calcmark.setColors({ ...this.calcmark.colors, [kind]: choice });
		if (redraw) this.display();
	}
}
