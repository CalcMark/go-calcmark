const OPENER = /^ {0,3}(`{3,}|~{3,})\s*(cm|calcmark)\s*$/;
const ANY_OPENER = /^ {0,3}(`{3,}|~{3,})/;

/**
 * The 0-based lines inside closed ```cm / ```calcmark fences: the lines
 * CalcMark calculates in an embedded note. Pure; O(lines).
 */
export function calcLines(text: string): Set<number> {
	const lines = text.split('\n');
	const inside = new Set<number>();
	let i = 0;
	while (i < lines.length) {
		const open = ANY_OPENER.exec(lines[i]);
		if (!open) {
			i++;
			continue;
		}
		const fence = open[1];
		const isCalc = OPENER.test(lines[i]);
		const close = lines.findIndex(
			(line, j) => j > i && line.trim().startsWith(fence[0].repeat(fence.length)) && /^[`~]+$/.test(line.trim())
		);
		if (close === -1) break; // an unclosed fence runs to the end
		if (isCalc) for (let j = i + 1; j < close; j++) inside.add(j);
		i = close + 1;
	}
	return inside;
}
