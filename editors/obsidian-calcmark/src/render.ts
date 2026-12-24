import { lineTokens, type Fence } from './fences';

function add<K extends keyof HTMLElementTagNameMap>(
	parent: HTMLElement,
	tag: K,
	className?: string,
	text?: string
): HTMLElementTagNameMap[K] {
	const el = document.createElement(tag);
	if (className) el.className = className;
	if (text !== undefined) el.textContent = text;
	parent.appendChild(el);
	return el;
}

/**
 * Renders one fence into el: its lines with results beside them, or the
 * source as plain code (with the reason) when there are none. Text only:
 * nothing from the note is parsed as HTML.
 */
export function renderFence(el: HTMLElement, source: string, fence: Fence | null, error?: string): void {
	el.replaceChildren();
	const wrap = add(el, 'div', 'calcmark-fence');
	if (!fence) {
		add(add(wrap, 'pre'), 'code', 'language-cm', source);
		if (error) add(wrap, 'p', 'calcmark-error', error);
		return;
	}
	const table = add(wrap, 'table', 'calcmark-lines');
	fence.lines.forEach((line, i) => {
		const row = add(table, 'tr', 'calcmark-line');
		if (line.blank) row.classList.add('calcmark-blank');
		const code = add(add(row, 'td', 'calcmark-source'), 'code');
		for (const token of lineTokens(fence, i)) {
			if (token.kind) add(code, 'span', `calcmark-${token.kind}`, token.text);
			else code.append(token.text);
		}
		const result = add(row, 'td', 'calcmark-result');
		if (line.result) add(result, 'span', 'calcmark-value', line.result);
		if (line.error) add(result, 'span', 'calcmark-error', line.error);
	});
	if (fence.error) add(wrap, 'p', 'calcmark-error', fence.error);
}
