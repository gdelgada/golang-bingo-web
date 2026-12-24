// room-link.js - Links and QR codes that open the join screen of a room
// The code goes after "#", so it is never sent in the page request or logged
const ROOM_HASH = /^#room=([A-Z0-9]{6})$/i;

const roomLink = {
	create(origin, code) {
		return `${origin}/${this.hash(code)}`;
	},

	/** Returns the hash that opens a room, for links and for reloading. */
	hash(code) {
		return `#room=${code}`;
	},

	/** Returns the room code of a link's hash, or null if it has none. */
	parseCode(hash) {
		return ROOM_HASH.exec(hash)?.[1].toUpperCase() ?? null;
	},

	/** Links to these hosts only work on the computer that created them. */
	isLocalOnly(hostname) {
		return /^(localhost|.+\.localhost|127(\.\d+){3}|0\.0\.0\.0|\[::1\])$/i
			.test(hostname);
	},

	/** Draws the QR code as an SVG that stays sharp at any size. */
	createQr(text) {
		const qr = qrcode(0, 'M');
		qr.addData(text);
		qr.make();

		const count = qr.getModuleCount();
		// Scanners need a blank margin of four modules
		const margin = 4;
		const size = count + margin * 2;
		let path = '';
		for (let row = 0; row < count; row++) {
			for (let col = 0; col < count; col++) {
				if (qr.isDark(row, col)) {
					path += `M${col + margin} ${row + margin}h1v1h-1z`;
				}
			}
		}

		const create = (tag, attributes) => {
			const element = document.createElementNS(
				'http://www.w3.org/2000/svg',
				tag,
			);
			for (const [name, value] of Object.entries(attributes)) {
				element.setAttribute(name, value);
			}
			return element;
		};
		const svg = create('svg', {
			viewBox: `0 0 ${size} ${size}`,
			'shape-rendering': 'crispEdges',
			role: 'img',
		});
		svg.append(
			create('rect', { width: size, height: size, fill: '#ffffff' }),
			create('path', { d: path, fill: '#000000' }),
		);
		return svg;
	},
};

// Export for use in other scripts
globalThis.roomLink = roomLink;
