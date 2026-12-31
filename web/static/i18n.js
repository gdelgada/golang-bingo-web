// i18n.js - Internationalization Module
const translations = {
	en: {
		// Header
		title: 'BINGO MASTER',
		subtitle: 'Professional Drum Simulator',

		// Welcome Screen
		welcomeTitle: 'Welcome to Bingo Master',
		selectMode: 'Select a game mode',
		hostGame: 'Host Game',
		joinGame: 'Join Game',
		resumeGame: 'Continue Game',

		// Join Screen
		joinGameTitle: 'Join Game',
		roomCodeLabel: 'Room Code',
		playerNameLabel: 'Name or alias (optional)',
		playerNameHint: 'Only the host will see it',
		anonymous: 'Anonymous',
		joinBtn: 'Join',
		back: 'Back',

		// Setup Screen
		setupTitle: 'Setup New Game',
		languageLabel: 'Language',
		gameThemeLabel: 'Game Theme',
		defaultTheme: '🎱 Default Theme',
		christmasTheme: '🎄 Christmas Theme',
		summerTheme: '🏖️ Summer Theme',
		themeHint: 'Choose your favorite theme',
		numberOfBallsLabel: 'Number of Balls',
		ballsHint: 'Choose between 10 and 200 balls',
		startGame: 'Start Game',

		// Game Screen - Stats
		called: 'Called',
		remaining: 'Remaining',
		total: 'Total',

		// Game Screen - Latest Ball
		latestBall: 'Latest Ball',

		// Game Screen - Board
		numberBoard: 'Number Board',
		roomCode: 'Room Code',
		shareCode: 'Share this code with players',

		// Connection
		offline: 'Connection lost. Reconnecting...',
		hostAway:
			'The host has lost the connection. The game will go on when they come back.',
		roomClosed: 'The room has been closed',
		openedElsewhere:
			'This game is now open on another page. You can bring it back here.',
		errorConnection: 'Could not connect to the server. Try again.',
		errorOther: 'Something went wrong. Try again.',
		error_INVALID_GAME: 'Choose between 10 and 200 balls',
		error_SERVER_FULL: 'The server is full. Try again later.',
		error_TOO_MANY_ROOMS:
			'There are too many open rooms from your network. Try again later.',
		error_TOO_MANY_ATTEMPTS:
			'Too many wrong codes. Wait a minute and try again.',
		error_ROOM_NOT_FOUND: 'There is no room with that code',
		error_ROOM_FULL: 'The room is full',

		// Game Screen - QR code
		qrTitle: 'QR code to join',
		qrHint: 'Scan it with the phone camera to join the room',
		qrAddress: 'Or open this address:',
		qrLocalOnly:
			"To show the QR code, open this page with your computer's IP address (for example, http://192.168.1.X:8000) instead of localhost, and create the room again.",

		// Game Screen - Players
		playersTitle: 'Connected players',
		noPlayers: 'Nobody has joined yet',
		playerOffline: 'offline',

		// Game Screen - Options
		optionsTitle: 'Options on this device',
		optionVoice: 'Read number aloud',
		optionBigNumber: 'Big number',
		optionVibration: 'Vibrate',
		optionUnavailable: 'Not available on this device',

		// Game Screen - Controls
		drawNextBall: 'Draw Next Ball',
		nextBallIn: 'Next ball in {seconds} s',
		autoSeconds: 'Seconds between balls (3 to 120)',
		autoStart: 'Draw Automatically',
		autoPause: 'Pause',
		finishGame: 'Finish Game',
		newGame: 'New Game',
		closeRoom: 'Close Room',
		newGameStarted: 'New game!',

		// End of the game
		allBallsCalled: 'All balls have been called',
		gameFinished: 'The game has finished',
		gameFinishedWait:
			'The game has finished. Waiting for the administrator to start a new one',
		leaveRoom: 'Leave Room',

		// Meta
		metaDescription: 'Bingo Master - A modern bingo drum simulator',
		pageTitle: 'Bingo Master - Drum Simulator',
	},
	es: {
		// Header
		title: 'BINGO MASTER',
		subtitle: 'Simulador Profesional de Bombo',

		// Welcome Screen
		welcomeTitle: 'Bienvenido a Bingo Master',
		selectMode: 'Selecciona un modo de juego',
		hostGame: 'Crear Partida',
		joinGame: 'Unirse a Partida',
		resumeGame: 'Continuar Partida',

		// Join Screen
		joinGameTitle: 'Unirse a Partida',
		roomCodeLabel: 'Código de Sala',
		playerNameLabel: 'Nombre o alias (opcional)',
		playerNameHint: 'Solo lo verá el anfitrión',
		anonymous: 'Anónimo',
		joinBtn: 'Unirse',
		back: 'Volver',

		// Setup Screen
		setupTitle: 'Configurar Nueva Partida',
		languageLabel: 'Idioma',
		gameThemeLabel: 'Tema del Juego',
		defaultTheme: '🎱 Tema por Defecto',
		christmasTheme: '🎄 Tema Navideño',
		summerTheme: '🏖️ Tema Veraniego',
		themeHint: 'Elige tu tema favorito',
		numberOfBallsLabel: 'Número de Bolas',
		ballsHint: 'Elige entre 10 y 200 bolas',
		startGame: 'Comenzar Juego',

		// Game Screen - Stats
		called: 'Cantadas',
		remaining: 'Restantes',
		total: 'Total',

		// Game Screen - Latest Ball
		latestBall: 'Última Bola',

		// Game Screen - Board
		numberBoard: 'Tablero de Números',
		roomCode: 'Código de Sala',
		shareCode: 'Comparte este código con los jugadores',

		// Connection
		offline: 'Sin conexión. Reconectando...',
		hostAway:
			'El anfitrión se ha desconectado. La partida seguirá cuando vuelva.',
		roomClosed: 'La sala se ha cerrado',
		openedElsewhere:
			'Esta partida está abierta ahora en otra página. Puedes recuperarla aquí.',
		errorConnection:
			'No se ha podido conectar con el servidor. Inténtalo de nuevo.',
		errorOther: 'Algo ha fallado. Inténtalo de nuevo.',
		error_INVALID_GAME: 'Elige entre 10 y 200 bolas',
		error_SERVER_FULL: 'El servidor está lleno. Inténtalo más tarde.',
		error_TOO_MANY_ROOMS:
			'Hay demasiadas salas abiertas desde tu red. Inténtalo más tarde.',
		error_TOO_MANY_ATTEMPTS:
			'Demasiados códigos incorrectos. Espera un minuto e inténtalo de nuevo.',
		error_ROOM_NOT_FOUND: 'No hay ninguna sala con ese código',
		error_ROOM_FULL: 'La sala está llena',

		// Game Screen - QR code
		qrTitle: 'Código QR para unirse',
		qrHint: 'Escanéalo con la cámara del móvil para entrar en la sala',
		qrAddress: 'O abre esta dirección:',
		qrLocalOnly:
			'Para mostrar el código QR, abre esta página con la IP de tu ordenador (por ejemplo, http://192.168.1.X:8000) en lugar de localhost y crea la sala de nuevo.',

		// Game Screen - Players
		playersTitle: 'Jugadores conectados',
		noPlayers: 'Todavía no ha entrado nadie',
		playerOffline: 'sin conexión',

		// Game Screen - Options
		optionsTitle: 'Opciones de este dispositivo',
		optionVoice: 'Leer número en voz alta',
		optionBigNumber: 'Número en grande',
		optionVibration: 'Vibrar',
		optionUnavailable: 'No disponible en este dispositivo',

		// Game Screen - Controls
		drawNextBall: 'Sacar Siguiente Bola',
		nextBallIn: 'Próxima bola en {seconds} s',
		autoSeconds: 'Segundos entre bolas (de 3 a 120)',
		autoStart: 'Sacar Automáticamente',
		autoPause: 'Pausar',
		finishGame: 'Finalizar Partida',
		newGame: 'Nueva Partida',
		closeRoom: 'Cerrar Sala',
		newGameStarted: '¡Nueva partida!',

		// End of the game
		allBallsCalled: 'Todas las bolas han sido cantadas',
		gameFinished: 'La partida ha finalizado',
		gameFinishedWait:
			'La partida ha finalizado. Esperando a que el administrador comience una nueva',
		leaveRoom: 'Salir de la Sala',

		// Meta
		metaDescription:
			'Bingo Master - Un simulador moderno de bombo de bingo',
		pageTitle: 'Bingo Master - Simulador de Bombo',
	},
};

