package birthseed

import (
	_ "embed"
	"strings"
)

//go:embed LICENSE
var licenseDoc string

//go:embed EULA.txt
var eulaDoc string

//go:embed NOTICE
var noticeDoc string

//go:embed THIRD_PARTY_NOTICES.md
var thirdPartyNoticesDoc string

//go:embed PRIVACY.md
var privacyDoc string

// LicenseText returns the embedded repository LICENSE summary.
func LicenseText() string { return licenseDoc }

// EULAText returns the embedded Birthseed End-User License Agreement.
func EULAText() string { return eulaDoc }

// NoticeText returns the embedded Apache-2.0 Section 4(d) NOTICE document.
func NoticeText() string { return noticeDoc }

// ThirdPartyNoticesText returns the embedded third-party Go module and open-data attributions.
func ThirdPartyNoticesText() string { return thirdPartyNoticesDoc }

// PrivacyText returns the embedded offline privacy policy and XDG storage contract.
func PrivacyText() string { return privacyDoc }

// FormatLicensesOutput renders the complete offline license, EULA summary, NOTICE,
// open-data attributions, and privacy contract for the --licenses CLI flag.
func FormatLicensesOutput() string {
	var b strings.Builder
	b.WriteString(strings.TrimSpace(NoticeText()))
	b.WriteString("\n\n===============================================================================\n")
	b.WriteString("Repository License (LICENSE)\n")
	b.WriteString("===============================================================================\n\n")
	b.WriteString(strings.TrimSpace(LicenseText()))
	b.WriteString("\n\n===============================================================================\n")
	b.WriteString("End-User License Agreement (EULA.txt)\n")
	b.WriteString("===============================================================================\n\n")
	b.WriteString(strings.TrimSpace(EULAText()))
	b.WriteString("\n\n===============================================================================\n")
	b.WriteString("Third-Party Software & Clean-Room Open-Data Notices (THIRD_PARTY_NOTICES.md)\n")
	b.WriteString("===============================================================================\n\n")
	b.WriteString(strings.TrimSpace(ThirdPartyNoticesText()))
	b.WriteString("\n\n===============================================================================\n")
	b.WriteString("Offline Privacy Policy (PRIVACY.md)\n")
	b.WriteString("===============================================================================\n\n")
	b.WriteString(strings.TrimSpace(PrivacyText()))
	b.WriteByte('\n')
	return b.String()
}
