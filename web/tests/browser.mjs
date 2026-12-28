// Loads the browser scripts in Node.js. They share their contents through
// globalThis instead of exporting them.
globalThis.localStorage ??= { getItem: () => null, setItem() {} };

export async function load(...names) {
	for (const name of names) await import(`../static/${name}`);
	return globalThis;
}
