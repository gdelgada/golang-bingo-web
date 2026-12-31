// Must match codeLength in internal/rooms/codes.go
const ROOM_CODE_LENGTH = 6;
// Must match statusReplaced in internal/rooms/client.go
const REPLACED_BY_ANOTHER_PAGE = 4000;
const HOST_ROOM_STORAGE_KEY = 'bingoHostRoom';
const AUTO_SECONDS_STORAGE_KEY = 'bingoAutoSeconds';
const PLAYER_NAME_STORAGE_KEY = 'bingoPlayerName';
const PLAYER_ID_STORAGE_KEY = 'bingoPlayerId';

// ==================== STATE MANAGEMENT ====================
// The server owns the game. These are its last known values.
const NO_GAME = {
	drum: [],
	lastBall: null,
	drumSize: 0,
	isGameActive: false, // Whether there are balls left
	isFinished: false, // Whether the host has ended the game
	theme: 'default',
	roomId: null,
	isHost: false,
	isOnline: false,
	isHostAway: false,
	isNewGame: false, // Another game in the same room, still without balls
	autoSeconds: 0, // Between automatic draws, or 0. Only the host knows it
};
const gameState = { ...NO_GAME };

// ==================== UI ELEMENTS ====================
const elements = {
	welcomeScreen: document.getElementById('welcomeScreen'),
	joinScreen: document.getElementById('joinScreen'),
	setupScreen: document.getElementById('setupScreen'),
	gameScreen: document.getElementById('gameScreen'),

	notice: document.getElementById('notice'),

	// Buttons
	resumeGameBtn: document.getElementById('resumeGameBtn'),
	hostGameBtn: document.getElementById('hostGameBtn'),
	joinGameMenuBtn: document.getElementById('joinGameMenuBtn'),
	joinRoomBtn: document.getElementById('joinRoomBtn'),
	backToWelcomeBtn: document.getElementById('backToWelcomeBtn'),
	backFromSetupBtn: document.getElementById('backFromSetupBtn'),
	startGameBtn: document.getElementById('startGameBtn'),
	nextBallBtn: document.getElementById('nextBallBtn'),
	finishGameBtn: document.getElementById('finishGameBtn'),
	resetGameBtn: document.getElementById('resetGameBtn'),
	newGameBtn: document.getElementById('newGameBtn'),
	closeRoomBtn: document.getElementById('closeRoomBtn'),
	leaveRoomBtn: document.getElementById('leaveRoomBtn'),
	nextBallLabel: document.getElementById('nextBallLabel'),
	autoDrawBtn: document.getElementById('autoDrawBtn'),
	autoDrawLabel: document.getElementById('autoDrawLabel'),

	// Inputs
	languageSelects: document.querySelectorAll('.language-select'),
	gameThemeSelect: document.getElementById('gameTheme'),
	drumSizeInput: document.getElementById('drumSize'),
	roomCodeInput: document.getElementById('roomCodeInput'),
	playerNameInput: document.getElementById('playerName'),
	autoDraw: document.getElementById('autoDraw'),
	autoSecondsInput: document.getElementById('autoSeconds'),
	optionsPanel: document.getElementById('gameOptions'),
	optionToggles: {
		voice: document.getElementById('voiceToggle'),
		bigNumber: document.getElementById('bigNumberToggle'),
		vibration: document.getElementById('vibrationToggle'),
	},

	// Displays
	board: document.getElementById('board'),
	latestBallContainer: document.querySelector('.latest-ball-container'),
	latestBallNumber: document.getElementById('latestBallNumber'),
	calledCount: document.getElementById('calledCount'),
	remainingCount: document.getElementById('remainingCount'),
	totalCount: document.getElementById('totalCount'),
	progressFill: document.getElementById('progressFill'),
	progressText: document.getElementById('progressText'),
	roomCodeDisplay: document.getElementById('roomCodeDisplay'),
	resumeRoomCode: document.getElementById('resumeRoomCode'),
	currentRoomCode: document.getElementById('currentRoomCode'),
	roomQr: document.getElementById('roomQr'),
	roomQrCode: document.getElementById('roomQrCode'),
	roomQrHint: document.getElementById('roomQrHint'),
	roomAddress: document.getElementById('roomAddress'),
	playersPanel: document.getElementById('playersPanel'),
	playersOnline: document.getElementById('playersOnline'),
	playersList: document.getElementById('playersList'),
	noPlayers: document.getElementById('noPlayers'),
	roomQrLocalOnly: document.getElementById('roomQrLocalOnly'),
	controls: document.querySelector('.controls'),
};

