package modern

import "strings"

// landlockedCountries lists sovereign ISO3 codes with no open-ocean coastline.
var landlockedCountries = map[string]bool{
	"AFG": true, "AND": true, "ARM": true, "AUT": true, "AZE": true,
	"BDI": true, "BFA": true, "BLR": true, "BOL": true, "BTN": true,
	"BWA": true, "CAF": true, "CHE": true, "CZE": true, "ETH": true,
	"HUN": true, "KAZ": true, "KGZ": true, "LAO": true, "LIE": true,
	"LSO": true, "LUX": true, "MDA": true, "MKD": true, "MLI": true,
	"MNG": true, "MWI": true, "NER": true, "NPL": true, "PRY": true,
	"RWA": true, "SMR": true, "SRB": true, "SSD": true, "SVK": true,
	"SWZ": true, "TCD": true, "TJK": true, "TKM": true, "UGA": true,
	"UZB": true, "VAT": true, "XKX": true, "ZMB": true, "ZWE": true,
}

// islandOrMicroCoastalStates lists island/peninsular states where all represented cities have immediate maritime access.
var islandOrMicroCoastalStates = map[string]bool{
	"ATG": true, "BHR": true, "BHS": true, "BRB": true, "BRN": true,
	"COM": true, "CPV": true, "CYP": true, "DJI": true, "DMA": true,
	"FJI": true, "FSM": true, "GMB": true, "GNB": true, "GRD": true,
	"HKG": true, "ISL": true, "JAM": true, "KIR": true, "KNA": true,
	"KWT": true, "LCA": true, "MAC": true, "MCO": true, "MDV": true,
	"MHL": true, "MLT": true, "MUS": true, "NRU": true, "PLW": true,
	"QAT": true, "SGP": true, "SLB": true, "STP": true, "SYC": true,
	"TLS": true, "TON": true, "TTO": true, "TUV": true, "VCT": true,
	"VUT": true, "WSM": true,
}

