package statsdb

import (
	"strings"

	"worldline/internal/kernel"
)

// GeneratedIdentity holds culturally authentic bilingual name and nationality fields.
type GeneratedIdentity struct {
	FirstNameEN   string
	LastNameEN    string
	FullNameEN    string
	FirstNameRU   string
	LastNameRU    string
	FullNameRU    string
	NationalityEN string
	NationalityRU string
	Culture       string
}

type biName struct {
	en string
	ru string
}

type culturePool struct {
	first []biName
	last  []biName
}

var culturePools = map[string]culturePool{
	"germanic": {
		first: []biName{
			{"Lukas", "Лукас"},
			{"Hannah", "Ханна"},
			{"Jonas", "Йонас"},
			{"Clara", "Клара"},
			{"Felix", "Феликс"},
			{"Lena", "Лена"},
			{"Maximilian", "Максимилиан"},
			{"Sofia", "София"},
			{"Moritz", "Мориц"},
			{"Emma", "Эмма"},
			{"Niklas", "Никлас"},
			{"Mia", "Мия"},
		},
		last: []biName{
			{"Weber", "Вебер"},
			{"Meyer", "Майер"},
			{"Wagner", "Вагнер"},
			{"Fischer", "Фишер"},
			{"Becker", "Беккер"},
			{"Hoffmann", "Хоффманн"},
			{"Richter", "Рихтер"},
			{"Klein", "Кляйн"},
			{"Schulz", "Шульц"},
			{"Neumann", "Нойманн"},
			{"Zimmermann", "Циммерманн"},
			{"Braun", "Браун"},
		},
	},
	"anglo": {
		first: []biName{
			{"Ethan", "Итан"},
			{"Claire", "Клэр"},
			{"Noah", "Ноа"},
			{"Maya", "Майя"},
			{"Liam", "Лиам"},
			{"Olivia", "Оливия"},
			{"Daniel", "Дэниел"},
			{"Grace", "Грейс"},
			{"Owen", "Оуэн"},
			{"Hannah", "Ханна"},
			{"Caleb", "Калеб"},
			{"Chloe", "Хлоя"},
		},
		last: []biName{
			{"Brooks", "Брукс"},
			{"Bennett", "Беннетт"},
			{"Carter", "Картер"},
			{"Hayes", "Хейз"},
			{"Morgan", "Морган"},
			{"Foster", "Фостер"},
			{"Reed", "Рид"},
			{"Parker", "Паркер"},
			{"Collins", "Коллинз"},
			{"Sullivan", "Салливан"},
			{"Turner", "Тёрнер"},
			{"Mitchell", "Митчелл"},
		},
	},
	"japanese": {
		first: []biName{
			{"Haruki", "Харуки"},
			{"Yui", "Юи"},
			{"Ren", "Рэн"},
			{"Hina", "Хина"},
			{"Sora", "Сора"},
			{"Aoi", "Аои"},
			{"Kaito", "Кайто"},
			{"Sakura", "Сакура"},
			{"Yuto", "Юто"},
			{"Mei", "Мэй"},
			{"Daiki", "Дайки"},
			{"Rina", "Рина"},
		},
		last: []biName{
			{"Sato", "Сато"},
			{"Takahashi", "Такахаси"},
			{"Watanabe", "Ватанабэ"},
			{"Tanaka", "Танака"},
			{"Kobayashi", "Кобаяси"},
			{"Nakamura", "Накамура"},
			{"Yamamoto", "Ямамото"},
			{"Ito", "Ито"},
			{"Fujimoto", "Фудзимото"},
			{"Shimizu", "Симидзу"},
			{"Mori", "Мори"},
			{"Hayashi", "Хаяси"},
		},
	},
	"west_african": {
		first: []biName{
			{"Chinedu", "Чинеду"},
			{"Amara", "Амара"},
			{"Tunde", "Тунде"},
			{"Zainab", "Зайнаб"},
			{"Kofi", "Кофи"},
			{"Ngozi", "Нгози"},
			{"Emeka", "Эмека"},
			{"Amina", "Амина"},
			{"Segun", "Сегун"},
			{"Adaeze", "Адаэзе"},
			{"Babatunde", "Бабатунде"},
			{"Chiamaka", "Чиамака"},
		},
		last: []biName{
			{"Okafor", "Окафор"},
			{"Adeyemi", "Адейеми"},
			{"Balogun", "Балогун"},
			{"Mensah", "Менса"},
			{"Eze", "Эзе"},
			{"Ogunleye", "Огунлейе"},
			{"Diallo", "Диалло"},
			{"Nwosu", "Нвосу"},
			{"Adebayo", "Адебайо"},
			{"Chukwu", "Чукву"},
			{"Lawal", "Лаваль"},
			{"Boateng", "Боатенг"},
		},
	},
	"turkish": {
		first: []biName{
			{"Emre", "Эмре"},
			{"Elif", "Элиф"},
			{"Kerem", "Керем"},
			{"Zeynep", "Зейнеп"},
			{"Mert", "Мерт"},
			{"Defne", "Дефне"},
			{"Deniz", "Дениз"},
			{"Selin", "Селин"},
			{"Arda", "Арда"},
			{"Ece", "Эдже"},
			{"Kaan", "Каан"},
			{"Derya", "Дерья"},
		},
		last: []biName{
			{"Yilmaz", "Йылмаз"},
			{"Kaya", "Кая"},
			{"Demir", "Демир"},
			{"Celik", "Челик"},
			{"Sahin", "Шахин"},
			{"Yildiz", "Йылдыз"},
			{"Aydin", "Айдын"},
			{"Ozturk", "Озтюрк"},
			{"Arslan", "Арслан"},
			{"Dogan", "Доган"},
			{"Koc", "Коч"},
			{"Kurt", "Курт"},
		},
	},
	"southeast_asian": {
		first: []biName{
			{"Wei Lin", "Вэй Лин"},
			{"Mei Ling", "Мэй Лин"},
			{"Arif", "Ариф"},
			{"Siti", "Сити"},
			{"Jia Hao", "Цзя Хао"},
			{"Nadia", "Надя"},
			{"Minh", "Минь"},
			{"Hui Min", "Хуэй Минь"},
			{"Rizky", "Ризки"},
			{"Linh", "Линь"},
			{"Daniel", "Дэниел"},
			{"Ananya", "Ананья"},
		},
		last: []biName{
			{"Tan", "Тан"},
			{"Lim", "Лим"},
			{"Lee", "Ли"},
			{"Ng", "Нг"},
			{"Pratama", "Пратама"},
			{"Nguyen", "Нгуен"},
			{"Wong", "Вонг"},
			{"Rahman", "Рахман"},
			{"Chong", "Чонг"},
			{"Santoso", "Сантосо"},
			{"Pham", "Фам"},
			{"Goh", "Го"},
		},
	},
	"east_slavic": {
		first: []biName{
			{"Alexey", "Алексей"},
			{"Alina", "Алина"},
			{"Dmitry", "Дмитрий"},
			{"Elena", "Елена"},
			{"Sergey", "Сергей"},
			{"Maria", "Мария"},
			{"Ivan", "Иван"},
			{"Daria", "Дарья"},
			{"Kirill", "Кирилл"},
			{"Polina", "Полина"},
			{"Andrey", "Андрей"},
			{"Anna", "Анна"},
		},
		last: []biName{
			{"Sokolov", "Соколов"},
			{"Morozov", "Морозов"},
			{"Volkov", "Волков"},
			{"Orlov", "Орлов"},
			{"Kuznetsov", "Кузнецов"},
			{"Lebedev", "Лебедев"},
			{"Smirnov", "Смирнов"},
			{"Novikov", "Новиков"},
			{"Fedorov", "Фёдоров"},
			{"Petrov", "Петров"},
			{"Vasiliev", "Васильев"},
			{"Pavlov", "Павлов"},
		},
	},
	"balkan_slavic": {
		first: []biName{
			{"Marko", "Марко"},
			{"Milica", "Милица"},
			{"Nikola", "Никола"},
			{"Jovana", "Йована"},
			{"Luka", "Лука"},
			{"Ana", "Ана"},
			{"Stefan", "Стефан"},
			{"Ivana", "Ивана"},
			{"Filip", "Филип"},
			{"Maja", "Майя"},
			{"Tomasz", "Томаш"},
			{"Klara", "Клара"},
		},
		last: []biName{
			{"Petrovic", "Петрович"},
			{"Jovanovic", "Йованович"},
			{"Kovacevic", "Ковачевич"},
			{"Nikolic", "Николич"},
			{"Markovic", "Маркович"},
			{"Djordjevic", "Джорджевич"},
			{"Novak", "Новак"},
			{"Kowalski", "Ковальский"},
			{"Horvat", "Хорват"},
			{"Popovic", "Попович"},
			{"Stojanovic", "Стоянович"},
			{"Dvorak", "Дворжак"},
		},
	},
	"french": {
		first: []biName{
			{"Lucas", "Лукас"},
			{"Camille", "Камиль"},
			{"Hugo", "Юго"},
			{"Chloe", "Хлоя"},
			{"Louis", "Луи"},
			{"Manon", "Манон"},
			{"Arthur", "Артюр"},
			{"Lea", "Леа"},
		},
		last: []biName{
			{"Moreau", "Моро"},
			{"Laurent", "Лоран"},
			{"Lefevre", "Лефевр"},
			{"Roux", "Ру"},
			{"Girard", "Жирар"},
			{"Mercier", "Мерсье"},
			{"Dupont", "Дюпон"},
			{"Fontaine", "Фонтен"},
		},
	},
	"hispanic": {
		first: []biName{
			{"Mateo", "Матео"},
			{"Sofia", "София"},
			{"Diego", "Диего"},
			{"Valentina", "Валентина"},
			{"Lucas", "Лукас"},
			{"Camila", "Камила"},
			{"Santiago", "Сантьяго"},
			{"Lucia", "Лусия"},
		},
		last: []biName{
			{"Herrera", "Эррера"},
			{"Vargas", "Варгас"},
			{"Mendoza", "Мендоса"},
			{"Castillo", "Кастильо"},
			{"Rojas", "Рохас"},
			{"Navarro", "Наварро"},
			{"Salazar", "Саласар"},
			{"Morales", "Моралес"},
		},
	},
	"lusophone": {
		first: []biName{
			{"Gabriel", "Габриэл"},
			{"Beatriz", "Беатрис"},
			{"Rafael", "Рафаэл"},
			{"Helena", "Элена"},
			{"Pedro", "Педру"},
			{"Mariana", "Мариана"},
			{"Tiago", "Тьягу"},
			{"Laura", "Лаура"},
		},
		last: []biName{
			{"Silva", "Силва"},
			{"Almeida", "Алмейда"},
			{"Oliveira", "Оливейра"},
			{"Costa", "Коста"},
			{"Ferreira", "Феррейра"},
			{"Pereira", "Перейра"},
			{"Ribeiro", "Рибейру"},
			{"Carvalho", "Карвалью"},
		},
	},
	"italian": {
		first: []biName{
			{"Matteo", "Маттео"},
			{"Giulia", "Джулия"},
			{"Lorenzo", "Лоренцо"},
			{"Chiara", "Кьяра"},
			{"Marco", "Марко"},
			{"Elena", "Элена"},
			{"Alessandro", "Алессандро"},
			{"Sara", "Сара"},
		},
		last: []biName{
			{"Conti", "Конти"},
			{"Moretti", "Моретти"},
			{"Rossi", "Росси"},
			{"Bianchi", "Бьянки"},
			{"Romano", "Романо"},
			{"Gallo", "Галло"},
			{"Ferrari", "Феррари"},
			{"Marino", "Марино"},
		},
	},
	"nordic": {
		first: []biName{
			{"Erik", "Эрик"},
			{"Astrid", "Астрид"},
			{"Oskar", "Оскар"},
			{"Freja", "Фрейя"},
			{"Mikkel", "Миккель"},
			{"Linnea", "Линнея"},
			{"Henrik", "Хенрик"},
			{"Ingrid", "Ингрид"},
		},
		last: []biName{
			{"Lindqvist", "Линдквист"},
			{"Bergstrom", "Бергстрём"},
			{"Holm", "Хольм"},
			{"Nyman", "Нюман"},
			{"Hansen", "Хансен"},
			{"Solberg", "Сольберг"},
			{"Korhonen", "Корхонен"},
			{"Nieminen", "Ниеминен"},
		},
	},
	"east_asian": {
		first: []biName{
			{"Jihoon", "Джихун"},
			{"Seoyeon", "Соён"},
			{"Ming", "Мин"},
			{"Yuxin", "Юйсинь"},
			{"Minjun", "Минджун"},
			{"Jieun", "Чжиын"},
			{"Hao", "Хао"},
			{"Lin", "Линь"},
		},
		last: []biName{
			{"Park", "Пак"},
			{"Kim", "Ким"},
			{"Chen", "Чэнь"},
			{"Wang", "Ван"},
			{"Zhang", "Чжан"},
			{"Choi", "Чхве"},
			{"Liu", "Лю"},
			{"Jung", "Чон"},
		},
	},
	"south_asian": {
		first: []biName{
			{"Aarav", "Аарав"},
			{"Priya", "Прия"},
			{"Rohan", "Рохан"},
			{"Ananya", "Ананья"},
			{"Vikram", "Викрам"},
			{"Meera", "Мира"},
			{"Kabir", "Кабир"},
			{"Neha", "Неха"},
		},
		last: []biName{
			{"Sharma", "Шарма"},
			{"Patel", "Патель"},
			{"Verma", "Верма"},
			{"Nair", "Наир"},
			{"Kapoor", "Капур"},
			{"Mehta", "Мехта"},
			{"Iyer", "Айер"},
			{"Gupta", "Гупта"},
		},
	},
	"mena": {
		first: []biName{
			{"Omar", "Омар"},
			{"Layla", "Лейла"},
			{"Tariq", "Тарик"},
			{"Nour", "Нур"},
			{"Karim", "Карим"},
			{"Yasmin", "Ясмин"},
			{"Zaid", "Зайд"},
			{"Salma", "Сальма"},
		},
		last: []biName{
			{"Haddad", "Хаддад"},
			{"Mansour", "Мансур"},
			{"Al-Rashid", "Аль-Рашид"},
			{"Farouk", "Фарук"},
			{"Nasser", "Насер"},
			{"Khoury", "Хури"},
			{"Saleh", "Салех"},
			{"Zayed", "Зайед"},
		},
	},
	"east_south_african": {
		first: []biName{
			{"Jabari", "Джабари"},
			{"Zuri", "Зури"},
			{"Kamau", "Камау"},
			{"Thandi", "Танди"},
			{"Dawit", "Давит"},
			{"Amani", "Амани"},
			{"Sipho", "Сифо"},
			{"Wanjiku", "Ванджику"},
		},
		last: []biName{
			{"Mwangi", "Мванги"},
			{"Ndlovu", "Ндлову"},
			{"Kenyatta", "Кеньятта"},
			{"Dlamini", "Дламини"},
			{"Bekele", "Бекеле"},
			{"Ochieng", "Очиенг"},
			{"Mokoena", "Мокоена"},
			{"Tadesse", "Тадессе"},
		},
	},
}