// ==================== NOTICES ====================
function showNotice(key) {
	elements.notice.dataset.i18n = key; // So that it follows the language
	elements.notice.textContent = i18n.t(key);
	elements.notice.hidden = false;
}

function hideNotice() {
	elements.notice.hidden = true;
}

/** After the last ball, everyone can check their cards until the host ends. */
function isWaitingToFinish() {
	return !gameState.isGameActive && !gameState.isFinished;
}

function showConnectionStatus() {
	if (!gameState.isOnline) showNotice('offline');
	else if (gameState.isHostAway) showNotice('hostAway');
	else if (gameState.isNewGame) showNotice('newGameStarted');
	else if (gameState.isFinished) {
		showNotice(gameState.isHost ? 'gameFinished' : 'gameFinishedWait');
	} else if (isWaitingToFinish()) showNotice('allBallsCalled');
	else hideNotice();
	updateDrawButtons();
}

// ==================== CONNECTION ====================
// First message of each connection: creates, joins or resumes a room
let greeting = null;

const connection = new Connection(
	`${globalThis.location.origin.replace(/^http/, 'ws')}/ws`,
	{ greet: () => greeting, onMessage: handleMessage, onLost: handleLost },
);

/** Must be called from a click, which is what lets phones speak. */
function openRoom(message) {
	gameOptions.unlockSpeech();
	hideNotice();
	greeting = message;
	setEntering(true);
	connection.connect();
}

function setEntering(isEntering) {
	for (const name of ['startGameBtn', 'joinRoomBtn', 'resumeGameBtn']) {
		elements[name].disabled = isEntering;
	}
}

function handleLost(code) {
	if (code === REPLACED_BY_ANOTHER_PAGE) {
		leaveRoom('openedElsewhere');
	} else if (gameState.roomId) {
		waitForConnection();
	} else {
		setEntering(false);
		showNotice('errorConnection');
	}
}

function waitForConnection() {
	stopRolling();
	gameState.isOnline = false;
	showConnectionStatus();
	connection.retry();
}

function handleMessage(data) {
	switch (data.type) {
		case 'ROOM_CREATED':
			saveHostRoom(data);
			enterRoom(data, true);
			break;
		case 'ROOM_RESUMED':
			enterRoom(data, true);
			break;
		case 'JOINED_ROOM':
			enterRoom(data, false);
			break;
		case 'GAME_UPDATE':
			updateGame(data.state, true);
			break;
		case 'AUTO_DRAW':
			stopRolling(); // The server decides when to draw from now on
			gameState.autoSeconds = data.seconds ?? 0;
			restartCountdown();
			break;
		case 'PLAYERS':
			renderPlayers(data.players ?? []);
			break;
		case 'HOST_AWAY':
		case 'HOST_BACK':
			gameState.isHostAway = data.type === 'HOST_AWAY';
			showConnectionStatus();
			break;
		case 'ROOM_CLOSED':
			forgetHostRoom(gameState.roomId);
			leaveRoom('roomClosed');
			break;
		case 'ERROR':
			handleError(data.code);
			break;
	}
}

function handleError(code) {
	if (gameState.isOnline) {
		stopRolling(); // The server refused to draw
		return;
	}
	if (code === 'ROOM_NOT_FOUND' && greeting.type === 'RESUME_ROOM') {
		forgetHostRoom(greeting.roomId);
	}
	if (!gameState.roomId) {
		connection.close();
		setEntering(false);
		showResumeButton();
		const key = `error_${code}`;
		showNotice(i18n.t(key) === key ? 'errorOther' : key);
	} else if (code === 'ROOM_NOT_FOUND') {
		leaveRoom('roomClosed'); // It ended while this page was offline
	} else {
		waitForConnection();
	}
}

