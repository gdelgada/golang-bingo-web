// connection.js - Connection to the game server that notices when it is lost
const HEARTBEAT_MS = 25_000;
const REPLY_TIMEOUT_MS = 10_000;
const FIRST_RETRY_MS = 1000;
const MAX_RETRY_MS = 15_000;

class Connection {
	#url;
	#handlers;
	#socket = null;
	#heartbeat;
	#replyTimer;
	#retryTimer;
	#retries = 0;

	/**
	 * `greet` returns the first message to send, `onMessage` receives each
	 * message and `onLost` the close code when the connection ends by itself.
	 */
	constructor(url, { greet, onMessage, onLost }) {
		this.#url = url;
		this.#handlers = { greet, onMessage, onLost };
	}

	connect() {
		this.close();
		const socket = new WebSocket(this.#url);
		this.#socket = socket;
		this.#expectReply();

		socket.onopen = () => {
			if (socket !== this.#socket) return;
			this.send(this.#handlers.greet());
			this.#heartbeat = setInterval(() => this.check(), HEARTBEAT_MS);
		};
		socket.onmessage = (event) => {
			if (socket !== this.#socket) return;
			clearTimeout(this.#replyTimer);
			this.#replyTimer = undefined;
			const message = JSON.parse(event.data);
			if (message.type !== 'PONG') this.#handlers.onMessage(message);
		};
		socket.onclose = (event) => {
			if (socket === this.#socket) this.#lose(event.code);
		};
	}

	send(message) {
		if (this.#socket?.readyState !== WebSocket.OPEN) return;
		this.#socket.send(JSON.stringify(message));
	}

	/** Makes sure that the server still answers, or reconnects right away. */
	check() {
		if (this.#retryTimer !== undefined) {
			this.connect();
		} else if (this.#socket?.readyState === WebSocket.OPEN) {
			this.send({ type: 'PING' });
			this.#expectReply();
		}
	}

	/** Connects after a while, longer each time. */
	retry() {
		this.close();
		const delay = Math.min(
			FIRST_RETRY_MS * 2 ** this.#retries,
			MAX_RETRY_MS,
		);
		this.#retries++;
		// Spread the players, so that they don't all come back at once
		this.#retryTimer = setTimeout(
			() => this.connect(),
			delay * (0.5 + Math.random() / 2),
		);
	}

	/** Makes the next retry quick again. */
	resetRetries() {
		this.#retries = 0;
	}

	/** Closes the connection without calling `onLost`. */
	close() {
		clearInterval(this.#heartbeat);
		clearTimeout(this.#replyTimer);
		clearTimeout(this.#retryTimer);
		this.#replyTimer = undefined;
		this.#retryTimer = undefined;
		const socket = this.#socket;
		this.#socket = null;
		socket?.close();
	}

	#expectReply() {
		this.#replyTimer ??= setTimeout(() => this.#lose(), REPLY_TIMEOUT_MS);
	}

	#lose(code) {
		this.close();
		this.#handlers.onLost(code);
	}
}

// Export for use in other scripts
globalThis.Connection = Connection;
