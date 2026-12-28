import assert from 'node:assert/strict';
import { beforeEach, mock, test } from 'node:test';
import { load } from './browser.mjs';

let sockets;

class FakeSocket {
	static OPEN = 1;
	readyState = 0;
	sent = [];

	constructor() {
		sockets.push(this);
	}
	open() {
		this.readyState = FakeSocket.OPEN;
		this.onopen();
	}
	receive(message) {
		this.onmessage({ data: JSON.stringify(message) });
	}
	send(data) {
		this.sent.push(JSON.parse(data).type);
	}
	close(code) {
		this.readyState = 3;
		this.onclose({ code });
	}
}
globalThis.WebSocket = FakeSocket;
const { Connection } = await load('connection.js');

let received, lost, connection;

beforeEach(() => {
	mock.timers.reset();
	mock.timers.enable({ apis: ['setTimeout', 'setInterval'] });
	sockets = [];
	received = [];
	lost = [];
	connection = new Connection('ws://server/ws', {
		greet: () => ({ type: 'HELLO' }),
		onMessage: ({ type }) => received.push(type),
		onLost: (code) => lost.push(code),
	});
});

test('greets the server and passes on its messages', () => {
	connection.send({ type: 'TOO_EARLY' });
	connection.connect();
	connection.send({ type: 'TOO_EARLY' });
	sockets[0].open();
	sockets[0].receive({ type: 'WELCOME' });
	assert.deepEqual(sockets[0].sent, ['HELLO']);
	assert.deepEqual(received, ['WELCOME']);
});

test('keeps a connection that answers', () => {
	connection.connect();
	sockets[0].open();
	sockets[0].receive({ type: 'WELCOME' });
	for (let i = 0; i < 10; i++) {
		mock.timers.tick(25_000);
		sockets[0].receive({ type: 'PONG' });
	}
	assert.equal(sockets[0].sent.filter((type) => type === 'PING').length, 10);
	assert.deepEqual([received, lost, sockets.length], [['WELCOME'], [], 1]);
});

test('notices a connection that stopped answering', () => {
	connection.connect();
	sockets[0].open();
	sockets[0].receive({ type: 'WELCOME' });
	mock.timers.tick(25_000);
	assert.equal(lost.length, 0);
	mock.timers.tick(10_000);
	assert.equal(lost.length, 1);
	assert.equal(sockets[0].readyState, 3);
});

test('notices a server that never answers', () => {
	connection.connect();
	mock.timers.tick(10_000);
	assert.equal(lost.length, 1);
});

test('reports why the server closed the connection', () => {
	connection.connect();
	sockets[0].open();
	sockets[0].close(4000);
	assert.deepEqual(lost, [4000]);
});

test('retries more slowly each time', () => {
	connection.connect();
	const waits = [];
	for (let i = 0; i < 8; i++) {
		const count = sockets.length;
		connection.retry();
		let waited = 0;
		while (sockets.length === count) {
			mock.timers.tick(100);
			waited += 100;
		}
		waits.push(waited);
	}
	assert.ok(waits[0] >= 500 && waits[0] <= 1100, `first ${waits[0]}`);
	assert.ok(waits[7] >= 7500 && waits[7] <= 15_100, `last ${waits[7]}`);

	connection.resetRetries();
	connection.retry();
	const count = sockets.length;
	mock.timers.tick(1000);
	assert.equal(sockets.length, count + 1);
});

test('check() reconnects at once while waiting to retry', () => {
	connection.connect();
	sockets[0].close(1006);
	connection.retry();
	connection.check();
	assert.equal(sockets.length, 2);
	mock.timers.tick(5000);
	assert.equal(sockets.length, 2); // And the retry is cancelled
});

test('close() ends everything silently', () => {
	connection.connect();
	const [socket] = sockets;
	socket.open();
	connection.retry();
	connection.close();
	mock.timers.tick(60_000);
	assert.deepEqual([lost, sockets.length], [[], 1]);
	connection.check();
	assert.equal(sockets.length, 1);
});
