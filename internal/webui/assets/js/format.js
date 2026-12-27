import { TW, cx } from './tw_classes.js';
// internal/webui/src/format.ts
var CODE_SEQ_MISMATCH = -32002;
var CODE_IRONMAN_FORBIDDEN = -32003;
var CODE_PACK_HASH_MISMATCH = -32004;
var CODE_INTERRUPT_PENDING = -32005;
var CODE_CLIENT_TIMEOUT = -32098;
var CODE_CLIENT_NETWORK = -32099;
var SCRIPT_LOCKED_CURRENCY_MAP = [
	['؋', 'AFN '],
	['৳', 'BDT '],
	['﷼', 'IRR '],
	['៛', 'KHR '],
	['֏', 'AMD ']
];
var HTML_ESCAPE_MAP = {
	'&': '&amp;',
	'<': '&lt;',
	'>': '&gt;',
	'"': '&quot;',
	"'": '&#39;'
};
export function sanitizeCurrencyDisplay(str) {
	let out = String(str ?? '');
	for (const [glyph, code] of SCRIPT_LOCKED_CURRENCY_MAP) if (out.includes(glyph)) out = out.split(glyph).join(code);
	return out;
}
export function uuidKey() {
	if (typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function') return crypto.randomUUID();
	return `bs-${Date.now()}-${Math.random().toString(16).slice(2)}`;
}
export function safeBigInt(money) {
	if (!money || typeof money.minor_units !== 'string' || !money.minor_units) return 0n;
	try {
		return BigInt(money.minor_units);
	} catch {
		return 0n;
	}
}
export function safeDisplayBigInt(money) {
	if (!money) return 0n;
	const raw = money.display && typeof money.display.minor_units === 'string' && money.display.minor_units ? money.display.minor_units : money.minor_units;
	if (typeof raw !== 'string' || !raw) return 0n;
	try {
		return BigInt(raw);
	} catch {
		return 0n;
	}
}
export function formatBigIntMinor(minorBigInt, sampleMoney, useDisplaySymbol = true) {
	const neg = minorBigInt < 0n;
	const wholeStr = ((neg ? -minorBigInt : minorBigInt) / 100n).toString().replace(/\B(?=(\d{3})+(?!\d))/g, ',');
	const sym = sanitizeCurrencyDisplay(useDisplaySymbol ? sampleMoney && sampleMoney.display && sampleMoney.display.symbol || sampleMoney && sampleMoney.symbol || '$' : sampleMoney && sampleMoney.symbol || sampleMoney && sampleMoney.display && sampleMoney.display.symbol || '$');
	return `${neg ? '-' : '+'}${sym}${wholeStr}`;
}
export function formatMoneyDiff(incomeMoney, expenseMoney, fallbackMoney) {
	const sample = incomeMoney || expenseMoney || fallbackMoney;
	if (Boolean(incomeMoney && incomeMoney.display && typeof incomeMoney.display.minor_units === 'string' && expenseMoney && expenseMoney.display && typeof expenseMoney.display.minor_units === 'string')) {
		const diff = safeDisplayBigInt(incomeMoney) - safeDisplayBigInt(expenseMoney);
		return {
			minor: diff,
			text: formatBigIntMinor(diff, sample, true)
		};
	}
	const diff = safeBigInt(incomeMoney) - safeBigInt(expenseMoney);
	return {
		minor: diff,
		text: formatBigIntMinor(diff, sample, false)
	};
}
export function convertReserveDeltaToDisplay(deltaMinorUSD, sampleReserveMoney) {
	const n = Number(deltaMinorUSD || 0);
	if (!Number.isFinite(n)) return {
		minor: 0,
		symbol: '$',
		useDisplay: false
	};
	const rawBase = Number(sampleReserveMoney && sampleReserveMoney.minor_units || 0);
	const dispBase = Number(sampleReserveMoney && sampleReserveMoney.display && sampleReserveMoney.display.minor_units || 0);
	const dispSym = sampleReserveMoney && sampleReserveMoney.display && sampleReserveMoney.display.symbol;
	if (dispSym && rawBase !== 0 && dispBase !== 0 && Math.abs(rawBase) >= 100) return {
		minor: Math.round(n * (dispBase / rawBase)),
		symbol: sanitizeCurrencyDisplay(dispSym),
		useDisplay: true
	};
	return {
		minor: Math.round(n),
		symbol: '$',
		useDisplay: false
	};
}
export function formatReserveDeltaMinor(deltaMinorUSD, sampleReserveMoney) {
	const { minor, useDisplay } = convertReserveDeltaToDisplay(deltaMinorUSD, sampleReserveMoney);
	return useDisplay ? formatBigIntMinor(BigInt(minor), sampleReserveMoney, true) : formatBigIntMinor(BigInt(minor), { symbol: '$' }, false);
}
export function formatMoney(money) {
	if (!money) return '--';
	if (money.display && money.display.formatted) return sanitizeCurrencyDisplay(money.display.formatted);
	return sanitizeCurrencyDisplay(money.formatted || '--');
}
export function formatNominalMoney(money) {
	if (!money) return '--';
	return sanitizeCurrencyDisplay(money.formatted || '--');
}
/** @testExport */
export function deflateAmountToReal2026(minor, deflator) {
	const n = Number(minor || 0);
	const d = Number(deflator || 1);
	if (!Number.isFinite(n) || !Number.isFinite(d) || d <= 0) return n;
	return Math.round(n / d);
}
export function playSpeedDelayMs(speed) {
	switch (Number(speed)) {
		case 2: return 325;
		case 4: return 160;
		case 8: return 80;
		case 16: return 40;
		default: return 650;
	}
}
/** @testExport */
export function meter4(val) {
	const filled = Math.max(0, Math.min(4, Math.round(Number(val || 0) / 25)));
	let segs = '';
	for (let i = 0; i < 4; i += 1) segs += `<i class="meter-seg ${i < filled ? 'on' : ''}"></i>`;
	return `<span class="meter-4" data-filled="${filled}" role="img" aria-label="${filled}/4">${segs}</span>`;
}
export function esc(str) {
	return String(str ?? '').replace(/[&<>"']/g, (ch) => HTML_ESCAPE_MAP[ch] ?? ch);
}
export function formatAge(years, lang = 'en') {
	const n = Math.max(0, Math.floor(Number(years || 0)));
	if (lang === 'ru') {
		const mod100 = n % 100;
		const mod10 = n % 10;
		if (mod100 >= 11 && mod100 <= 14) return `${n} лет`;
		if (mod10 === 1) return `${n} год`;
		if (mod10 >= 2 && mod10 <= 4) return `${n} года`;
		return `${n} лет`;
	}
	return `${n}y`;
}
export function formatMonths(months, lang = 'en') {
	const n = Math.max(0, Math.floor(Number(months || 0)));
	return lang === 'ru' ? `${n} мес.` : `${n}m`;
}
export function formatRuPlural(value, one, few, many) {
	const n = Math.abs(Math.floor(Number(value || 0)));
	const mod100 = n % 100;
	const mod10 = n % 10;
	if (mod100 >= 11 && mod100 <= 14) return many;
	if (mod10 === 1) return one;
	if (mod10 >= 2 && mod10 <= 4) return few;
	return many;
}
export function formatBlocks(count, lang = 'en') {
	const n = Math.max(0, Math.floor(Number(count || 0)));
	if (lang === 'ru') return `${n} ${formatRuPlural(n, 'блок', 'блока', 'блоков')}`;
	return `${n} ${n === 1 ? 'block' : 'blocks'}`;
}
/** @testExport */
export function formatYearsLabel(years, lang = 'en', decimals = 1) {
	const num = Number(years || 0);
	if (!Number.isFinite(num)) return lang === 'ru' ? '0 лет' : '0y';
	const rounded = decimals > 0 ? num.toFixed(decimals) : String(Math.round(num));
	if (lang === 'ru') return decimals > 0 && !Number.isInteger(num) ? `${rounded} лет` : `${rounded} ${formatRuPlural(Math.round(num), 'год', 'года', 'лет')}`;
	return `${rounded}y`;
}
export function stripTUIBrackets(str) {
	const s = String(str ?? '').trim();
	if (s.startsWith('[') && s.endsWith(']') && s.length >= 2) return s.slice(1, -1).trim();
	return s;
}
var ISO3_FALLBACK_NAMES = {
	AFG: {
		en: 'Afghanistan',
		ru: 'Афганистан'
	},
	AGO: {
		en: 'Angola',
		ru: 'Ангола'
	},
	ALB: {
		en: 'Albania',
		ru: 'Албания'
	},
	AND: {
		en: 'Andorra',
		ru: 'Андорра'
	},
	ARE: {
		en: 'United Arab Emirates',
		ru: 'ОАЭ'
	},
	ARG: {
		en: 'Argentina',
		ru: 'Аргентина'
	},
	ARM: {
		en: 'Armenia',
		ru: 'Армения'
	},
	ATG: {
		en: 'Antigua and Barbuda',
		ru: 'Антигуа и Барбуда'
	},
	AUS: {
		en: 'Australia',
		ru: 'Австралия'
	},
	AUT: {
		en: 'Austria',
		ru: 'Австрия'
	},
	AZE: {
		en: 'Azerbaijan',
		ru: 'Азербайджан'
	},
	BDI: {
		en: 'Burundi',
		ru: 'Бурунди'
	},
	BEL: {
		en: 'Belgium',
		ru: 'Бельгия'
	},
	BEN: {
		en: 'Benin',
		ru: 'Бенин'
	},
	BFA: {
		en: 'Burkina Faso',
		ru: 'Буркина-Фасо'
	},
	BGD: {
		en: 'Bangladesh',
		ru: 'Бангладеш'
	},
	BGR: {
		en: 'Bulgaria',
		ru: 'Болгария'
	},
	BHR: {
		en: 'Bahrain',
		ru: 'Бахрейн'
	},
	BHS: {
		en: 'Bahamas',
		ru: 'Багамы'
	},
	BIH: {
		en: 'Bosnia and Herzegovina',
		ru: 'Босния и Герцеговина'
	},
	BLR: {
		en: 'Belarus',
		ru: 'Беларусь'
	},
	BLZ: {
		en: 'Belize',
		ru: 'Белиз'
	},
	BOL: {
		en: 'Bolivia',
		ru: 'Боливия'
	},
	BRA: {
		en: 'Brazil',
		ru: 'Бразилия'
	},
	BRB: {
		en: 'Barbados',
		ru: 'Барбадос'
	},
	BRN: {
		en: 'Brunei',
		ru: 'Бруней'
	},
	BTN: {
		en: 'Bhutan',
		ru: 'Бутан'
	},
	BWA: {
		en: 'Botswana',
		ru: 'Ботсвана'
	},
	CAN: {
		en: 'Canada',
		ru: 'Канада'
	},
	CHE: {
		en: 'Switzerland',
		ru: 'Швейцария'
	},
	CHL: {
		en: 'Chile',
		ru: 'Чили'
	},
	CHN: {
		en: 'China',
		ru: 'Китай'
	},
	CIV: {
		en: "Cote d'Ivoire",
		ru: "Кот-д'Ивуар"
	},
	CMR: {
		en: 'Cameroon',
		ru: 'Камерун'
	},
	COD: {
		en: 'DR Congo',
		ru: 'ДР Конго'
	},
	COG: {
		en: 'Republic of Congo',
		ru: 'Республика Конго'
	},
	COL: {
		en: 'Colombia',
		ru: 'Колумбия'
	},
	CPV: {
		en: 'Cabo Verde',
		ru: 'Кабо-Верде'
	},
	CRI: {
		en: 'Costa Rica',
		ru: 'Коста-Рика'
	},
	CUB: {
		en: 'Cuba',
		ru: 'Куба'
	},
	CYP: {
		en: 'Cyprus',
		ru: 'Кипр'
	},
	CZE: {
		en: 'Czechia',
		ru: 'Чехия'
	},
	DEU: {
		en: 'Germany',
		ru: 'Германия'
	},
	DJI: {
		en: 'Djibouti',
		ru: 'Джибути'
	},
	DMA: {
		en: 'Dominica',
		ru: 'Доминика'
	},
	DNK: {
		en: 'Denmark',
		ru: 'Дания'
	},
	DOM: {
		en: 'Dominican Republic',
		ru: 'Доминиканская Республика'
	},
	DZA: {
		en: 'Algeria',
		ru: 'Алжир'
	},
	ECU: {
		en: 'Ecuador',
		ru: 'Эквадор'
	},
	EGY: {
		en: 'Egypt',
		ru: 'Египет'
	},
	ESP: {
		en: 'Spain',
		ru: 'Испания'
	},
	EST: {
		en: 'Estonia',
		ru: 'Эстония'
	},
	ETH: {
		en: 'Ethiopia',
		ru: 'Эфиопия'
	},
	FIN: {
		en: 'Finland',
		ru: 'Финляндия'
	},
	FJI: {
		en: 'Fiji',
		ru: 'Фиджи'
	},
	FRA: {
		en: 'France',
		ru: 'Франция'
	},
	GAB: {
		en: 'Gabon',
		ru: 'Габон'
	},
	GBR: {
		en: 'United Kingdom',
		ru: 'Великобритания'
	},
	GEO: {
		en: 'Georgia',
		ru: 'Грузия'
	},
	GHA: {
		en: 'Ghana',
		ru: 'Гана'
	},
	GIN: {
		en: 'Guinea',
		ru: 'Гвинея'
	},
	GMB: {
		en: 'Gambia',
		ru: 'Гамбия'
	},
	GRC: {
		en: 'Greece',
		ru: 'Греция'
	},
	GRD: {
		en: 'Grenada',
		ru: 'Гренада'
	},
	GTM: {
		en: 'Guatemala',
		ru: 'Гватемала'
	},
	GUY: {
		en: 'Guyana',
		ru: 'Гайана'
	},
	HKG: {
		en: 'Hong Kong',
		ru: 'Гонконг'
	},
	HND: {
		en: 'Honduras',
		ru: 'Гондурас'
	},
	HRV: {
		en: 'Croatia',
		ru: 'Хорватия'
	},
	HTI: {
		en: 'Haiti',
		ru: 'Гаити'
	},
	HUN: {
		en: 'Hungary',
		ru: 'Венгрия'
	},
	IDN: {
		en: 'Indonesia',
		ru: 'Индонезия'
	},
	IND: {
		en: 'India',
		ru: 'Индия'
	},
	IRL: {
		en: 'Ireland',
		ru: 'Ирландия'
	},
	IRN: {
		en: 'Iran',
		ru: 'Иран'
	},
	IRQ: {
		en: 'Iraq',
		ru: 'Ирак'
	},
	ISL: {
		en: 'Iceland',
		ru: 'Исландия'
	},
	ISR: {
		en: 'Israel',
		ru: 'Израиль'
	},
	ITA: {
		en: 'Italy',
		ru: 'Италия'
	},
	JAM: {
		en: 'Jamaica',
		ru: 'Ямайка'
	},
	JOR: {
		en: 'Jordan',
		ru: 'Иордания'
	},
	JPN: {
		en: 'Japan',
		ru: 'Япония'
	},
	KAZ: {
		en: 'Kazakhstan',
		ru: 'Казахстан'
	},
	KEN: {
		en: 'Kenya',
		ru: 'Кения'
	},
	KGZ: {
		en: 'Kyrgyzstan',
		ru: 'Кыргызстан'
	},
	KHM: {
		en: 'Cambodia',
		ru: 'Камбоджа'
	},
	KNA: {
		en: 'Saint Kitts and Nevis',
		ru: 'Сент-Китс и Невис'
	},
	KOR: {
		en: 'South Korea',
		ru: 'Южная Корея'
	},
	KWT: {
		en: 'Kuwait',
		ru: 'Кувейт'
	},
	LAO: {
		en: 'Laos',
		ru: 'Лаос'
	},
	LBN: {
		en: 'Lebanon',
		ru: 'Ливан'
	},
	LBR: {
		en: 'Liberia',
		ru: 'Либерия'
	},
	LBY: {
		en: 'Libya',
		ru: 'Ливия'
	},
	LCA: {
		en: 'Saint Lucia',
		ru: 'Сент-Люсия'
	},
	LIE: {
		en: 'Liechtenstein',
		ru: 'Лихтенштейн'
	},
	LKA: {
		en: 'Sri Lanka',
		ru: 'Шри-Ланка'
	},
	LSO: {
		en: 'Lesotho',
		ru: 'Лесото'
	},
	LTU: {
		en: 'Lithuania',
		ru: 'Литва'
	},
	LUX: {
		en: 'Luxembourg',
		ru: 'Люксембург'
	},
	LVA: {
		en: 'Latvia',
		ru: 'Латвия'
	},
	MAC: {
		en: 'Macao',
		ru: 'Макао'
	},
	MAR: {
		en: 'Morocco',
		ru: 'Марокко'
	},
	MCO: {
		en: 'Monaco',
		ru: 'Монако'
	},
	MDA: {
		en: 'Moldova',
		ru: 'Молдова'
	},
	MDG: {
		en: 'Madagascar',
		ru: 'Мадагаскар'
	},
	MDV: {
		en: 'Maldives',
		ru: 'Мальдивы'
	},
	MEX: {
		en: 'Mexico',
		ru: 'Мексика'
	},
	MKD: {
		en: 'North Macedonia',
		ru: 'Северная Македония'
	},
	MLI: {
		en: 'Mali',
		ru: 'Мали'
	},
	MLT: {
		en: 'Malta',
		ru: 'Мальта'
	},
	MMR: {
		en: 'Myanmar',
		ru: 'Мьянма'
	},
	MNE: {
		en: 'Montenegro',
		ru: 'Черногория'
	},
	MNG: {
		en: 'Mongolia',
		ru: 'Монголия'
	},
	MOZ: {
		en: 'Mozambique',
		ru: 'Мозамбик'
	},
	MRT: {
		en: 'Mauritania',
		ru: 'Мавритания'
	},
	MUS: {
		en: 'Mauritius',
		ru: 'Маврикий'
	},
	MWI: {
		en: 'Malawi',
		ru: 'Малави'
	},
	MYS: {
		en: 'Malaysia',
		ru: 'Малайзия'
	},
	NAM: {
		en: 'Namibia',
		ru: 'Намибия'
	},
	NER: {
		en: 'Niger',
		ru: 'Нигер'
	},
	NGA: {
		en: 'Nigeria',
		ru: 'Нигерия'
	},
	NIC: {
		en: 'Nicaragua',
		ru: 'Никарагуа'
	},
	NLD: {
		en: 'Netherlands',
		ru: 'Нидерланды'
	},
	NOR: {
		en: 'Norway',
		ru: 'Норвегия'
	},
	NPL: {
		en: 'Nepal',
		ru: 'Непал'
	},
	NZL: {
		en: 'New Zealand',
		ru: 'Новая Зеландия'
	},
	OMN: {
		en: 'Oman',
		ru: 'Оман'
	},
	PAK: {
		en: 'Pakistan',
		ru: 'Пакистан'
	},
	PAN: {
		en: 'Panama',
		ru: 'Панама'
	},
	PER: {
		en: 'Peru',
		ru: 'Перу'
	},
	PHL: {
		en: 'Philippines',
		ru: 'Филиппины'
	},
	PNG: {
		en: 'Papua New Guinea',
		ru: 'Папуа — Новая Гвинея'
	},
	POL: {
		en: 'Poland',
		ru: 'Польша'
	},
	PRI: {
		en: 'Puerto Rico',
		ru: 'Пуэрто-Рико'
	},
	PRK: {
		en: 'North Korea',
		ru: 'КНДР'
	},
	PRT: {
		en: 'Portugal',
		ru: 'Португалия'
	},
	PRY: {
		en: 'Paraguay',
		ru: 'Парагвай'
	},
	PSE: {
		en: 'Palestine',
		ru: 'Палестина'
	},
	QAT: {
		en: 'Qatar',
		ru: 'Катар'
	},
	ROU: {
		en: 'Romania',
		ru: 'Румыния'
	},
	RUS: {
		en: 'Russia',
		ru: 'Россия'
	},
	RWA: {
		en: 'Rwanda',
		ru: 'Руанда'
	},
	SAU: {
		en: 'Saudi Arabia',
		ru: 'Саудовская Аравия'
	},
	SDN: {
		en: 'Sudan',
		ru: 'Судан'
	},
	SEN: {
		en: 'Senegal',
		ru: 'Сенегал'
	},
	SGP: {
		en: 'Singapore',
		ru: 'Сингапур'
	},
	SLB: {
		en: 'Solomon Islands',
		ru: 'Соломоновы Острова'
	},
	SLE: {
		en: 'Sierra Leone',
		ru: 'Сьерра-Леоне'
	},
	SLV: {
		en: 'El Salvador',
		ru: 'Сальвадор'
	},
	SMR: {
		en: 'San Marino',
		ru: 'Сан-Марино'
	},
	SOM: {
		en: 'Somalia',
		ru: 'Сомали'
	},
	SRB: {
		en: 'Serbia',
		ru: 'Сербия'
	},
	SSD: {
		en: 'South Sudan',
		ru: 'Южный Судан'
	},
	SUR: {
		en: 'Suriname',
		ru: 'Суринам'
	},
	SVK: {
		en: 'Slovakia',
		ru: 'Словакия'
	},
	SVN: {
		en: 'Slovenia',
		ru: 'Словения'
	},
	SWE: {
		en: 'Sweden',
		ru: 'Швеция'
	},
	SWZ: {
		en: 'Eswatini',
		ru: 'Эсватини'
	},
	SYC: {
		en: 'Seychelles',
		ru: 'Сейшелы'
	},
	SYR: {
		en: 'Syria',
		ru: 'Сирия'
	},
	TCD: {
		en: 'Chad',
		ru: 'Чад'
	},
	TGO: {
		en: 'Togo',
		ru: 'Того'
	},
	THA: {
		en: 'Thailand',
		ru: 'Таиланд'
	},
	TJK: {
		en: 'Tajikistan',
		ru: 'Таджикистан'
	},
	TKM: {
		en: 'Turkmenistan',
		ru: 'Туркменистан'
	},
	TLS: {
		en: 'Timor-Leste',
		ru: 'Восточный Тимор'
	},
	TON: {
		en: 'Tonga',
		ru: 'Тонга'
	},
	TTO: {
		en: 'Trinidad and Tobago',
		ru: 'Тринидад и Тобаго'
	},
	TUN: {
		en: 'Tunisia',
		ru: 'Тунис'
	},
	TUR: {
		en: 'Turkey',
		ru: 'Турция'
	},
	TWN: {
		en: 'Taiwan',
		ru: 'Тайвань'
	},
	TZA: {
		en: 'Tanzania',
		ru: 'Танзания'
	},
	UGA: {
		en: 'Uganda',
		ru: 'Уганда'
	},
	UKR: {
		en: 'Ukraine',
		ru: 'Украина'
	},
	URY: {
		en: 'Uruguay',
		ru: 'Уругвай'
	},
	USA: {
		en: 'United States',
		ru: 'США'
	},
	UZB: {
		en: 'Uzbekistan',
		ru: 'Узбекистан'
	},
	VCT: {
		en: 'Saint Vincent',
		ru: 'Сент-Винсент'
	},
	VEN: {
		en: 'Venezuela',
		ru: 'Венесуэла'
	},
	VNM: {
		en: 'Vietnam',
		ru: 'Вьетнам'
	},
	VUT: {
		en: 'Vanuatu',
		ru: 'Вануату'
	},
	WSM: {
		en: 'Samoa',
		ru: 'Самоа'
	},
	YEM: {
		en: 'Yemen',
		ru: 'Йемен'
	},
	ZAF: {
		en: 'South Africa',
		ru: 'ЮАР'
	},
	ZMB: {
		en: 'Zambia',
		ru: 'Замбия'
	},
	ZWE: {
		en: 'Zimbabwe',
		ru: 'Зимбабве'
	},
	ATA: {
		en: 'Antarctica',
		ru: 'Антарктида'
	},
	ATF: {
		en: 'French Southern Territories',
		ru: 'Французские Южные территории'
	},
	CAF: {
		en: 'Central African Republic',
		ru: 'Центральноафриканская Республика'
	},
	CYN: {
		en: 'Northern Cyprus',
		ru: 'Северный Кипр'
	},
	ERI: {
		en: 'Eritrea',
		ru: 'Эритрея'
	},
	ESH: {
		en: 'Western Sahara',
		ru: 'Западная Сахара'
	},
	FLK: {
		en: 'Falkland Islands',
		ru: 'Фолклендские острова'
	},
	GNB: {
		en: 'Guinea-Bissau',
		ru: 'Гвинея-Бисау'
	},
	GNQ: {
		en: 'Equatorial Guinea',
		ru: 'Экваториальная Гвинея'
	},
	GRL: {
		en: 'Greenland',
		ru: 'Гренландия'
	},
	NCL: {
		en: 'New Caledonia',
		ru: 'Новая Каледония'
	},
	SJM: {
		en: 'Svalbard',
		ru: 'Шпицберген'
	},
	SOL: {
		en: 'Somaliland',
		ru: 'Сомалиленд'
	},
	XKX: {
		en: 'Kosovo',
		ru: 'Косово'
	}
};
var RAW_DEV_ERROR_RE = /(?:^|\s)(?:sim:|rpc:|http\s*\d{3}|invalid command|unknown command|unknown method|json:|cannot unmarshal|expected_seq|head_seq|modern:cmd:|modern:err\.|\[missing:)/i;
var RAW_SNAKE_CODE_RE = /\b[a-z][a-z0-9]*(?:_[a-z0-9]+){1,}\b/;
export function formatRPCError(err, lang = 'en') {
	const ru = lang === 'ru';
	if (!err) return ru ? 'Не удалось выполнить действие.' : 'Action could not be completed.';
	const errObj = typeof err === 'object' ? err : null;
	const code = errObj ? Number(errObj.code || 0) : 0;
	let raw = typeof err === 'string' ? err : String(errObj?.rawMessage || errObj?.message || '');
	raw = raw.replace(/\s*\(-32\d{3}\)\s*$/g, '').trim();
	if (code === CODE_SEQ_MISMATCH || /expected_seq\s+\d+\s*!=\s*head_seq/i.test(raw)) return ru ? 'Состояние синхронизировано с сервером. Повторите действие.' : 'Session state synchronized. Please try again.';
	if (code === CODE_PACK_HASH_MISMATCH || /pack.?hash/i.test(raw)) return ru ? 'Версия пакетов данных не совпадает с активной симуляцией.' : 'Simulation pack version mismatch. Check active packs and reload.';
	if (code === CODE_INTERRUPT_PENDING || /interrupt pending/i.test(raw)) return ru ? 'Сначала примите текущее решение.' : 'Resolve the pending decision first.';
	if (code === CODE_IRONMAN_FORBIDDEN || /ironman/i.test(raw)) return ru ? 'Недоступно в режиме «Железная воля».' : 'Not available in Ironman mode.';
	if (code === CODE_CLIENT_TIMEOUT || /rpc timeout/i.test(raw)) return ru ? 'Превышено время ожидания ответа сервера. Повторите попытку.' : 'Server request timed out. Please try again.';
	if (code === CODE_CLIENT_NETWORK || /websocket disconnected|failed to fetch|networkerror/i.test(raw)) return ru ? 'Соединение с локальным сервером временно прервано.' : 'Connection to the local simulation server was interrupted.';
	if (!raw || raw.includes('[missing:') || RAW_DEV_ERROR_RE.test(raw) || RAW_SNAKE_CODE_RE.test(raw) || /^unknown\s+/i.test(raw)) return ru ? 'Это действие сейчас недоступно для персонажа.' : 'This action is currently unavailable.';
	return sanitizeCurrencyDisplay(raw);
}
export function mergeChronicleUnique(olderEntries, existingEntries) {
	const merged = (olderEntries ? [...olderEntries] : []).concat(existingEntries ? [...existingEntries] : []);
	const seen = /* @__PURE__ */ new Set();
	return merged.filter((e) => {
		if (!e || seen.has(e.seq)) return false;
		seen.add(e.seq);
		return true;
	});
}
export function classifyTickDeltaPush(delta, headSeq, advanceInFlight) {
	if (!delta) return 'skip';
	if (advanceInFlight) return 'skip';
	if (delta.to_seq <= headSeq) return 'skip';
	if (delta.from_seq !== headSeq) return 'resync';
	return 'apply';
}
export function nextReconnectDelay(currentDelay, maxDelay = 3e4) {
	const cur = Math.max(250, Number(currentDelay || 1e3));
	return Math.min(cur * 2, maxDelay);
}
export function shouldIgnoreGlobalShortcut(targetTagName, hasOpenDialog) {
	if (hasOpenDialog) return true;
	const tag = String(targetTagName || '').toUpperCase();
	return tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT';
}
export function renderSkeleton(variant = 'kpi-table', lang = 'en') {
	const lbl = lang === 'ru' ? 'Загрузка' : 'Loading';
	const line = (wCls, twW, lg = false) => `<div class="${cx(lg ? TW.skeletonLineLg : TW.skeletonLine, wCls, twW)}"></div>`;
	if (variant === 'profile') return `
      <div class="${TW.skeletonStack}" aria-busy="true" aria-label="${lbl}">
        <div class="${TW.cardGrid2}">
          <div class="${TW.skeletonCard}">${line('sk-w-45', 'w-9/20', true)}${line('sk-w-80', 'w-4/5')}${line('sk-w-65', 'w-13/20')}${line('sk-w-90', 'w-9/10')}</div>
          <div class="${TW.skeletonCard}">${line('sk-w-45', 'w-9/20', true)}${line('sk-w-90', 'w-9/10')}${line('sk-w-75', 'w-3/4')}${line('sk-w-85', 'w-17/20')}</div>
        </div>
      </div>`;
	if (variant === 'map') return `
      <div class="${TW.skeletonStack}" aria-busy="true" aria-label="${lbl}">
        <div class="${cx(TW.skeletonCard, TW.skeletonMapBox)}"></div>
        <div class="${TW.skeletonKpiGrid}"><div class="${TW.skeletonKpi}"></div><div class="${TW.skeletonKpi}"></div><div class="${TW.skeletonKpi}"></div><div class="${TW.skeletonKpi}"></div></div>
      </div>`;
	if (variant === 'cards') return `
      <div class="${TW.skeletonStack}" aria-busy="true" aria-label="${lbl}">
        <div class="${TW.cardGrid2}">
          <div class="${TW.skeletonCard}">${line('sk-w-60', 'w-3/5', true)}${line('sk-w-90', 'w-9/10')}${line('sk-w-70', 'w-7/10')}</div>
          <div class="${TW.skeletonCard}">${line('sk-w-50', 'w-1/2', true)}${line('sk-w-85', 'w-17/20')}${line('sk-w-65', 'w-13/20')}</div>
        </div>
      </div>`;
	return `
    <div class="${TW.skeletonStack}" aria-busy="true" aria-label="${lbl}">
      <div class="${TW.skeletonKpiGrid}"><div class="${TW.skeletonKpi}"></div><div class="${TW.skeletonKpi}"></div><div class="${TW.skeletonKpi}"></div><div class="${TW.skeletonKpi}"></div></div>
      <div class="${TW.skeletonCard}">
        ${line('sk-w-35', 'w-7/20', true)}
        ${line('sk-w-100', 'w-full')}
        ${line('sk-w-95', 'w-19/20')}
        ${line('sk-w-85', 'w-17/20')}
      </div>
    </div>`;
}
export function setButtonLoading(btn, loading) {
	if (!btn || typeof btn !== 'object') return;
	if (loading) {
		if (btn.dataset && btn.dataset.bsLoading === '1') return;
		if (btn.dataset) btn.dataset.bsLoading = '1';
		btn.disabled = true;
		if (typeof btn.setAttribute === 'function') {
			btn.setAttribute('aria-busy', 'true');
			if (typeof btn.getAttribute === 'function' && !btn.getAttribute('aria-label')) {
				const txt = String(btn.textContent || '').trim();
				if (txt) {
					btn.setAttribute('aria-label', txt);
					if (btn.dataset) btn.dataset.bsAutoAriaLabel = '1';
				}
			}
		}
		if (btn.classList) btn.classList.add('is-loading');
	} else {
		if (btn.dataset) delete btn.dataset.bsLoading;
		btn.disabled = false;
		if (typeof btn.removeAttribute === 'function') {
			btn.removeAttribute('aria-busy');
			if (btn.dataset && btn.dataset.bsAutoAriaLabel === '1') {
				btn.removeAttribute('aria-label');
				delete btn.dataset.bsAutoAriaLabel;
			}
		}
		if (btn.classList) btn.classList.remove('is-loading');
	}
}
export function inputVal(id) {
	if (typeof document === 'undefined') return '';
	const el = document.getElementById(id);
	return el && el.value || '';
}
export function checkboxChecked(id, defaultWhenMissing = false) {
	if (typeof document === 'undefined') return defaultWhenMissing;
	const el = document.getElementById(id);
	return el ? Boolean(el.checked) : defaultWhenMissing;
}
export function dialogEl(id) {
	if (typeof document === 'undefined') return null;
	return document.getElementById(id);
}
var KNOWN_CCY_SYMBOLS = {
	USD: '$',
	EUR: '€',
	GBP: '£',
	JPY: '¥',
	RUB: '₽',
	CHF: 'CHF ',
	CNY: '¥',
	CAD: 'CA$',
	AUD: 'A$',
	INR: '₹',
	KRW: '₩',
	TRY: '₺',
	PLN: 'zł',
	BRL: 'R$'
};
export function resolveActiveDisplayCurrency(ov, prefCode) {
	const o = ov && typeof ov === 'object' ? ov : {};
	const cashLocal = o.cash_local && typeof o.cash_local === 'object' ? o.cash_local : null;
	const cashDisp = cashLocal && cashLocal.display && typeof cashLocal.display === 'object' ? cashLocal.display : null;
	const nwRes = o.net_worth_reserve && typeof o.net_worth_reserve === 'object' ? o.net_worth_reserve : null;
	const nwDisp = nwRes && nwRes.display && typeof nwRes.display === 'object' ? nwRes.display : null;
	const localCode = String(cashLocal && cashLocal.currency || o.currency || 'USD').trim().toUpperCase() || 'USD';
	const localSymbol = sanitizeCurrencyDisplay(cashLocal && cashLocal.symbol || KNOWN_CCY_SYMBOLS[localCode] || `${localCode} `);
	const rawPref = String(prefCode || '').trim().toLowerCase();
	const explicitCode = String(o.display_currency_code || cashDisp && cashDisp.currency || nwDisp && nwDisp.currency || (rawPref && rawPref !== 'local' ? rawPref : localCode)).trim().toUpperCase() || localCode;
	const explicitSym = sanitizeCurrencyDisplay(o.display_currency_symbol || cashDisp && cashDisp.symbol || nwDisp && nwDisp.symbol || (explicitCode === localCode ? localSymbol : KNOWN_CCY_SYMBOLS[explicitCode] || `${explicitCode} `));
	let displayPerLocalFx = Number(o.display_per_local_fx || 0);
	if (!(displayPerLocalFx > 0) || !Number.isFinite(displayPerLocalFx)) {
		const rawLoc = Math.abs(Number(cashLocal && cashLocal.minor_units || 0));
		const dispLoc = Math.abs(Number(cashDisp && cashDisp.minor_units || 0));
		displayPerLocalFx = rawLoc >= 100 && dispLoc > 0 ? dispLoc / rawLoc : 1;
	}
	let displayPerReserveFx = Number(o.display_per_reserve_fx || 0);
	if (!(displayPerReserveFx > 0) || !Number.isFinite(displayPerReserveFx)) {
		const rawRes = Math.abs(Number(nwRes && nwRes.minor_units || 0));
		const dispRes = Math.abs(Number(nwDisp && nwDisp.minor_units || 0));
		displayPerReserveFx = rawRes >= 100 && dispRes > 0 ? dispRes / rawRes : explicitCode === 'USD' ? 1 : displayPerLocalFx;
	}
	return {
		code: explicitCode,
		symbol: explicitSym,
		localCode,
		localSymbol,
		displayPerLocalFx,
		displayPerReserveFx,
		isConvertedFromLocal: explicitCode !== localCode || Math.abs(displayPerLocalFx - 1) > .001,
		isConvertedFromReserve: explicitCode !== 'USD' || Math.abs(displayPerReserveFx - 1) > .001
	};
}
export function displayMajorToNativeMinor(displayMajor, fxDisplayPerNative = 1) {
	const amt = Number(displayMajor);
	if (!Number.isFinite(amt) || amt <= 0) return 0;
	const fx = Number(fxDisplayPerNative);
	return Math.max(1, Math.round(amt / (Number.isFinite(fx) && fx > 0 ? fx : 1) * 100));
}
export function nativeMinorToDisplayMajor(nativeMinor, fxDisplayPerNative = 1) {
	const amt = Number(nativeMinor);
	if (!Number.isFinite(amt)) return 0;
	const fx = Number(fxDisplayPerNative);
	return Math.round(amt * (Number.isFinite(fx) && fx > 0 ? fx : 1) / 100 * 100) / 100;
}
export function formatDisplayAmountMajor(major, spec, locale = 'en-US') {
	const n = Number(major || 0);
	const absStr = Math.abs(Math.round(n)).toLocaleString(locale);
	const sign = n < 0 ? '-' : '';
	const sym = sanitizeCurrencyDisplay(spec.symbol || '').trim();
	if (sym && sym.length <= 3 && !/^[A-Z]{2,3}$/.test(sym)) return `${sign}${sym}${absStr}`;
	return `${sign}${absStr} ${spec.code || 'USD'}`;
}
export { ISO3_FALLBACK_NAMES };
