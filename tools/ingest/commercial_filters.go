package main

import (
	"fmt"
	"path/filepath"
	"strings"
)

// Commercial open-data multi-provider ingest hygiene filters (v4.0.0 Tier 0.3 / Doc 28 §3).
// Every multi-provider dataset source passes through its automated commercial gate before
// mutating worlddata.sqlite or canonical YAML packs.

// FilterWorldBankIndicator rejects World Bank indicators sourced from restricted third parties
// (e.g., IMF IFS/WEO or UNODC VC.IHR.PSRC.P5).
func FilterWorldBankIndicator(indicatorID, sourceOrg string) error {
	id := strings.ToUpper(strings.TrimSpace(indicatorID))
	src := strings.ToLower(strings.TrimSpace(sourceOrg))
	if id == "VC.IHR.PSRC.P5" || strings.Contains(src, "unodc") {
		return fmt.Errorf("worldbank commercial filter rejected UNODC-origin series %q (%s)", indicatorID, sourceOrg)
	}
	for _, tok := range splitAlphaNumTokens(src) {
		if tok == "imf" || tok == "ifs" || tok == "weo" {
			return fmt.Errorf("worldbank commercial filter rejected IMF-origin series %q (%s)", indicatorID, sourceOrg)
		}
	}
	if strings.Contains(src, "international monetary fund") {
		return fmt.Errorf("worldbank commercial filter rejected IMF-origin series %q (%s)", indicatorID, sourceOrg)
	}
	return nil
}

// FilterUNHCRRow rejects UNHCR rows originating from third-party IDMC or UNRWA categories.
func FilterUNHCRRow(sourceOrCategory string) error {
	low := strings.ToLower(strings.TrimSpace(sourceOrCategory))
	for _, tok := range splitAlphaNumTokens(low) {
		if tok == "idmc" || tok == "unrwa" {
			return fmt.Errorf("unhcr commercial filter rejected third-party %q row", tok)
		}
	}
	return nil
}

// FilterFREDSeriesMetadata hard-rejects any FRED series whose metadata notes contain
// copyrighted or non-U.S.-federal third-party ownership restrictions.
func FilterFREDSeriesMetadata(seriesID, notes string) error {
	low := strings.ToLower(strings.TrimSpace(notes))
	for _, bad := range []string{"copyright", "all rights reserved", "s&p dow jones", "case-shiller", "moody", "bank for international settlements"} {
		if strings.Contains(low, bad) {
			return fmt.Errorf("fred commercial filter rejected copyrighted/non-federal series %q (%s)", seriesID, bad)
		}
	}
	return nil
}

// FilterHMDHFDPath rejects raw national HMD/HFD Input Data archives (excluded from CC BY 4.0);
// accepts only constructed HMD/HFD output tables.
func FilterHMDHFDPath(filePath string) error {
	low := strings.ToLower(strings.ReplaceAll(filePath, "\\", "/"))
	for _, bad := range []string{"inputdb", "input_data", "inputdata", "input data"} {
		if strings.Contains(low, bad) {
			return fmt.Errorf("hmd/hfd commercial filter rejected raw input path %q", filePath)
		}
	}
	return nil
}

// FilterIPCCClimateAsset accepts strictly numerical CSV/NetCDF ensemble datasets and rejects
// copyrighted IPCC report graphics or PDF figures.
func FilterIPCCClimateAsset(filePath string) error {
	ext := strings.ToLower(filepath.Ext(strings.TrimSpace(filePath)))
	switch ext {
	case ".csv", ".gz", ".nc", ".nc4", ".json":
		return nil
	default:
		return fmt.Errorf("ipcc commercial filter rejected non-numerical asset %q (allowed: .csv/.nc/.nc4/.json/.gz)", filePath)
	}
}

// FilterWHOEndpoint accepts strictly CC BY 4.0 data.who.int machine-readable endpoints excluding
// third-party credited rows and legacy who.int/publications bundles (CC BY-NC-SA 3.0 IGO).
func FilterWHOEndpoint(endpointURL, attribution string) error {
	u := strings.ToLower(strings.TrimSpace(endpointURL))
	if strings.Contains(u, "who.int/publications") || strings.Contains(u, "apps.who.int/iris") {
		return fmt.Errorf("who commercial filter rejected legacy publication endpoint %q", endpointURL)
	}
	if u != "" && !strings.Contains(u, "data.who.int") && !strings.Contains(u, "ghoapi.azureedge.net") {
		return fmt.Errorf("who commercial filter requires data.who.int CC BY 4.0 endpoint, got %q", endpointURL)
	}
	attr := strings.ToLower(strings.TrimSpace(attribution))
	for _, bad := range []string{"by-nc", "non-commercial", "ihme", "gbd", "unodc"} {
		if strings.Contains(attr, bad) {
			return fmt.Errorf("who commercial filter rejected third-party/NC attribution %q", attribution)
		}
	}
	return nil
}

// FilterTICPIAsset accepts strictly numerical Transparency International CPI data tables (CC BY 4.0)
// and rejects report prose/graphic PDFs or images (CC BY-ND 4.0).
func FilterTICPIAsset(filePath string) error {
	ext := strings.ToLower(filepath.Ext(strings.TrimSpace(filePath)))
	switch ext {
	case ".csv", ".tsv", ".xlsx", ".json":
		return nil
	default:
		return fmt.Errorf("ti-cpi commercial filter rejected non-tabular asset %q (CC BY-ND prose/graphics barred)", filePath)
	}
}

func splitAlphaNumTokens(s string) []string {
	return strings.FieldsFunc(s, func(r rune) bool {
		return (r < 'a' || r > 'z') && (r < '0' || r > '9')
	})
}
