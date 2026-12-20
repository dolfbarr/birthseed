package social_test

import (
	"os"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/statsdb"
)

func TestMain(m *testing.M) {
	installSocialTestFixtures()
	os.Exit(m.Run())
}

func installSocialTestFixtures() {
	modern.SetReligionData(&modern.ReligionTableData{
		CountryProfiles: map[string]modern.CountryReligionProfile{
			"USA": {
				ISO3: "USA",
				Affiliations: []modern.ReligionWeight{
					{ID: modern.ReligionProtestant, Bps: 4500},
					{ID: modern.ReligionUnaffiliated, Bps: 3000},
					{ID: modern.ReligionCatholic, Bps: 2500},
				},
				Religiosity:       modern.ReligiosityDist{SecularBps: 3000, CulturalBps: 3500, ObservantBps: 2000, DevoutBps: 1500},
				InterfaithRateBps: 2500, YouthSwitchBps: 2200,
			},
			"DEU": {
				ISO3: "DEU",
				Affiliations: []modern.ReligionWeight{
					{ID: modern.ReligionUnaffiliated, Bps: 4600},
					{ID: modern.ReligionCatholic, Bps: 2400},
					{ID: modern.ReligionProtestant, Bps: 2200},
					{ID: modern.ReligionSunniIslam, Bps: 800},
				},
				Religiosity:       modern.ReligiosityDist{SecularBps: 4600, CulturalBps: 3800, ObservantBps: 1100, DevoutBps: 500},
				InterfaithRateBps: 2800, YouthSwitchBps: 2400,
			},
			"NGA": {
				ISO3: "NGA",
				Affiliations: []modern.ReligionWeight{
					{ID: modern.ReligionSunniIslam, Bps: 5300},
					{ID: modern.ReligionProtestant, Bps: 3500},
					{ID: modern.ReligionCatholic, Bps: 1200},
				},
				Religiosity:       modern.ReligiosityDist{SecularBps: 100, CulturalBps: 800, ObservantBps: 3600, DevoutBps: 5500},
				InterfaithRateBps: 600, YouthSwitchBps: 200,
			},
		},
	})
	pool := statsdb.CulturePool{
		First: []statsdb.BiName{
			{EN: "Liam", RU: "Лиам"},
			{EN: "Emma", RU: "Эмма"},
			{EN: "Noah", RU: "Ноа"},
			{EN: "Olivia", RU: "Оливия"},
			{EN: "Ethan", RU: "Итан"},
			{EN: "Claire", RU: "Клэр"},
			{EN: "Lucas", RU: "Лукас"},
			{EN: "Hannah", RU: "Ханна"},
		},
		Last: []statsdb.BiName{
			{EN: "Brooks", RU: "Брукс"},
			{EN: "Weber", RU: "Вебер"},
			{EN: "Carter", RU: "Картер"},
			{EN: "Morgan", RU: "Морган"},
		},
	}
	statsdb.SetNamesData(&statsdb.NamesTableData{
		CulturePools:  map[string]statsdb.CulturePool{"anglo": pool, "germanic": pool, "nigerian_yoruba": pool},
		ISOCultureMap: map[string]string{"USA": "anglo", "DEU": "germanic", "NGA": "nigerian_yoruba"},
		Nationalities: map[string]statsdb.BiName{
			"USA": {EN: "American", RU: "Американец"},
			"DEU": {EN: "German", RU: "Немец"},
			"NGA": {EN: "Nigerian", RU: "Нигериец"},
		},
	})
	statsdb.SetHeritageData(&statsdb.HeritageTableData{
		Ethnicities: []statsdb.EthnicitySpec{
			{ID: "anglo_euro_american", LabelEN: "Anglo", LabelRU: "Американец", NamingPoolID: "anglo", HeritageLangID: "english", DeclensionClass: "consonant_foreign"},
			{ID: "german", LabelEN: "German", LabelRU: "Немец", NamingPoolID: "germanic", HeritageLangID: "german", DeclensionClass: "consonant_foreign"},
			{ID: "yoruba", LabelEN: "Yoruba", LabelRU: "Йоруба", NamingPoolID: "nigerian_yoruba", HeritageLangID: "english", DeclensionClass: "indeclinable_all"},
		},
		CountryWeights: map[string][]statsdb.EthnicityWeight{
			"USA": {{EthnicityID: "anglo_euro_american", WeightBPS: 10000}},
			"DEU": {{EthnicityID: "german", WeightBPS: 10000}},
			"NGA": {{EthnicityID: "yoruba", WeightBPS: 10000}},
		},
	})
}
