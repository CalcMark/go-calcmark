import { Modal, Setting, type App, type TFile } from 'obsidian';
import type { Engine } from './engine';
import { checkGlobal, readSettings, writeSettings, type NoteSettings } from './settings';

const MONTHS = ['January', 'February', 'March', 'April', 'May', 'June', 'July', 'August', 'September', 'October', 'November', 'December'];

/**
 * A form for one note's CalcMark settings: values (globals), exchange
 * rates, unit conversion and the rest of `calcmark:`. Saves through
 * Obsidian's frontmatter API, so the rest of the frontmatter is untouched.
 */
export class SettingsModal extends Modal {
	private settings: NoteSettings;

	constructor(
		app: App,
		private readonly file: TFile,
		private readonly engine: Engine
	) {
		super(app);
		this.settings = readSettings(app.metadataCache.getFileCache(file)?.frontmatter);
	}

	onOpen(): void {
		this.titleEl.setText('CalcMark settings');
		this.modalEl.addClass('calcmark-settings');
		this.render();
	}

	onClose(): void {
		this.contentEl.empty();
	}

	private render(): void {
		const el = this.contentEl;
		el.empty();
		const s = this.settings;

		el.createEl('h3', { text: 'Values' });
		el.createEl('p', { cls: 'setting-item-description', text: 'Names any fence can use as @globals.name, such as rate = $20 or start = Jan 3, 2027.' });
		s.globals.forEach((row, i) => {
			const setting = new Setting(el).setClass('calcmark-global-row');
			const status = createDiv({ cls: 'calcmark-reads' });
			const check = () => {
				const result = checkGlobal(this.engine, row.name, row.value);
				status.empty();
				status.toggleClass('calcmark-reads-problem', !!result.problem);
				status.setText(result.problem ?? (result.reads ? `reads as ${result.reads}` : ''));
			};
			setting.addText((t) => t.setPlaceholder('name').setValue(row.name).onChange((v) => ((row.name = v), check())));
			setting.addText((t) => t.setPlaceholder('value').setValue(row.value).onChange((v) => ((row.value = v), check())));
			setting.addExtraButton((b) => b.setIcon('x').setTooltip('Remove').onClick(() => (s.globals.splice(i, 1), this.render())));
			setting.infoEl.appendChild(status);
			check();
		});
		new Setting(el).addButton((b) => b.setButtonText('Add a value').onClick(() => (s.globals.push({ name: '', value: '' }), this.render())));

		el.createEl('h3', { text: 'Exchange rates' });
		s.exchange.forEach((row, i) => {
			new Setting(el)
				.setClass('calcmark-rate-row')
				.setDesc('1 FROM = rate TO')
				.addText((t) => t.setPlaceholder('USD').setValue(row.from).onChange((v) => (row.from = v)))
				.addText((t) => t.setPlaceholder('EUR').setValue(row.to).onChange((v) => (row.to = v)))
				.addText((t) => t.setPlaceholder('0.92').setValue(row.rate).onChange((v) => (row.rate = v)))
				.addExtraButton((b) => b.setIcon('x').setTooltip('Remove').onClick(() => (s.exchange.splice(i, 1), this.render())));
		});
		new Setting(el).addButton((b) => b.setButtonText('Add a rate').onClick(() => (s.exchange.push({ from: '', to: '', rate: '' }), this.render())));

		el.createEl('h3', { text: 'Units' });
		if (!s.keptAsWritten.includes('convert_to')) {
			new Setting(el)
				.setName('Show results in')
				.setDesc('Convert every result to one unit system.')
				.addDropdown((d) => d.addOptions({ '': 'As written', si: 'Metric (SI)', imperial: 'Imperial' }).setValue(s.convertTo).onChange((v) => (s.convertTo = v)));
		}
		if (!s.keptAsWritten.includes('scale')) {
			new Setting(el)
				.setName('Scale')
				.setDesc('Multiply every quantity, for example 2 to double a recipe.')
				.addText((t) => t.setPlaceholder('1').setValue(s.scale).onChange((v) => (s.scale = v)));
		}
		new Setting(el).setName('Gallons and pints').addDropdown((d) => d.addOptions({ '': 'Default (US)', us: 'US', imperial: 'Imperial' }).setValue(s.volume).onChange((v) => (s.volume = v)));
		new Setting(el).setName('Ounces').addDropdown((d) => d.addOptions({ '': 'Default (standard)', standard: 'Standard', troy: 'Troy' }).setValue(s.mass).onChange((v) => (s.mass = v)));
		new Setting(el).setName('Tons').addDropdown((d) => d.addOptions({ '': 'Default (short)', short: 'Short', long: 'Long', metric: 'Metric' }).setValue(s.ton).onChange((v) => (s.ton = v)));

		el.createEl('h3', { text: 'Fiscal year' });
		new Setting(el)
			.setName('Starts in')
			.addDropdown((d) => d.addOptions({ '': 'January (calendar year)', ...Object.fromEntries(MONTHS.slice(1).map((m) => [m, m])) }).setValue(s.fiscalYearStarts).onChange((v) => (s.fiscalYearStarts = v, this.render())));
		if (s.fiscalYearStarts) {
			new Setting(el)
				.setName('FY label is the year it')
				.addDropdown((d) => d.addOptions({ '': 'Ends in (default)', before: 'Ends in', after: 'Starts in' }).setValue(s.calendarYearOffset).onChange((v) => (s.calendarYearOffset = v)));
		}
		if (s.keptAsWritten.length) {
			el.createEl('p', { cls: 'setting-item-description', text: `Edit ${s.keptAsWritten.join(' and ')} in the note's source; this panel leaves them as written.` });
		}

		new Setting(el)
			.addButton((b) => b.setButtonText('Cancel').onClick(() => this.close()))
			.addButton((b) => b.setButtonText('Save').setCta().onClick(() => void this.save()));
	}

	private async save(): Promise<void> {
		await this.app.fileManager.processFrontMatter(this.file, (fm) => writeSettings(fm, this.settings));
		this.close();
	}
}
