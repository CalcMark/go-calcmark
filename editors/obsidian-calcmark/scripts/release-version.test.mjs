import { describe, it, expect } from 'vitest';
import { pluginVersion, stampManifest } from './release-version.mjs';

// Each CalcMark release ships the plugin with the engine's version.
describe('pluginVersion', () => {
	it('drops the v from a release tag', () => {
		expect(pluginVersion('v2.9.0')).toBe('2.9.0');
		expect(pluginVersion('v3.0.0-rc.1')).toBe('3.0.0-rc.1');
	});

	it('refuses anything that is not a release tag', () => {
		expect(() => pluginVersion('obsidian-v0.1.0')).toThrow(/not a release tag/);
		expect(() => pluginVersion('')).toThrow(/not a release tag/);
	});
});

describe('stampManifest', () => {
	it('sets the version and keeps every other field', () => {
		const out = JSON.parse(stampManifest('{"id":"calcmark","version":"0.2.0","minAppVersion":"1.4.0"}', '2.9.0'));
		expect(out).toEqual({ id: 'calcmark', version: '2.9.0', minAppVersion: '1.4.0' });
	});
});