// coastalCitySlugs enumerates normalized city slugs (lowercase, underscores) with direct maritime/seaport access.
var coastalCitySlugs = map[string]bool{
	// Core & North America
	"nyc": true, "new_york": true, "miami": true, "seattle": true, "san_francisco": true,
	"los_angeles": true, "san_diego": true, "boston": true, "houston": true, "new_orleans": true,
	"tampa": true, "charleston": true, "honolulu": true, "anchorage": true, "portland": true,
	"philadelphia": true, "baltimore": true, "jacksonville": true, "savannah": true,
	"vancouver": true, "halifax": true, "victoria": true, "montreal": true, "quebec_city": true,
	"st_johns": true, "cancun": true, "veracruz": true, "acapulco": true, "tijuana": true,
	"mazatlan": true, "merida": true, "panama_city": true, "havana": true, "santo_domingo": true,
	"san_juan": true, "kingston": true, "nassau": true, "port_au_prince": true, "belize_city": true,

	// Europe & Eurasia
	"lisbon": true, "porto": true, "faro": true, "funchal": true,
	"barcelona": true, "valencia": true, "malaga": true, "bilbao": true, "palma": true,
	"las_palmas": true, "alicante": true, "cadiz": true, "vigo": true, "a_coruna": true,
	"marseille": true, "nice": true, "bordeaux": true, "nantes": true, "le_havre": true,
	"toulon": true, "montpellier": true, "brest": true,
	"naples": true, "venice": true, "genoa": true, "palermo": true, "bari": true,
	"trieste": true, "catania": true, "cagliari": true, "messina": true, "livorno": true,
	"athens": true, "thessaloniki": true, "patras": true, "heraklion": true, "piraeus": true,
	"london": true, "liverpool": true, "glasgow": true, "edinburgh": true, "bristol": true,
	"southampton": true, "belfast": true, "cardiff": true, "brighton": true, "plymouth": true,
	"aberdeen": true, "newcastle": true, "portsmouth": true,
	"dublin": true, "cork": true, "galway": true, "limerick": true,
	"amsterdam": true, "rotterdam": true, "the_hague": true, "antwerp": true, "ostend": true,
	"hamburg": true, "bremen": true, "kiel": true, "rostock": true, "lubeck": true,
	"gdansk": true, "gdynia": true, "szczecin": true,
	"copenhagen": true, "aarhus": true, "odense": true, "aalborg": true,
	"oslo": true, "bergen": true, "stavanger": true, "trondheim": true, "tromso": true,
	"stockholm": true, "gothenburg": true, "malmo": true, "helsinki": true, "turku": true, "oulu": true,
	"tallinn": true, "riga": true, "liepaja": true, "klaipeda": true,
	"split": true, "rijeka": true, "dubrovnik": true, "zadar": true, "koper": true,
	"durres": true, "bar": true, "varna": true, "burgas": true, "constanta": true,
	"odessa": true, "odesa": true, "batumi": true, "poti": true,
	"saint_petersburg": true, "st_petersburg": true, "sochi": true, "vladivostok": true,
	"kaliningrad": true, "murmansk": true, "arkhangelsk": true, "novorossiysk": true, "sevastopol": true,

	// MENA & Africa
	"istanbul": true, "izmir": true, "antalya": true, "mersin": true, "trabzon": true, "samsun": true, "bodrum": true,
	"dubai": true, "abu_dhabi": true, "sharjah": true, "doha": true, "jeddah": true, "dammam": true,
	"muscat": true, "salalah": true, "kuwait_city": true, "manama": true, "aden": true, "aqaba": true,
	"beirut": true, "tel_aviv": true, "haifa": true, "latakia": true,
	"alexandria": true, "port_said": true, "suez": true, "hurghada": true, "sharm_el_sheikh": true,
	"casablanca": true, "tangier": true, "rabat": true, "agadir": true, "tunis": true, "sfax": true,
	"algiers": true, "oran": true, "annaba": true, "tripoli": true, "benghazi": true,
	"lagos": true, "port_harcourt": true, "calabar": true, "warri": true,
	"dakar": true, "accra": true, "takoradi": true, "abidjan": true, "conakry": true, "freetown": true,
	"monrovia": true, "lome": true, "cotonou": true, "douala": true, "libreville": true, "pointe_noire": true,
	"luanda": true, "lobito": true, "walvis_bay": true, "cape_town": true, "durban": true,
	"port_elizabeth": true, "gqeberha": true, "east_london": true, "maputo": true, "beira": true,
	"dar_es_salaam": true, "zanzibar": true, "mombasa": true, "mogadishu": true, "djibouti": true,
	"massawa": true, "port_sudan": true, "nouakchott": true, "banjul": true, "bissau": true,
	"toamasina": true, "mahajanga": true, "port_louis": true,

	// South, East & Southeast Asia
	"mumbai": true, "chennai": true, "kolkata": true, "kochi": true, "visakhapatnam": true,
	"surat": true, "thiruvananthapuram": true, "mangalore": true, "goa": true, "panaji": true, "kozhikode": true,
	"karachi": true, "gwadar": true, "chittagong": true, "chattogram": true, "khulna": true, "colombo": true, "galle": true,
	"tokyo": true, "osaka": true, "nagoya": true, "yokohama": true, "kobe": true, "fukuoka": true,
	"sapporo": true, "hiroshima": true, "sendai": true, "nagasaki": true, "naha": true, "kitakyushu": true,
	"shanghai": true, "guangzhou": true, "shenzhen": true, "hangzhou": true, "qingdao": true,
	"dalian": true, "xiamen": true, "tianjin": true, "ningbo": true, "fuzhou": true, "zhuhai": true,
	"haikou": true, "sanya": true, "yantai": true, "wenzhou": true, "hong_kong": true, "macau": true,
	"busan": true, "incheon": true, "ulsan": true, "jeju": true, "yeosu": true,
	"taipei": true, "kaohsiung": true, "taichung": true, "tainan": true, "keelung": true,
	"singapore": true, "manila": true, "cebu": true, "davao": true, "iloilo": true, "zamboanga": true,
	"jakarta": true, "surabaya": true, "makassar": true, "denpasar": true, "medan": true,
	"semarang": true, "balikpapan": true, "palembang": true, "batam": true, "manado": true,
	"ho_chi_minh_city": true, "da_nang": true, "haiphong": true, "nha_trang": true, "vung_tau": true,
	"bangkok": true, "phuket": true, "pattaya": true, "chonburi": true, "songkhla": true,
	"penang": true, "george_town": true, "johor_bahru": true, "kota_kinabalu": true, "kuching": true, "malacca": true,
	"yangon": true, "sihanoukville": true, "bandar_seri_begawan": true, "dili": true,

	// Oceania & South America
	"sydney": true, "melbourne": true, "brisbane": true, "perth": true, "adelaide": true,
	"gold_coast": true, "hobart": true, "darwin": true, "cairns": true, "townsville": true,
	"wollongong": true, "geelong": true, "auckland": true, "wellington": true, "christchurch": true,
	"tauranga": true, "dunedin": true, "port_moresby": true, "lae": true, "suva": true, "nadi": true,
	"rio_de_janeiro": true, "salvador": true, "fortaleza": true, "recife": true, "porto_alegre": true,
	"santos": true, "florianopolis": true, "belem": true, "vitoria": true, "natal": true,
	"maceio": true, "joao_pessoa": true, "sao_luis": true, "aracaju": true,
	"buenos_aires": true, "mar_del_plata": true, "bahia_blanca": true, "ushuaia": true,
	"montevideo": true, "punta_del_este": true,
	"valparaiso": true, "vina_del_mar": true, "concepcion": true, "antofagasta": true, "iquique": true, "puerto_montt": true,
	"lima": true, "callao": true, "trujillo": true, "chiclayo": true, "guayaquil": true, "manta": true,
	"cartagena": true, "barranquilla": true, "santa_marta": true, "buenaventura": true,
	"maracaibo": true, "puerto_la_cruz": true, "cumana": true, "georgetown": true, "paramaribo": true,
}

