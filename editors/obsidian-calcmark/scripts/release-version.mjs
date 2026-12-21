const SEMVER = /^v?(\d+\.\d+\.\d+(?:-[0-9A-Za-z.-]+)?)$/;

/** The plugin version for a CalcMark release tag: "v2.9.0" gives "2.9.0". */
export function pluginVersion(tag) {
	const match = SEMVER.exec(tag.trim());
	if (!match) throw new Error(`not a release tag: "${tag}" (want vX.Y.Z)`);
	return match[1];
}

/** manifest.json's text with its version set, other fields untouched. */
export function stampManifest(text, version) {
	return JSON.stringify({ ...JSON.parse(text), version }, null, '\t') + '\n';
}
