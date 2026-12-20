package statsdb_test

import (
	"os"
	"testing"

	"birthseed/internal/statsdb"
)

func TestMain(m *testing.M) {
	// Exercise nil-registry guard paths before installing deterministic unit test fixtures.
	statsdb.SetNamesData(nil)
	statsdb.SetHeritageData(nil)
	_ = statsdb.HasNamesData()
	_ = statsdb.HasHeritageData()
	_ = statsdb.ExportNamesData()
	_ = statsdb.ExportHeritageData()
	_, _ = statsdb.LookupEthnicity("german")
	_ = statsdb.AllCountryEthnicityISO3s()
	_, _ = statsdb.CountryEthnicityWeights("USA")
	_, _ = statsdb.CityEthnicityWeights("modern:city:nyc")
	_ = statsdb.AllCityEthnicityOverrideIDs()

	installStatsdbTestFixtures()
	_ = statsdb.HasNamesData()
	_ = statsdb.HasHeritageData()
	_ = statsdb.ExportNamesData()
	_ = statsdb.ExportHeritageData()
	_ = statsdb.AllCityEthnicityOverrideIDs()
	os.Exit(m.Run())
}

func makeTestPool() statsdb.CulturePool {
	return statsdb.CulturePool{
		First: []statsdb.BiName{
			{EN: "Liam", RU: "Лиам"},
			{EN: "Emma", RU: "Эмма"},
			{EN: "Noah", RU: "Ноа"},
			{EN: "Olivia", RU: "Оливия"},
			{EN: "Ethan", RU: "Итан"},
			{EN: "Claire", RU: "Клэр"},
			{EN: "Lucas", RU: "Лукас"},
			{EN: "Hannah", RU: "Ханна"},
			{EN: "Owen", RU: "Оуэн"},
			{EN: "Grace", RU: "Грейс"},
			{EN: "Caleb", RU: "Калеб"},
			{EN: "Chloe", RU: "Хлоя"},
			{EN: "Daniel", RU: "Дэниел"},
			{EN: "Maya", RU: "Майя"},
			{EN: "Samuel", RU: "Сэмюэл"},
			{EN: "Emily", RU: "Эмили"},
		},
		Last: []statsdb.BiName{
			{EN: "Brooks", RU: "Брукс"},
			{EN: "Weber", RU: "Вебер"},
			{EN: "Sokolov", RU: "Соколов"},
			{EN: "Sahin", RU: "Шахин"},
			{EN: "Carter", RU: "Картер"},
			{EN: "Morgan", RU: "Морган"},
			{EN: "Reed", RU: "Рид"},
			{EN: "Turner", RU: "Тёрнер"},
		},
	}
}