var isoCultureMap = map[string]string{
	"DEU": "germanic", "AUT": "germanic", "CHE": "germanic", "NLD": "germanic", "BEL": "germanic", "LUX": "germanic",
	"USA": "anglo", "GBR": "anglo", "CAN": "anglo", "AUS": "anglo", "NZL": "anglo", "IRL": "anglo",
	"JPN": "japanese",
	"NGA": "west_african", "GHA": "west_african", "SEN": "west_african", "CIV": "west_african", "CMR": "west_african", "BEN": "west_african", "TGO": "west_african", "MLI": "west_african",
	"TUR": "turkish", "AZE": "turkish", "KAZ": "turkish", "UZB": "turkish", "TKM": "turkish", "KGZ": "turkish",
	"SGP": "southeast_asian", "MYS": "southeast_asian", "IDN": "southeast_asian", "THA": "southeast_asian", "VNM": "southeast_asian", "PHL": "southeast_asian", "KHM": "southeast_asian", "LAO": "southeast_asian",
	"RUS": "east_slavic", "BLR": "east_slavic", "UKR": "east_slavic", "MDA": "east_slavic",
	"SRB": "balkan_slavic", "HRV": "balkan_slavic", "BIH": "balkan_slavic", "MNE": "balkan_slavic", "BGR": "balkan_slavic", "MKD": "balkan_slavic", "SVN": "balkan_slavic", "POL": "balkan_slavic", "CZE": "balkan_slavic", "SVK": "balkan_slavic",
	"FRA": "french", "MCO": "french", "HTI": "french",
	"ESP": "hispanic", "MEX": "hispanic", "ARG": "hispanic", "COL": "hispanic", "CHL": "hispanic", "PER": "hispanic", "VEN": "hispanic", "ECU": "hispanic", "URY": "hispanic", "PRY": "hispanic", "BOL": "hispanic", "CRI": "hispanic", "PAN": "hispanic", "CUB": "hispanic", "DOM": "hispanic", "GTM": "hispanic",
	"BRA": "lusophone", "PRT": "lusophone", "AGO": "lusophone", "MOZ": "lusophone", "CPV": "lusophone",
	"ITA": "italian", "SMR": "italian", "MLT": "italian",
	"SWE": "nordic", "NOR": "nordic", "DNK": "nordic", "FIN": "nordic", "ISL": "nordic", "EST": "nordic", "LVA": "nordic", "LTU": "nordic",
	"CHN": "east_asian", "TWN": "east_asian", "HKG": "east_asian", "KOR": "east_asian", "MNG": "east_asian",
	"IND": "south_asian", "PAK": "south_asian", "BGD": "south_asian", "LKA": "south_asian", "NPL": "south_asian",
	"ARE": "mena", "SAU": "mena", "EGY": "mena", "MAR": "mena", "DZA": "mena", "TUN": "mena", "JOR": "mena", "LBN": "mena", "QAT": "mena", "KWT": "mena", "OMN": "mena", "BHR": "mena", "IRQ": "mena", "IRN": "mena", "ISR": "mena",
	"ZAF": "east_south_african", "KEN": "east_south_african", "ETH": "east_south_african", "TZA": "east_south_african", "UGA": "east_south_african", "RWA": "east_south_african", "ZMB": "east_south_african", "ZWE": "east_south_african", "BWA": "east_south_african", "NAM": "east_south_african",
}

