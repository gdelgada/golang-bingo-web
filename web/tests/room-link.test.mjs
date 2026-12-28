import assert from 'node:assert/strict';
import { test } from 'node:test';
import { load } from './browser.mjs';

const { roomLink } = await load('room-link.js');

test('reads back the code it creates', () => {
	const link = roomLink.create('https://bingo.example', 'ABC234');
	assert.equal(link, 'https://bingo.example/#room=ABC234');
	assert.equal(roomLink.parseCode(new URL(link).hash), 'ABC234');
	assert.equal(roomLink.parseCode('#room=abc234'), 'ABC234');
});

test('ignores anything that is not a room code', () => {
	const hashes = ['', '#', '#room=', '#room=ABC', '#room=ABC2345', '#ABC234'];
	for (const hash of [...hashes, '#room=<b>x</', '#x&room=ABC234']) {
		assert.equal(roomLink.parseCode(hash), null, hash);
	}
});

test('detects addresses that other devices cannot open', () => {
	for (const host of ['localhost', '127.0.0.1', '[::1]', 'a.localhost']) {
		assert.equal(roomLink.isLocalOnly(host), true, host);
	}
	for (const host of ['192.168.1.20', 'bingo.example', 'localhost.com']) {
		assert.equal(roomLink.isLocalOnly(host), false, host);
	}
});