/** Handles both entering a room and coming back after losing connection. */
function enterRoom(data, isHost) {
	const { roomId, hostToken, hostAway = false, publicUrl, state } = data;
	const isReconnection = gameState.roomId !== null;
	Object.assign(gameState, {
		roomId,
		isHost,
		isOnline: true,
		isHostAway: hostAway,
		autoSeconds: data.seconds ?? 0,
	});
	if (data.seconds) elements.autoSecondsInput.value = data.seconds;
	connection.resetRetries();
	// From now on, connecting again must not create another room
	if (greeting.type === 'CREATE_ROOM') {
		greeting = { type: 'RESUME_ROOM', roomId, hostToken };
	}

	if (!isReconnection) {
		setEntering(false);
		elements.controls.style.display = isHost ? 'flex' : 'none';
		showScreen('gameScreen');
		updateRoomCodeDisplay();
		renderPlayers([]);
		elements.playersPanel.hidden = !isHost;
		if (isHost) showRoomQr(publicUrl || globalThis.location.origin);
		// Lets players come back after reloading the page
		else history.replaceState(null, '', roomLink.hash(roomId));
	}
	// Announce the last ball if it came out while this page was offline
	updateGame(state, isReconnection);
	if (!isReconnection) showBigNumber();
	showConnectionStatus();
}

function updateGame(state, canAnnounce) {
	const isNewBall = canAnnounce && state.lastBall !== null &&
		state.lastBall !== gameState.lastBall;
	const isNewGame = canAnnounce && state.lastBall === null &&
		gameState.lastBall !== null;

	const isJustFinished = state.isFinished && !gameState.isFinished;

	stopRolling();
	Object.assign(gameState, state);
	gameState.isNewGame = state.lastBall === null &&
		(isNewGame || gameState.isNewGame);
	document.body.setAttribute('data-theme', state.theme);
	renderBoard();
	updateStats();
	restartCountdown();
	showConnectionStatus();
	if (isNewBall) gameOptions.announce(String(state.lastBall));
	if (isNewGame) gameOptions.announce(i18n.t('newGameStarted'));
	if (isJustFinished) triggerConfetti();
}

/** Goes back to the start, explaining why if it was not the user's choice. */
function leaveRoom(noticeKey) {
	connection.close();
	stopRolling();
	setEntering(false);
	Object.assign(gameState, NO_GAME);
	restartCountdown();
	document.body.setAttribute('data-theme', gameState.theme);
	elements.roomQr.hidden = true;
	elements.playersPanel.hidden = true;
	history.replaceState(null, '', globalThis.location.pathname);
	showResumeButton();
	showScreen('welcomeScreen');
	if (noticeKey) showNotice(noticeKey);
}

function updateRoomCodeDisplay() {
	elements.roomCodeDisplay.style.display = 'block';
	elements.currentRoomCode.textContent = gameState.roomId;
}

// ==================== HOST ROOM ====================
// The host needs the token to continue the game after reloading the page
function saveHostRoom({ roomId, hostToken }) {
	localStorage.setItem(
		HOST_ROOM_STORAGE_KEY,
		JSON.stringify({ roomId, hostToken }),
	);
}

function loadHostRoom() {
	return JSON.parse(localStorage.getItem(HOST_ROOM_STORAGE_KEY));
}

function forgetHostRoom(roomId) {
	// Another page may have saved a newer room
	if (loadHostRoom()?.roomId === roomId) {
		localStorage.removeItem(HOST_ROOM_STORAGE_KEY);
	}
}

function showResumeButton() {
	const room = loadHostRoom();
	elements.resumeGameBtn.hidden = room === null;
	elements.resumeRoomCode.textContent = room?.roomId ?? '';
}

// ==================== PLAYERS ====================
function translatedText(key) {
	const text = document.createElement('span');
	text.dataset.i18n = key; // So that it follows the language
	text.textContent = i18n.t(key);
	return text;
}