// i18n Manager
const i18n = {
	currentLanguage: 'en',

	init() {
		// Load saved language from localStorage or detect browser language
		const savedLang = localStorage.getItem('bingoLanguage');
		const browserLang = navigator.language.split('-')[0]; // Get 'en' from 'en-US'

		if (savedLang && (savedLang === 'en' || savedLang === 'es')) {
			this.currentLanguage = savedLang;
		} else if (browserLang === 'es') {
			this.currentLanguage = 'es';
		} else {
			this.currentLanguage = 'en';
		}

		this.updateLanguage(this.currentLanguage);
	},

	setLanguage(lang) {
		if (lang === 'en' || lang === 'es') {
			this.currentLanguage = lang;
			localStorage.setItem('bingoLanguage', lang);
			this.updateLanguage(lang);
		}
	},

	t(key) {
		return translations[this.currentLanguage][key] || key;
	},

	updateLanguage(lang) {
		this.currentLanguage = lang;

		// Update HTML lang attribute
		document.documentElement.lang = lang;

		// Update meta tags
		document.querySelector('meta[name="description"]').content = this.t(
			'metaDescription',
		);
		document.title = this.t('pageTitle');

		// Update all elements with data-i18n attribute
		document.querySelectorAll('[data-i18n]').forEach((element) => {
			const key = element.getAttribute('data-i18n');
			const text = this.t(key);

			// Check if the element is an input or has a placeholder
			if (element.hasAttribute('data-i18n-placeholder')) {
				element.placeholder = text;
			} else if (
				element.tagName === 'INPUT' || element.tagName === 'TEXTAREA'
			) {
				element.value = text;
			} else {
				// For elements with icons/emojis, preserve them
				const icon = element.querySelector('.btn-icon, .title-icon');
				if (icon) {
					element.innerHTML = '';
					element.appendChild(icon.cloneNode(true));
					const textNode = document.createTextNode(text);
					element.appendChild(textNode);
				} else {
					element.textContent = text;
				}
			}
		});

		// Update language selectors
		document.querySelectorAll('.language-select').forEach((select) => {
			select.value = lang;
		});
	},
};

// Export for use in other scripts
if (typeof globalThis !== 'undefined') {
	globalThis.i18n = i18n;
	globalThis.translations = translations;
}
