package birthseed

import (
	"strings"
	"testing"
)

func TestEmbeddedLegalAndPrivacyDocuments(t *testing.T) {
	t.Parallel()

	docs := []struct {
		name string
		body string
		want []string
	}{
		{"LICENSE", LicenseText(), []string{"Birthseed", "Dolf Barr", "EULA.txt", "interoperability"}},
		{"EULA.txt", EULAText(), []string{"BIRTHSEED END-USER LICENSE AGREEMENT", "Platform Subscriber Agreement", "Non-Restriction Carve-Out"}},
		{"NOTICE", NoticeText(), []string{"Birthseed", "Copyright 2011-2016 Canonical Ltd.", "Apache License, Version 2.0"}},
		{"THIRD_PARTY_NOTICES.md", ThirdPartyNoticesText(), []string{"Charmbracelet", "modernc.org/sqlite", "CC BY 4.0", "CC BY 3.0 IGO", "Non-Restriction Carve-Out"}},
		{"PRIVACY.md", PrivacyText(), []string{"state/timelines.sqlite", "config.yaml", "logs/latest.log", "worldline"}},
	}
	for _, doc := range docs {
		if strings.TrimSpace(doc.body) == "" {
			t.Fatalf("%s embedded text is empty", doc.name)
		}
		for _, needle := range doc.want {
			if !strings.Contains(doc.body, needle) {
				t.Fatalf("%s missing expected text %q", doc.name, needle)
			}
		}
		low := strings.ToLower(doc.body)
		for _, banned := range []string{
			"ilga", "equaldex", "williams_gai", "pew_grl", "wvs_wave7",
			"who_gisah", "who_gho", "unesco_uis", "unodc", "bis_opendata",
			"em-dat", "emdat", "swiss re",
		} {
			if strings.Contains(low, banned) {
				t.Fatalf("%s contains prohibited restricted dataset reference %q", doc.name, banned)
			}
		}
	}

	out := FormatLicensesOutput()
	for _, needle := range []string{
		"Copyright 2011-2016 Canonical Ltd.",
		"Charmbracelet",
		"SQLite",
		"CC BY 4.0",
		"CC BY 3.0 IGO",
		"Non-Restriction Carve-Out",
		"logs/latest.log",
	} {
		if !strings.Contains(out, needle) {
			t.Fatalf("FormatLicensesOutput missing %q", needle)
		}
	}
}