/** Shows the host everyone who has joined, even if they are offline now. */
function renderPlayers(players) {
	const items = players.map(({ name, online }) => {
		const item = document.createElement('li');
		if (name) {
			const text = document.createElement('bdi');
			text.textContent = name;
			item.append(text);
		} else {
			item.append(translatedText('anonymous'));
		}
		if (!online) {
			item.className = 'is-offline';
			item.append(' (', translatedText('playerOffline'), ')');
		}
		return item;
	});
	elements.playersList.replaceChildren(...items);
	elements.playersOnline.textContent = players.filter((p) => p.online).length;
	elements.noPlayers.hidden = players.length > 0;
}

// ==================== ROOM LINK & QR ====================
function showRoomQr(address) {
	const isLocalOnly = roomLink.isLocalOnly(new URL(address).hostname);
	elements.roomQrCode.hidden = isLocalOnly;
	elements.roomQrHint.hidden = isLocalOnly;
	elements.roomQrLocalOnly.hidden = !isLocalOnly;
	if (!isLocalOnly) {
		const qr = roomLink.createQr(
			roomLink.create(address, gameState.roomId),
		);
		qr.setAttribute('aria-labelledby', 'roomQrTitle');
		elements.roomQrCode.replaceChildren(qr);
		elements.roomAddress.textContent = address;
	}
	elements.roomQr.hidden = false;
}

/**
 * Opens the join screen with the code of the link. It does not join by
 * itself: phones only allow speech and vibration after a tap.
 */
function openRoomLink() {
	const code = roomLink.parseCode(globalThis.location.hash);
	if (!code || gameState.roomId) return;
	elements.roomCodeInput.value = code;
	showScreen('joinScreen');
	elements.joinRoomBtn.focus();
}

// ==================== PARTICLE ANIMATION ====================
function createParticles() {
	const particlesContainer = document.getElementById('particles');
	const particleCount = 30;

	for (let i = 0; i < particleCount; i++) {
		const particle = document.createElement('div');
		particle.className = 'particle';
		particle.style.left = `${Math.random() * 100}%`;
		particle.style.top = `${Math.random() * 100}%`;
		particle.style.animationDelay = `${Math.random() * 20}s`;
		particle.style.animationDuration = `${15 + Math.random() * 10}s`;
		particlesContainer.appendChild(particle);
	}
}

// ==================== BOARD RENDERING ====================
function renderBoard() {
	elements.board.innerHTML = '';

	gameState.drum.forEach((isCalled, index) => {
		const ball = document.createElement('div');
		ball.className = 'ball';
		ball.textContent = index + 1;

		if (isCalled) {
			ball.classList.add('called');
			if (index + 1 === gameState.lastBall) {
				ball.classList.add('latest');
			}
		} else {
			ball.classList.add('uncalled');
		}

		elements.board.appendChild(ball);
	});
}

// ==================== STATS UPDATE ====================
function updateStats() {
	const called = gameState.drum.filter((v) => v).length;
	const remaining = gameState.drum.filter((v) => !v).length;
	const percentage = Math.round((called / gameState.drumSize) * 100);

	elements.calledCount.textContent = called;
	elements.remainingCount.textContent = remaining;
	elements.totalCount.textContent = gameState.drumSize;
	elements.progressFill.style.width = `${percentage}%`;
	elements.progressText.textContent = `${percentage}%`;

	// Update latest ball display
	if (gameState.lastBall !== null) {
		elements.latestBallNumber.textContent = gameState.lastBall;
	} else {
		// If waiting for host (spectator mode and no ball yet)
		if (!gameState.isHost && gameState.drum.every((v) => !v)) {
			elements.latestBallNumber.innerHTML =
				'<span style="font-size: 1rem; opacity: 0.7;">...</span>';
		} else {
			elements.latestBallNumber.textContent = '--';
		}
	}
}

