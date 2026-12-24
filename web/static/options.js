// options.js - Per-device game options: voice, big number and vibration
const OPTIONS_STORAGE_KEY = 'bingoOptions';
const DEFAULT_OPTIONS = { voice: false, bigNumber: false, vibration: false };
const SPEECH_LANGUAGES = { es: 'es-ES', en: 'en-GB' };
const VIBRATION_MS = 300;

function parseOptions(json) {
	let saved = null;
	try {
		saved = JSON.parse(json);
	} catch { /* Corrupt data: use the defaults */ }

	const options = { ...DEFAULT_OPTIONS };
	for (const name of Object.keys(options)) {
		if (typeof saved?.[name] === 'boolean') options[name] = saved[name];
	}
	return options;
}

/** Picks the voice for the exact region, or another one of that language. */
function pickVoice(voices, speechLanguage) {
	// Android reports es_ES instead of es-ES
	const languageOf = (voice) => voice.lang.replace('_', '-').toLowerCase();
	const wanted = speechLanguage.toLowerCase();
	const prefix = wanted.split('-')[0];
	return voices.find((voice) => languageOf(voice) === wanted) ??
		voices.find((voice) => languageOf(voice).split('-')[0] === prefix) ??
		null;
}

const gameOptions = {
	values: parseOptions(localStorage.getItem(OPTIONS_STORAGE_KEY)),
	// Some browsers stop speaking if the utterance is garbage collected
	utterance: null,

	isSupported(name) {
		if (name === 'voice') return 'speechSynthesis' in globalThis;
		if (name === 'vibration') return 'vibrate' in navigator;
		return true;
	},

	isOn(name) {
		return this.values[name] && this.isSupported(name);
	},

	set(name, value) {
		this.values[name] = value;
		localStorage.setItem(OPTIONS_STORAGE_KEY, JSON.stringify(this.values));
	},

	speak(text, volume = 1) {
		const speechLanguage = SPEECH_LANGUAGES[i18n.currentLanguage];
		const utterance = new SpeechSynthesisUtterance(text);
		utterance.lang = speechLanguage;
		utterance.voice = pickVoice(
			speechSynthesis.getVoices(),
			speechLanguage,
		);
		utterance.volume = volume;
		this.utterance = utterance;
		// The newest ball matters most: don't queue it behind older ones
		speechSynthesis.cancel();
		speechSynthesis.speak(utterance);
	},

	/**
	 * Mobile browsers only allow speech after speaking once in response to a
	 * tap, so this must be called from the click that enters the game.
	 */
	unlockSpeech() {
		if (this.isOn('voice')) this.speak(' ', 0);
	},

	announceBall(number) {
		if (this.isOn('voice')) this.speak(String(number));
		if (this.isOn('vibration')) this.vibrate();
	},

	vibrate() {
		navigator.vibrate(VIBRATION_MS);
	},
};

// Export for use in other scripts
globalThis.gameOptions = gameOptions;
globalThis.parseOptions = parseOptions;
globalThis.pickVoice = pickVoice;
