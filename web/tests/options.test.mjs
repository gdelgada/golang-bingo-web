import assert from 'node:assert/strict';
import { test } from 'node:test';
import { load } from './browser.mjs';

const { gameOptions, i18n, parseOptions, pickVoice } = await load(
	'i18n.js',
	'options.js',
);
const allOff = { voice: false, bigNumber: false, vibration: false };

test('parseOptions: everything is off by default', () => {
	assert.deepEqual(parseOptions(null), allOff);
});

test('parseOptions: ignores corrupt or unknown data', () => {
	for (const json of ['{', 'null', '3', '[]', '{"voice":"yes","x":true}']) {
		assert.deepEqual(parseOptions(json), allOff, json);
	}
	assert.deepEqual(parseOptions('{"voice":true}'), {
		...allOff,
		voice: true,
	});
});

test('pickVoice: prefers Spanish from Spain', () => {
	const voices = [{ lang: 'en-GB' }, { lang: 'es-MX' }, { lang: 'es-ES' }];
	assert.equal(pickVoice(voices, 'es-ES')?.lang, 'es-ES');
	assert.equal(pickVoice([{ lang: 'es_ES' }], 'es-ES')?.lang, 'es_ES');
});

test('pickVoice: falls back to the same language only', () => {
	const voices = [{ lang: 'en-US' }, { lang: 'es-MX' }];
	assert.equal(pickVoice(voices, 'es-ES')?.lang, 'es-MX');
	assert.equal(pickVoice([{ lang: 'fr-FR' }], 'es-ES'), null);
});

test('announceBall: follows the options and the language', () => {
	const spoken = [];
	const vibrations = [];
	globalThis.speechSynthesis = {
		getVoices: () => [],
		cancel() {},
		speak: ({ text, lang }) => spoken.push({ text, lang }),
	};
	globalThis.SpeechSynthesisUtterance = class {
		constructor(text) {
			this.text = text;
		}
	};
	navigator.vibrate = (ms) => vibrations.push(ms);

	gameOptions.values = { ...allOff };
	gameOptions.announceBall(7);
	assert.deepEqual([spoken.length, vibrations.length], [0, 0]);

	gameOptions.values = { ...allOff, voice: true };
	i18n.currentLanguage = 'es';
	gameOptions.announceBall(45);
	i18n.currentLanguage = 'en';
	gameOptions.announceBall(46);
	assert.deepEqual(spoken, [
		{ text: '45', lang: 'es-ES' },
		{ text: '46', lang: 'en-GB' },
	]);
	assert.equal(vibrations.length, 0);

	gameOptions.values = { ...allOff, vibration: true };
	gameOptions.announceBall(8);
	assert.deepEqual([spoken.length, vibrations.length], [2, 1]);
});