func installStatsdbTestFixtures() {
	pool := makeTestPool()
	pools := map[string]statsdb.CulturePool{}
	for _, pid := range []string{
		"anglo", "germanic", "japanese", "turkish", "east_slavic", "nigerian_yoruba",
		"nigerian_hausa", "hispanic", "central_african", "south_asian_muslim",
		"persian", "mena", "greek", "caucasus", "pacific", "west_slavic", "british",
	} {
		pools[pid] = pool
	}
	statsdb.SetNamesData(&statsdb.NamesTableData{
		CulturePools: pools,
		ISOCultureMap: map[string]string{
			"USA": "anglo", "DEU": "germanic", "JPN": "japanese", "SGP": "anglo",
			"TUR": "turkish", "NGA": "nigerian_yoruba", "RUS": "east_slavic",
			"COD": "central_african", "PAK": "south_asian_muslim", "BGD": "south_asian_muslim",
			"AFG": "persian", "IRN": "persian", "YEM": "mena", "SDN": "mena",
			"GRC": "greek", "GEO": "caucasus", "FJI": "pacific", "ARE": "mena",
			"GBR": "british", "POL": "west_slavic", "CYP": "greek", "LUX": "germanic",
			"TON": "pacific", "KOR": "japanese", "HUN": "germanic", "BRA": "hispanic",
			"LAO": "japanese", "NER": "central_african", "BRN": "anglo",
		},
		Nationalities: map[string]statsdb.BiName{
			"USA": {EN: "American", RU: "Американец"},
			"DEU": {EN: "German", RU: "Немец"},
			"JPN": {EN: "Japanese", RU: "Японец"},
			"SGP": {EN: "Singaporean", RU: "Сингапурец"},
			"TUR": {EN: "Turkish", RU: "Турок"},
			"NGA": {EN: "Nigerian", RU: "Нигериец"},
			"RUS": {EN: "Russian", RU: "Россиянин"},
			"COD": {EN: "Congolese", RU: "Конголезец"},
			"PAK": {EN: "Pakistani", RU: "Пакистанец"},
			"BGD": {EN: "Bangladeshi", RU: "Бангладешец"},
			"AFG": {EN: "Afghan", RU: "Афганец"},
			"IRN": {EN: "Iranian", RU: "Иранец"},
			"YEM": {EN: "Yemeni", RU: "Йеменец"},
			"SDN": {EN: "Sudanese", RU: "Суданец"},
			"GRC": {EN: "Greek", RU: "Грек"},
			"GEO": {EN: "Georgian", RU: "Грузин"},
			"FJI": {EN: "Fijian", RU: "Фиджиец"},
			"ARE": {EN: "Emirati", RU: "Эмиратец"},
			"GBR": {EN: "British", RU: "Британец"},
			"CYP": {EN: "Cypriot", RU: "Киприот"},
			"LUX": {EN: "Luxembourgish", RU: "Житель Люксембурга"},
			"TON": {EN: "Tongan", RU: "Тонганец"},
			"KOR": {EN: "South Korean", RU: "Южнокореец"},
			"HUN": {EN: "Hungarian", RU: "Венгр"},
			"BRA": {EN: "Brazilian", RU: "Бразилец"},
			"LAO": {EN: "Lao", RU: "Лаосец"},
			"NER": {EN: "Nigerien", RU: "Житель Нигера"},
			"BRN": {EN: "Bruneian", RU: "Брунеец"},
		},
		FemRussianDemonymMap: map[string]string{
			"Россиянин":  "Россиянка",
			"Американец": "Американка",
			"Немец":      "Немка",
			"Венгр":      "Венгерка",
			"Бразилец":   "Бразильянка",
			"Лаосец":     "Лаотянка",
			"Южнокореец": "Южнокореянка",
		},
		NeutralOriginRUByISO3: map[string]string{
			"USA": "Из США", "DEU": "Из Германии", "JPN": "Из Японии", "SGP": "Из Сингапура",
			"TUR": "Из Турции", "NGA": "Из Нигерии", "RUS": "Из России", "CYP": "С Кипра",
			"LUX": "Из Люксембурга", "TON": "С Тонга", "ARE": "Из ОАЭ", "GBR": "Из Великобритании",
		},
	})

	statsdb.SetHeritageData(&statsdb.HeritageTableData{
		Ethnicities: []statsdb.EthnicitySpec{
			{ID: "anglo_euro_american", LabelEN: "Anglo-American", LabelRU: "Американец", NamingPoolID: "anglo", HeritageLangID: "english", DeclensionClass: "consonant_foreign"},
			{ID: "hispanic_latino", LabelEN: "Hispanic", LabelRU: "Латиноамериканец", NamingPoolID: "hispanic", HeritageLangID: "spanish", DeclensionClass: "vowel_a_declinable"},
			{ID: "mixed_draw", LabelEN: "Mixed", LabelRU: "Смешанное", NamingPoolID: "anglo", HeritageLangID: "english", DeclensionClass: "consonant_foreign"},
			{ID: "german", LabelEN: "German", LabelRU: "Немец", NamingPoolID: "germanic", HeritageLangID: "german", DeclensionClass: "consonant_foreign"},
			{ID: "turkish", LabelEN: "Turkish", LabelRU: "Турок", NamingPoolID: "turkish", HeritageLangID: "turkish", DeclensionClass: "consonant_foreign"},
			{ID: "polish", LabelEN: "Polish", LabelRU: "Поляк", NamingPoolID: "west_slavic", HeritageLangID: "polish", DeclensionClass: "slavic_adjectival"},
			{ID: "russian", LabelEN: "Russian", LabelRU: "Русский", NamingPoolID: "east_slavic", HeritageLangID: "russian", DeclensionClass: "slavic_possessive"},
			{ID: "yoruba", LabelEN: "Yoruba", LabelRU: "Йоруба", NamingPoolID: "nigerian_yoruba", HeritageLangID: "english", DeclensionClass: "indeclinable_all"},
			{ID: "hausa_fulani", LabelEN: "Hausa-Fulani", LabelRU: "Хауса-Фулани", NamingPoolID: "nigerian_hausa", HeritageLangID: "english", DeclensionClass: "indeclinable_all"},
			{ID: "emirati_arab", LabelEN: "Emirati Arab", LabelRU: "Эмиратец", NamingPoolID: "mena", HeritageLangID: "arabic", DeclensionClass: "consonant_foreign"},
			{ID: "british_white", LabelEN: "British", LabelRU: "Британец", NamingPoolID: "british", HeritageLangID: "english", DeclensionClass: "consonant_foreign"},
		},
		CountryWeights: map[string][]statsdb.EthnicityWeight{
			"USA": {{EthnicityID: "anglo_euro_american", WeightBPS: 6000}, {EthnicityID: "hispanic_latino", WeightBPS: 3000}, {EthnicityID: "mixed_draw", WeightBPS: 1000}},
			"DEU": {{EthnicityID: "german", WeightBPS: 7500}, {EthnicityID: "turkish", WeightBPS: 1000}, {EthnicityID: "polish", WeightBPS: 800}, {EthnicityID: "russian", WeightBPS: 700}},
			"NGA": {{EthnicityID: "hausa_fulani", WeightBPS: 5000}, {EthnicityID: "yoruba", WeightBPS: 5000}},
			"RUS": {{EthnicityID: "russian", WeightBPS: 10000}},
			"ARE": {{EthnicityID: "emirati_arab", WeightBPS: 10000}},
			"GBR": {{EthnicityID: "british_white", WeightBPS: 10000}},
		},
		CityOverrides: map[string][]statsdb.EthnicityWeight{
			"modern:city:lagos":     {{EthnicityID: "yoruba", WeightBPS: 7000}, {EthnicityID: "hausa_fulani", WeightBPS: 3000}},
			"world:city:nga_kano":   {{EthnicityID: "hausa_fulani", WeightBPS: 9000}, {EthnicityID: "yoruba", WeightBPS: 1000}},
			"modern:city:nyc":       {{EthnicityID: "anglo_euro_american", WeightBPS: 4000}, {EthnicityID: "hispanic_latino", WeightBPS: 5000}, {EthnicityID: "mixed_draw", WeightBPS: 1000}},
			"world:city:usa_miami":  {{EthnicityID: "hispanic_latino", WeightBPS: 7000}, {EthnicityID: "anglo_euro_american", WeightBPS: 3000}},
			"modern:city:berlin":    {{EthnicityID: "german", WeightBPS: 7000}, {EthnicityID: "turkish", WeightBPS: 3000}},
			"modern:city:frankfurt": {{EthnicityID: "german", WeightBPS: 6500}, {EthnicityID: "turkish", WeightBPS: 3500}},
			"world:city:rus_kazan":  {{EthnicityID: "russian", WeightBPS: 10000}},
			"world:city:gbr_london": {{EthnicityID: "british_white", WeightBPS: 10000}},
		},
	})
}