// IsLandlockedCountry reports whether iso3 has no direct open-ocean coastline.
func IsLandlockedCountry(iso3 string) bool {
	return landlockedCountries[strings.ToUpper(strings.TrimSpace(iso3))]
}

func normalizeCityCoastalSlug(raw string, iso3 string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	s = strings.TrimPrefix(s, "world:city:")
	s = strings.TrimPrefix(s, "modern:city:")
	isoLow := strings.ToLower(strings.TrimSpace(iso3))
	if isoLow != "" && strings.HasPrefix(s, isoLow+"_") {
		s = strings.TrimPrefix(s, isoLow+"_")
	}
	s = strings.ReplaceAll(s, "-", "_")
	s = strings.ReplaceAll(s, " ", "_")
	s = strings.ReplaceAll(s, ".", "")
	s = strings.ReplaceAll(s, "'", "")
	return s
}

// IsCoastalCity reports whether a city has coastal/maritime access suitable for liveaboard
// sailboats and ocean-going yachts across the 186-country, 1,116-city atlas.
func IsCoastalCity(cityDefID, cityNameEN, countryISO3 string, coastalTsunamiRisk bool) bool {
	iso := strings.ToUpper(strings.TrimSpace(countryISO3))
	if iso != "" && landlockedCountries[iso] {
		return false
	}
	if coastalTsunamiRisk {
		return true
	}
	if iso != "" && islandOrMicroCoastalStates[iso] {
		return true
	}
	for _, cand := range []string{normalizeCityCoastalSlug(cityDefID, iso), normalizeCityCoastalSlug(cityNameEN, iso)} {
		if cand == "" {
			continue
		}
		if coastalCitySlugs[cand] {
			return true
		}
		if strings.HasPrefix(cand, "port_") || strings.HasPrefix(cand, "puerto_") ||
			strings.HasPrefix(cand, "cape_") || strings.HasSuffix(cand, "_bay") ||
			strings.HasSuffix(cand, "_beach") || strings.HasSuffix(cand, "_harbor") ||
			strings.HasSuffix(cand, "_harbour") || strings.HasSuffix(cand, "_coast") {
			return true
		}
	}
	return false
}