// ==================== CONFETTI EFFECT ====================
function triggerConfetti() {
	// Simple confetti effect using particles
	for (let i = 0; i < 50; i++) {
		const confetti = document.createElement('div');
		confetti.className = 'confetti-piece';
		confetti.style.cssText = `
            position: fixed;
            width: 10px;
            height: 10px;
            background: hsl(${Math.random() * 360}, 70%, 60%);
            top: 50%;
            left: 50%;
            z-index: 2000;
            pointer-events: none;
            border-radius: 50%;
        `;
		document.body.appendChild(confetti);

		const angle = Math.random() * Math.PI * 2;
		const velocity = 200 + Math.random() * 200;
		const vx = Math.cos(angle) * velocity;
		const vy = Math.sin(angle) * velocity - 200;

		confetti.animate([
			{
				transform: 'translate(0, 0) rotate(0deg)',
				opacity: 1,
			},
			{
				transform: `translate(${vx}px, ${vy + 500}px) rotate(${
					Math.random() * 720
				}deg)`,
				opacity: 0,
			},
		], {
			duration: 2000,
			easing: 'cubic-bezier(0, 0.5, 0.5, 1)',
		}).onfinish = () => confetti.remove();
	}
}

// ==================== GAME FLOW LOGIC ====================
function showScreen(screenId) {
	['welcomeScreen', 'joinScreen', 'setupScreen', 'gameScreen'].forEach(
		(id) => {
			document.getElementById(id).style.display = 'none';
		},
	);
	document.getElementById(screenId).style.display = screenId === 'gameScreen'
		? 'block'
		: 'flex';
	if (screenId === 'gameScreen') {
		document.getElementById(screenId).style.display = 'block'; // Override flex
	}
	hideNotice();
	// The previous screen may have been scrolled down
	globalThis.scrollTo(0, 0);
}

function createRoom() {
	const drumSize = Number(elements.drumSizeInput.value);
	if (!Number.isInteger(drumSize)) {
		showNotice('error_INVALID_GAME');
		return;
	}
	// The server checks the range
	const theme = elements.gameThemeSelect.value;
	openRoom({ type: 'CREATE_ROOM', drumSize, theme });
}

function joinRoom() {
	const code = elements.roomCodeInput.value.toUpperCase();
	if (code.length !== ROOM_CODE_LENGTH) return;
	const name = elements.playerNameInput.value.trim();
	localStorage.setItem(PLAYER_NAME_STORAGE_KEY, name);
	openRoom({
		type: 'JOIN_ROOM',
		roomId: code,
		name,
		playerId: loadPlayerId(),
	});
}

/** Lets the host see a player who comes back as the same one. */
function loadPlayerId() {
	let id = localStorage.getItem(PLAYER_ID_STORAGE_KEY);
	if (!id) {
		// Unlike randomUUID, this also works without HTTPS
		const bytes = crypto.getRandomValues(new Uint8Array(16));
		id = Array.from(bytes, (b) => b.toString(16).padStart(2, '0')).join('');
		localStorage.setItem(PLAYER_ID_STORAGE_KEY, id);
	}
	return id;
}

function resumeRoom() {
	const room = loadHostRoom();
	if (room) openRoom({ type: 'RESUME_ROOM', ...room });
}

let rollInterval = null;

/** Rolls the drum for a second and asks the server for a ball. */
function drawNextBall() {
	if (!gameState.isGameActive || elements.nextBallBtn.disabled) return;

	let rollCount = 0;
	rollInterval = setInterval(() => {
		const randomNum = Math.floor(Math.random() * gameState.drumSize) + 1;
		// Big numbers changing this fast would flash across the screen
		elements.latestBallNumber.textContent = gameOptions.isOn('bigNumber')
			? '…'
			: randomNum;
		rollCount++;
		if (rollCount === 10) connection.send({ type: 'DRAW_BALL' });
	}, 100);
	updateDrawButtons();
}

function stopRolling() {
	if (rollInterval === null) return;
	clearInterval(rollInterval);
	rollInterval = null;
	updateDrawButtons();
	updateStats(); // Shows the real last ball again
}

// ==================== AUTOMATIC DRAWS ====================
// The server draws the balls. This only shows how long is left.
let nextDrawAt = 0;
let countdownInterval = null;

