package modern

import "strings"

// CrisisHelpline describes one 100% offline, country-localized crisis support resource (v2.14.0 D4).
type CrisisHelpline struct {
	CountryISO3 string `json:"country_iso3"`
	NameKey     string `json:"name_key"`
	Name        string `json:"name"`
	Phone       string `json:"phone"`
	Hours       string `json:"hours"`
	URL         string `json:"url"`
}

// LookupCrisisHelplines returns localized offline crisis support contacts for iso3 plus global fallback.
// Contains zero outbound HTTP calls or tracking URLs; callers render NameKey via i18n when available.
func LookupCrisisHelplines(iso3 string) []CrisisHelpline {
	code := strings.ToUpper(strings.TrimSpace(iso3))
	globalFallback := CrisisHelpline{
		CountryISO3: "GLOBAL",
		NameKey:     "modern.helpline.global",
		Name:        "Find A Helpline (International Directory)",
		Phone:       "112 / 911",
		Hours:       "24/7",
		URL:         "findahelpline.com",
	}

	var local []CrisisHelpline
	switch code {
	case "USA", "CAN":
		local = append(local, CrisisHelpline{
			CountryISO3: code,
			NameKey:     "modern.helpline.us_ca",
			Name:        "988 Suicide & Crisis Lifeline",
			Phone:       "988",
			Hours:       "24/7",
			URL:         "988lifeline.org",
		})
	case "GBR", "IRL":
		local = append(local, CrisisHelpline{
			CountryISO3: code,
			NameKey:     "modern.helpline.uk_ie",
			Name:        "Samaritans",
			Phone:       "116 123",
			Hours:       "24/7",
			URL:         "samaritans.org",
		})
	case "DEU", "AUT", "CHE":
		local = append(local, CrisisHelpline{
			CountryISO3: code,
			NameKey:     "modern.helpline.dach",
			Name:        "TelefonSeelsorge",
			Phone:       "0800 111 0 111 / 142 / 143",
			Hours:       "24/7",
			URL:         "telefonseelsorge.de",
		})
	case "FRA", "BEL":
		local = append(local, CrisisHelpline{
			CountryISO3: code,
			NameKey:     "modern.helpline.fr_be",
			Name:        "3114 Prevention Suicide",
			Phone:       "3114",
			Hours:       "24/7",
			URL:         "3114.fr",
		})
	case "RUS":
		local = append(local, CrisisHelpline{
			CountryISO3: "RUS",
			NameKey:     "modern.helpline.rus",
			Name:        "EMERCOM Psychological Aid",
			Phone:       "+7 (495) 989-50-50",
			Hours:       "24/7",
			URL:         "psi.mchs.gov.ru",
		})
	case "JPN":
		local = append(local, CrisisHelpline{
			CountryISO3: "JPN",
			NameKey:     "modern.helpline.jpn",
			Name:        "Yorisoi Hotline / TELL Japan",
			Phone:       "0120-279-338 / 0800-300-8355",
			Hours:       "24/7",
			URL:         "telljp.com",
		})
	case "KOR":
		local = append(local, CrisisHelpline{
			CountryISO3: "KOR",
			NameKey:     "modern.helpline.kor",
			Name:        "Korea Crisis Prevention Hotline",
			Phone:       "109",
			Hours:       "24/7",
			URL:         "spckorea.or.kr",
		})
	case "AUS", "NZL":
		local = append(local, CrisisHelpline{
			CountryISO3: code,
			NameKey:     "modern.helpline.au_nz",
			Name:        "Lifeline",
			Phone:       "13 11 14 (AU) / 1737 (NZ)",
			Hours:       "24/7",
			URL:         "lifeline.org.au",
		})
	case "NLD", "SWE", "NOR", "DNK", "FIN", "POL", "ESP", "ITA", "PRT", "CZE", "GRC", "ROU":
		local = append(local, CrisisHelpline{
			CountryISO3: code,
			NameKey:     "modern.helpline.eu",
			Name:        "EU Emotional Support Helpline",
			Phone:       "116 123",
			Hours:       "24/7",
			URL:         "findahelpline.com",
		})
	}
	return append(local, globalFallback)
}
