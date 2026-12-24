import type { TokenKind } from './fences';

/** Whether a part of a line is colored, and the color picked for it, if any. */
export interface ColorChoice {
	on: boolean;
	/** #rrggbb; absent means the default, which follows the theme's text. */
	color?: string;
}

export type Colors = Record<TokenKind, ColorChoice>;

export const DEFAULT_COLORS: Colors = {
	definition: { on: true },
	variable: { on: true },
	function: { on: true },
	keyword: { on: true }
};

export const COLOR_KINDS = Object.keys(DEFAULT_COLORS) as TokenKind[];

/** Obsidian's color picker gives #rrggbb. Nothing else goes into the CSS. */
const HEX = /^#[0-9a-f]{6}$/i;

function readChoice(saved: unknown): ColorChoice {
	const { on, color } = (saved ?? {}) as { on?: unknown; color?: unknown };
	return { on: on !== false, ...(typeof color === 'string' && HEX.test(color) ? { color } : {}) };
}

/** The color choices in the plugin's saved data, with defaults for the rest. Pure. */
export function readColors(data: unknown): Colors {
	const saved = ((data as { colors?: unknown } | null)?.colors ?? {}) as Partial<Record<TokenKind, unknown>>;
	return Object.fromEntries(COLOR_KINDS.map((kind) => [kind, readChoice(saved[kind])])) as unknown as Colors;
}

function declarations(kind: TokenKind, { on, color }: ColorChoice): string[] {
	const name = `--calcmark-${kind}-color`;
	if (!on) {
		if (kind === 'definition') return [`${name}: transparent;`];
		return [`${name}: currentcolor;`, ...(kind === 'function' ? ['--calcmark-function-weight: normal;'] : [])];
	}
	if (!color) return [];
	// A definition's color goes behind its text, so it is only a tint.
	return [`${name}: ${kind === 'definition' ? `color-mix(in srgb, ${color} 25%, transparent)` : color};`];
}

/**
 * CSS that sets the variables styles.css reads, for the choices that differ
 * from the defaults. Pure.
 */
export function colorCss(colors: Colors): string {
	const css = COLOR_KINDS.flatMap((kind) => declarations(kind, colors[kind]));
	return css.length ? `body { ${css.join(' ')} }` : '';
}
