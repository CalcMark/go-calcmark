import type { Engine } from './engine';

/**
 * A note's CalcMark settings as the settings panel edits them. They live
 * under the note's `calcmark:` frontmatter key (spec/document/
 * frontmatter_registry.go); older notes may have them at the top level.
 */
export interface GlobalRow {
	name: string;
	value: string;
}

export interface RateRow {
	from: string;
	to: string;
	rate: string;
}

export interface NoteSettings {
	globals: GlobalRow[];
	exchange: RateRow[];
	convertTo: string;
	scale: string;
	fiscalYearStarts: string;
	calendarYearOffset: string;
	volume: string;
	mass: string;
	ton: string;
	/** Keys set in a form the panel can't show (a scale map, say): left as they are. */
	keptAsWritten: string[];
}

/** Every key the panel reads, in the order the registry lists them. */
const KEYS = ['exchange', 'globals', 'scale', 'convert_to', 'measurement', 'fiscal_year_starts', 'calendar_year_offset'] as const;

type Frontmatter = Record<string, unknown>;

const isMap = (v: unknown): v is Record<string, unknown> => typeof v === 'object' && v !== null && !Array.isArray(v);
const text = (v: unknown): string => (v === undefined || v === null ? '' : String(v));

/** The CalcMark keys of a frontmatter object, namespaced keys winning. Pure. */
function calcmarkKeys(fm: Frontmatter | undefined): Frontmatter {
	if (!fm) return {};
	const legacy: Frontmatter = {};
	for (const key of KEYS) if (key in fm) legacy[key] = fm[key];
	return { ...legacy, ...(isMap(fm.calcmark) ? fm.calcmark : {}) };
}

/** Reads a note's settings from its frontmatter. Pure. */
export function readSettings(fm: Frontmatter | undefined): NoteSettings {
	const cm = calcmarkKeys(fm);
	const kept: string[] = [];
	const globals = isMap(cm.globals) ? Object.entries(cm.globals).map(([name, value]) => ({ name, value: text(value) })) : [];
	const exchange = isMap(cm.exchange)
		? Object.entries(cm.exchange).map(([pair, rate]) => {
				const [from = '', to = ''] = pair.split('_');
				return { from, to, rate: text(rate) };
			})
		: [];
	let scale = '';
	if (isMap(cm.scale)) kept.push('scale');
	else scale = text(cm.scale);
	let convertTo = '';
	if (isMap(cm.convert_to)) kept.push('convert_to');
	else convertTo = text(cm.convert_to);
	const measurement = isMap(cm.measurement) ? cm.measurement : {};
	return {
		globals,
		exchange,
		convertTo,
		scale,
		fiscalYearStarts: text(cm.fiscal_year_starts),
		calendarYearOffset: text(cm.calendar_year_offset),
		volume: text(measurement.volume),
		mass: text(measurement.mass),
		ton: text(measurement.ton),
		keptAsWritten: kept
	};
}

/** A plain number stays a YAML number; anything else is a string. Pure. */
function yamlValue(value: string): string | number {
	const v = value.trim();
	return /^-?\d+(\.\d+)?$/.test(v) ? Number(v) : v;
}

/**
 * Writes settings into a frontmatter object in place (as Obsidian's
 * processFrontMatter hands it over): everything under `calcmark:`, empty
 * settings removed, top-level legacy copies of these keys dropped, and
 * every other key, CalcMark's or the note's own, left alone.
 */
export function writeSettings(fm: Frontmatter, s: NoteSettings): void {
	const cm: Frontmatter = isMap(fm.calcmark) ? { ...fm.calcmark } : {};
	for (const key of KEYS) {
		if (key in fm && !(key in cm)) cm[key] = fm[key];
		delete fm[key];
	}
	const set = (key: string, value: unknown, keep: boolean) => {
		if (keep) cm[key] = value;
		else delete cm[key];
	};
	const globals = Object.fromEntries(s.globals.filter((g) => g.name.trim()).map((g) => [g.name.trim(), yamlValue(g.value)]));
	set('globals', globals, Object.keys(globals).length > 0);
	const exchange = Object.fromEntries(
		s.exchange.filter((r) => r.from.trim() && r.to.trim() && r.rate.trim()).map((r) => [`${r.from.trim().toUpperCase()}_${r.to.trim().toUpperCase()}`, yamlValue(r.rate)])
	);
	set('exchange', exchange, Object.keys(exchange).length > 0);
	if (!s.keptAsWritten.includes('scale')) set('scale', yamlValue(s.scale), s.scale.trim() !== '');
	if (!s.keptAsWritten.includes('convert_to')) set('convert_to', s.convertTo, s.convertTo !== '');
	set('fiscal_year_starts', s.fiscalYearStarts.trim(), s.fiscalYearStarts.trim() !== '');
	set('calendar_year_offset', s.calendarYearOffset, s.calendarYearOffset !== '' && s.fiscalYearStarts.trim() !== '');
	const oldMeasurement = isMap(cm.measurement) ? cm.measurement : {};
	const measurement: Frontmatter = { ...oldMeasurement };
	for (const [axis, value] of [['volume', s.volume], ['mass', s.mass], ['ton', s.ton]] as const) {
		if (value) measurement[axis] = value;
		else delete measurement[axis];
	}
	set('measurement', measurement, Object.keys(measurement).length > 0);
	if (Object.keys(cm).length > 0) fm.calcmark = cm;
	else delete fm.calcmark;
}

const NAME = /^[A-Za-z_][A-Za-z0-9_]*$/;

/** What CalcMark reads a global's value as, or why it can't. */
export interface GlobalCheck {
	reads?: string;
	problem?: string;
}

/** Checks one global with the engine, the way a note would use it. */
export function checkGlobal(engine: Engine, name: string, value: string): GlobalCheck {
	const n = name.trim();
	if (!n) return {};
	if (!NAME.test(n)) return { problem: 'Names use letters, digits and _ and start with a letter, like hourly_rate.' };
	if (!value.trim()) return { problem: 'Give it a value, like $20 or 12 months.' };
	const note = `---\ncalcmark:\n  globals:\n    ${n}: ${JSON.stringify(value.trim())}\n---\n\`\`\`cm\n@globals.${n}\n\`\`\`\n`;
	const { fences, error } = engine.fenceResults(note);
	const line = fences[0]?.lines[0];
	if (line?.result) return { reads: line.result };
	const problem = line?.error ?? error ?? 'CalcMark can’t read this value.';
	// The engine names the global; the panel already shows it beside the row.
	return { problem: problem.replace(new RegExp(`^@?(globals\\.)?${n}: `), '') };
}