var nationalityByISO = map[string]biName{
	"DEU": {"German", "Немец"},
	"USA": {"American", "Американец"},
	"JPN": {"Japanese", "Японец"},
	"NGA": {"Nigerian", "Нигериец"},
	"TUR": {"Turkish", "Турок"},
	"SGP": {"Singaporean", "Сингапурец"},
	"SRB": {"Serbian", "Серб"},
	"RUS": {"Russian", "Россиянин"},
	"GBR": {"British", "Британец"},
	"FRA": {"French", "Француз"},
	"ITA": {"Italian", "Итальянец"},
	"ESP": {"Spanish", "Испанец"},
	"BRA": {"Brazilian", "Бразилец"},
	"IND": {"Indian", "Индиец"},
	"CHN": {"Chinese", "Китаец"},
	"KOR": {"Korean", "Кореец"},
	"CAN": {"Canadian", "Канадец"},
	"AUS": {"Australian", "Австралиец"},
	"CHE": {"Swiss", "Швейцарец"},
	"NLD": {"Dutch", "Голландец"},
	"SWE": {"Swedish", "Швед"},
	"NOR": {"Norwegian", "Норвежец"},
	"POL": {"Polish", "Поляк"},
	"MEX": {"Mexican", "Мексиканец"},
	"ARG": {"Argentine", "Аргентинец"},
	"ARE": {"Emirati", "Житель ОАЭ"},
	"ZAF": {"South African", "Южноафриканец"},
	"BEL": {"Belgian", "Бельгиец"},
	"AUT": {"Austrian", "Австриец"},
	"PRT": {"Portuguese", "Португалец"},
}

