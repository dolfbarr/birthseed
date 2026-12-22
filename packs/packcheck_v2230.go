package packs

import "fmt"

// checkRitualsAndCollections validates v2.23.0 rituals.yaml and collections.yaml definitions and EN/RU locale parity.
func checkRitualsAndCollections(b *LoadedBundle, reqLangs []string) []string {
	var errs []string
	for _, r := range b.RitualList() {
		if r.ID == "" {
			errs = append(errs, "ritual entry missing id")
			continue
		}
		if r.BandwidthCost < 1 || r.BandwidthCost > 4 {
			errs = append(errs, fmt.Sprintf("ritual %q bandwidth_cost (%d) out of [1,4]", r.ID, r.BandwidthCost))
		}
		if r.MonthlyCostUSD < 0 {
			errs = append(errs, fmt.Sprintf("ritual %q monthly_cost_usd (%d) must be >= 0", r.ID, r.MonthlyCostUSD))
		}
		if r.StressAtten < 0 || r.StressAtten > 0.05 {
			errs = append(errs, fmt.Sprintf("ritual %q stress_atten (%v) out of [0,0.05]", r.ID, r.StressAtten))
		}
		errs = append(errs, checkLocaleKeyExistsLangs(b.Catalog, reqLangs, "ritual", r.ID, r.NameKey)...)
		errs = append(errs, checkLocaleKeyExistsLangs(b.Catalog, reqLangs, "ritual", r.ID, r.DescKey)...)
		errs = append(errs, checkLocaleKeyExistsLangs(b.Catalog, reqLangs, "ritual", r.ID, r.MemoirKey)...)
	}

	for _, col := range b.CollectionList() {
		if col.ID == "" {
			errs = append(errs, "collection entry missing id")
			continue
		}
		if len(col.Pieces) != 5 {
			errs = append(errs, fmt.Sprintf("collection %q must contain exactly 5 pieces, got %d", col.ID, len(col.Pieces)))
		}
		switch col.Tier {
		case "affordable", "mid", "luxury":
		default:
			errs = append(errs, fmt.Sprintf("collection %q invalid tier %q", col.ID, col.Tier))
		}
		errs = append(errs, checkLocaleKeyExistsLangs(b.Catalog, reqLangs, "collection", col.ID, col.NameKey)...)
		errs = append(errs, checkLocaleKeyExistsLangs(b.Catalog, reqLangs, "collection", col.ID, col.DescKey)...)
		seenPiece := make(map[string]bool, len(col.Pieces))
		for _, p := range col.Pieces {
			if p.ID == "" {
				errs = append(errs, fmt.Sprintf("collection %q piece missing id", col.ID))
				continue
			}
			if seenPiece[p.ID] {
				errs = append(errs, fmt.Sprintf("collection %q duplicate piece id %q", col.ID, p.ID))
			}
			seenPiece[p.ID] = true
			if p.BasePriceUSD <= 0 {
				errs = append(errs, fmt.Sprintf("collection %q piece %q base_price_usd must be > 0", col.ID, p.ID))
			}
			switch p.Source {
			case "flea_market", "travel", "auction", "npc_gift":
			default:
				errs = append(errs, fmt.Sprintf("collection %q piece %q invalid source %q", col.ID, p.ID, p.Source))
			}
			errs = append(errs, checkLocaleKeyExistsLangs(b.Catalog, reqLangs, "collection_piece", col.ID+":"+p.ID, p.NameKey)...)
		}
	}
	return errs
}