function restartCountdown() {
	clearInterval(countdownInterval);
	nextDrawAt = performance.now() + gameState.autoSeconds * 1000;
	if (gameState.autoSeconds > 0 && gameState.isGameActive) {
		countdownInterval = setInterval(updateDrawButtons, 250);
	}
	updateDrawButtons();
}

function updateDrawButtons() {
	const { autoSeconds, isGameActive, isFinished, isHost, isOnline } =
		gameState;
	const isRolling = rollInterval !== null;
	const isAutomatic = autoSeconds > 0 && isGameActive && isOnline;

	elements.nextBallBtn.hidden = !isGameActive;
	elements.autoDraw.hidden = !isGameActive;
	elements.finishGameBtn.hidden = isGameActive || isFinished;
	elements.newGameBtn.hidden = !isFinished;
	elements.resetGameBtn.hidden = isFinished; // newGameBtn does the same
	elements.leaveRoomBtn.hidden = isHost || !isFinished;
	elements.nextBallBtn.disabled = !isOnline || isRolling || isAutomatic;
	let label = i18n.t('drawNextBall');
	if (isRolling) {
		label += '...';
	} else if (isAutomatic) {
		const left = Math.ceil((nextDrawAt - performance.now()) / 1000);
		label = i18n.t('nextBallIn').replace('{seconds}', Math.max(left, 0));
	}
	elements.nextBallLabel.textContent = label;
	elements.nextBallBtn.classList.toggle('is-counting', isAutomatic);

	const autoKey = autoSeconds > 0 ? 'autoPause' : 'autoStart';
	elements.autoDrawLabel.dataset.i18n = autoKey; // To follow the language
	elements.autoDrawLabel.textContent = i18n.t(autoKey);
	for (
		const name of [
			'autoDrawBtn',
			'finishGameBtn',
			'resetGameBtn',
			'newGameBtn',
		]
	) {
		elements[name].disabled = !isOnline;
	}
}

function toggleAutoDraw() {
	if (gameState.autoSeconds > 0) {
		connection.send({ type: 'SET_AUTO_DRAW', seconds: 0 });
	} else {
		startAutoDraw();
	}
}

function startAutoDraw() {
	const input = elements.autoSecondsInput;
	if (!input.reportValidity()) return;
	localStorage.setItem(AUTO_SECONDS_STORAGE_KEY, input.value);
	connection.send({ type: 'SET_AUTO_DRAW', seconds: input.valueAsNumber });
}

/** Everyone stays in the room, with the same code. */
function startNewGame() {
	stopRolling(); // So that its ball is not drawn in the new game
	connection.send({ type: 'NEW_GAME' });
}

/** The host closes the room for everyone; a player only leaves it. */
function quitRoom() {
	if (gameState.isHost) {
		connection.send({ type: 'CLOSE_ROOM' });
		forgetHostRoom(gameState.roomId);
	}
	leaveRoom();
}

// ==================== DEVICE OPTIONS ====================
function showBigNumber() {
	const isOn = gameOptions.isOn('bigNumber');
	document.body.classList.toggle('big-number', isOn);
	if (isOn) elements.latestBallContainer.scrollIntoView();
}

/** Applies a change made by the user, showing right away that it works. */
function changeOption(name, value) {
	gameOptions.set(name, value);
	switch (name) {
		case 'bigNumber':
			showBigNumber();
			break;
		case 'voice':
			if (value) {
				gameOptions.speak(
					String(gameState.lastBall ?? i18n.t('optionVoice')),
				);
			} else {
				speechSynthesis.cancel();
			}
			break;
		case 'vibration':
			if (value) gameOptions.vibrate();
			break;
	}
}