// GenerateIdentity deterministically creates a culturally authentic bilingual full name and nationality for iso3.
func GenerateIdentity(rng *kernel.RNG, iso3 string) GeneratedIdentity {
	code := strings.ToUpper(strings.TrimSpace(iso3))
	culture, ok := isoCultureMap[code]
	if !ok {
		culture = "anglo"
	}
	pool := culturePools[culture]
	f := pool.first[rng.IntN(len(pool.first))]
	l := pool.last[rng.IntN(len(pool.last))]

	nat, hasNat := nationalityByISO[code]
	if !hasNat {
		if code == "" {
			nat = biName{"Citizen", "Гражданин"}
		} else {
			nat = biName{code + " Citizen", "Гражданин (" + code + ")"}
		}
	}
	return GeneratedIdentity{
		FirstNameEN:   f.en,
		LastNameEN:    l.en,
		FullNameEN:    f.en + " " + l.en,
		FirstNameRU:   f.ru,
		LastNameRU:    l.ru,
		FullNameRU:    f.ru + " " + l.ru,
		NationalityEN: nat.en,
		NationalityRU: nat.ru,
		Culture:       culture,
	}
}

// ExtractSurname extracts the trailing family surname token from a bilingual full name.
func ExtractSurname(fullName string) string {
	trimmed := strings.TrimSpace(fullName)
	if idx := strings.LastIndex(trimmed, " "); idx >= 0 && idx+1 < len(trimmed) {
		return strings.TrimSpace(trimmed[idx+1:])
	}
	return trimmed
}

