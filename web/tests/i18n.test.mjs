import assert from 'node:assert/strict';
import { readFile } from 'node:fs/promises';
import { test } from 'node:test';
import { load } from './browser.mjs';

const { translations } = await load('i18n.js');
const read = (path) => readFile(new URL(path, import.meta.url), 'utf8');

test('both languages have the same texts', () => {
	assert.deepEqual(
		Object.keys(translations.es).sort(),
		Object.keys(translations.en).sort(),
	);
});

test('the page only uses texts that exist', async () => {
	const html = await read('../static/index.html');
	const keys = [...html.matchAll(/data-i18n="(\w+)"/g)].map(([, key]) => key);
	assert.ok(keys.length > 0);
	for (const key of keys) assert.ok(key in translations.en, key);
});

test('every error of the server that players can see has a text', async () => {
	// These can only come from a page that does not follow the protocol, or
	// need no explanation
	const ignored = [
		'INVALID_MESSAGE',
		'ALREADY_IN_ROOM',
		'NOT_HOST',
		'GAME_FINISHED',
	];
	const go = await read('../../internal/rooms/messages.go');
	const codes = [...go.matchAll(/\berr[A-Z]\w+\s+= "(\w+)"/g)].map(([, c]) =>
		c
	);
	assert.ok(codes.length > ignored.length);
	for (const code of codes) {
		if (ignored.includes(code)) continue;
		assert.ok(`error_${code}` in translations.en, code);
	}
});

test('the time between automatic draws matches the server', async () => {
	const html = await read('../static/index.html');
	const go = await read('../../internal/rooms/limits.go');
	const input = html.match(/<input[^>]*id="autoSeconds"[^>]*>/)[0];
	for (const limit of ['min', 'max']) {
		const [, seconds] = go.match(
			new RegExp(`${limit}AutoSeconds = (\\d+)`),
		);
		assert.match(input, new RegExp(`${limit}="${seconds}"`));
		for (const { autoSeconds } of Object.values(translations)) {
			assert.match(autoSeconds, new RegExp(`\\b${seconds}\\b`));
		}
	}
});

test('the length of the names matches the server', async () => {
	const html = await read('../static/index.html');
	const go = await read('../../internal/rooms/guests.go');
	const [, length] = go.match(/maxNameLength\s+= (\d+)/);
	const input = html.match(/<input[^>]*id="playerName"[^>]*>/)[0];
	assert.match(input, new RegExp(`maxlength="${length}"`));
});

test('the page does not load anything from other sites', async () => {
	for (const name of ['index.html', 'styles.css']) {
		const text = await read(`../static/${name}`);
		assert.doesNotMatch(text, /(src|href)=["']?(https?:)?\/\//, name);
		assert.doesNotMatch(text, /(@import|url\(["']?(https?:)?\/\/)/, name);
	}
});