function initOptions() {
	// Voices load in the background after the first request
	if (gameOptions.isSupported('voice')) speechSynthesis.getVoices();

	for (const [name, toggle] of Object.entries(elements.optionToggles)) {
		toggle.checked = gameOptions.isOn(name);
		if (!gameOptions.isSupported(name)) {
			toggle.disabled = true;
			toggle.closest('label').querySelector('small').hidden = false;
		}
		toggle.addEventListener(
			'change',
			() => changeOption(name, toggle.checked),
		);
	}

	// After using the mouse, give the space bar back to drawing balls
	elements.gameScreen.addEventListener('pointerup', (e) => {
		if (
			e.target.closest('summary, #resetGameBtn') ||
			e.target.closest('label')?.querySelector('input')
		) {
			setTimeout(() => document.activeElement?.blur());
		}
	});
}

// ==================== EVENT LISTENERS ====================
// Navigation
elements.hostGameBtn.addEventListener('click', () => showScreen('setupScreen'));
elements.joinGameMenuBtn.addEventListener(
	'click',
	() => showScreen('joinScreen'),
);
elements.backToWelcomeBtn.addEventListener(
	'click',
	() => showScreen('welcomeScreen'),
);
elements.backFromSetupBtn.addEventListener(
	'click',
	() => showScreen('welcomeScreen'),
);

// Actions
elements.resumeGameBtn.addEventListener('click', resumeRoom);
elements.startGameBtn.addEventListener('click', createRoom);
elements.joinRoomBtn.addEventListener('click', joinRoom);

elements.nextBallBtn.addEventListener('click', drawNextBall);
elements.autoDrawBtn.addEventListener('click', toggleAutoDraw);
elements.autoSecondsInput.addEventListener('change', () => {
	if (gameState.autoSeconds > 0) startAutoDraw(); // With the new time
});
elements.finishGameBtn.addEventListener(
	'click',
	() => connection.send({ type: 'FINISH_GAME' }),
);
elements.resetGameBtn.addEventListener('click', startNewGame);
elements.newGameBtn.addEventListener('click', (e) => {
	// It shows up where "Finish Game" was: a double click must not skip to it
	if (e.detail <= 1) startNewGame();
});
elements.closeRoomBtn.addEventListener('click', quitRoom);
elements.leaveRoomBtn.addEventListener('click', quitRoom);

// Language change handler
elements.languageSelects.forEach((select) => {
	select.addEventListener('change', (e) => {
		i18n.setLanguage(e.target.value);
	});
});

// Allow Enter key to start/join
elements.drumSizeInput.addEventListener('keypress', (e) => {
	if (e.key === 'Enter') createRoom();
});
for (const name of ['roomCodeInput', 'playerNameInput']) {
	elements[name].addEventListener('keypress', (e) => {
		if (e.key === 'Enter') joinRoom();
	});
}

// Allow spacebar to draw next ball during game (HOST ONLY)
document.addEventListener('keydown', (e) => {
	if (
		gameState.isHost &&
		gameState.isGameActive && e.code === 'Space' &&
		!elements.nextBallBtn.disabled &&
		// Space must keep working on the other controls themselves
		!elements.autoDraw.contains(e.target) &&
		!elements.resetGameBtn.contains(e.target) &&
		!elements.closeRoomBtn.contains(e.target) &&
		!elements.optionsPanel.contains(e.target) &&
		!elements.playersPanel.contains(e.target) &&
		!elements.roomQr.contains(e.target)
	) {
		e.preventDefault();
		drawNextBall();
	}
});

// Phones cut the connection while they sleep: notice it when they wake up
document.addEventListener('visibilitychange', () => {
	if (document.visibilityState === 'visible') connection.check();
});
globalThis.addEventListener('online', () => connection.check());

// ==================== INITIALIZATION ====================
// Initialize i18n system
if (typeof i18n !== 'undefined') {
	i18n.init();
}

initOptions();
elements.autoSecondsInput.value =
	localStorage.getItem(AUTO_SECONDS_STORAGE_KEY) ??
		elements.autoSecondsInput.value;
elements.playerNameInput.value =
	localStorage.getItem(PLAYER_NAME_STORAGE_KEY) ?? '';
showResumeButton();
openRoomLink();
globalThis.addEventListener('hashchange', openRoomLink);
createParticles();
console.log('🎱 Bingo Master initialized!');