// GenerateRelativeIdentity deterministically creates a culturally authentic bilingual relative identity
// sharing the protagonist's family surname in EN and RU. When female is non-nil, selects strictly from
// female (odd-indexed) or male (even-indexed) first names in the culture pool.
func GenerateRelativeIdentity(rng *kernel.RNG, iso3, surnameEN, surnameRU string, female *bool) GeneratedIdentity {
	code := strings.ToUpper(strings.TrimSpace(iso3))
	culture, ok := isoCultureMap[code]
	if !ok {
		culture = "anglo"
	}
	pool := culturePools[culture]
	var f biName
	if female != nil && len(pool.first) >= 2 {
		half := len(pool.first) / 2
		idx := rng.IntN(half) * 2
		if *female {
			idx++
		}
		f = pool.first[idx]
	} else {
		f = pool.first[rng.IntN(len(pool.first))]
	}
	lastEN := strings.TrimSpace(surnameEN)
	lastRU := strings.TrimSpace(surnameRU)
	if lastEN == "" || lastRU == "" {
		l := pool.last[rng.IntN(len(pool.last))]
		if lastEN == "" {
			lastEN = l.en
		}
		if lastRU == "" {
			lastRU = l.ru
		}
	}
	nat, hasNat := nationalityByISO[code]
	if !hasNat {
		if code == "" {
			nat = biName{"Citizen", "Гражданин"}
		} else {
			nat = biName{code + " Citizen", "Гражданин (" + code + ")"}
		}
	}
	return GeneratedIdentity{
		FirstNameEN:   f.en,
		LastNameEN:    lastEN,
		FullNameEN:    f.en + " " + lastEN,
		FirstNameRU:   f.ru,
		LastNameRU:    lastRU,
		FullNameRU:    f.ru + " " + lastRU,
		NationalityEN: nat.en,
		NationalityRU: nat.ru,
		Culture:       culture,
	}
}
