package chronicle

import (
	"strings"

	"birthseed/internal/i18n"
	"birthseed/internal/kernel"
)

// VoiceMode controls grammatical person used when synthesizing memoir prose.
type VoiceMode string

const (
	VoiceThirdPerson  VoiceMode = "third_person"
	VoiceFirstPerson  VoiceMode = "first_person"
	VoiceSecondPerson VoiceMode = "second_person"
)

// ParseVoiceMode parses a caller voice string, defaulting to VoiceThirdPerson.
func ParseVoiceMode(raw string) VoiceMode {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "first", "first_person", "1p":
		return VoiceFirstPerson
	case "second", "second_person", "2p":
		return VoiceSecondPerson
	default:
		return VoiceThirdPerson
	}
}

// ChapterArchetype identifies the thematic arc of a biographical chapter.
type ChapterArchetype string

const (
	ArchPrologue       ChapterArchetype = "prologue"
	ArchChildhood      ChapterArchetype = "childhood"
	ArchYouthEducation ChapterArchetype = "youth_education"
	ArchEarlyCareer    ChapterArchetype = "early_career"
	ArchCareerAscent   ChapterArchetype = "career_ascent"
	ArchLoveFamily     ChapterArchetype = "love_family"
	ArchVentureWealth  ChapterArchetype = "venture_wealth"
	ArchMigration      ChapterArchetype = "migration"
	ArchCrisisTrial    ChapterArchetype = "crisis_trial"
	ArchCivicPower     ChapterArchetype = "civic_power"
	ArchAutumnWisdom   ChapterArchetype = "autumn_wisdom"
	ArchEpilogue       ChapterArchetype = "epilogue"
)

// BeatTier classifies narrative significance of a raw ChronicleEntry for Book synthesis.
type BeatTier uint8

const (
	Tier0Noise        BeatTier = iota // Global/autopilot/maintenance chatter excluded from Life Book.
	Tier1Routine                      // Repeated minor beats collapsible into aggregated summary prose.
	Tier2Milestone                    // Meaningful personal beat rendered standalone or stitched.
	Tier3TurningPoint                 // Pivotal milestone that can anchor chapter boundaries.
)

// ActorProfile provides biographical context for the focal character.
type ActorProfile struct {
	ID             kernel.EntityID
	FullName       string
	FirstName      string
	BirthCity      string
	BirthCountry   string
	CurrentCity    string
	CurrentCountry string
	CurrentRole    string
	BirthTick      kernel.Tick
	CurrentTick    kernel.Tick
	CurrentAge     int
	Alive          bool
	Retired        bool
	GenderAtTick   func(kernel.Tick) i18n.Gender
	NameAtTick     func(kernel.Tick) (fullName, firstName string)
}

// MemoirScope selects between single-character biography and full multi-generational Dynasty Saga.
type MemoirScope string

const (
	ScopeCurrentLife MemoirScope = "current_life"
	ScopeDynastySaga MemoirScope = "dynasty_saga"
)

// ParseMemoirScope parses a scope string, defaulting to ScopeCurrentLife.
func ParseMemoirScope(raw string) MemoirScope {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "dynasty", "dynasty_saga", "saga":
		return ScopeDynastySaga
	default:
		return ScopeCurrentLife
	}
}

// JournalSnapshot is a lightweight domain-decoupled snapshot of character vitals for chapter highlights.
type JournalSnapshot struct {
	Tick      kernel.Tick
	AgeYears  int
	Health    float64
	Stress    float64
	Education float64
	CashUSD   kernel.Amount
}

// NarrativeContext captures deterministic traits, wealth tier, and strain band at a beat's tick
// to select conditioned literary prose variants.
type NarrativeContext struct {
	Traits     []string
	WealthTier string // "distressed" | "modest" | "affluent" | "ultra"
	StrainBand string // "calm" | "strained" | "burnout"
}

// HeirPreHistoryProfile carries pre-succession upbringing and milestone context for Generation 2+ heirs.
type HeirPreHistoryProfile struct {
	BirthYear      int
	SuccessionAge  int
	BirthCity      string
	SchoolPlan     string
	SecondaryTrack string
	DevFocus       string
	EarnedDegrees  []string
	InitialRole    string
	SpouseName     string
	SpouseGender   i18n.Gender
	ChildrenNames  []string
	ParentMentions []kernel.ChronicleEntry
}

// DynastyMemberInput holds one generation's data for multi-generational Dynasty Saga synthesis.
type DynastyMemberInput struct {
	Generation     int
	Actor          ActorProfile
	GenderAtTick   i18n.Gender
	Entries        []kernel.ChronicleEntry
	Journal        []JournalSnapshot
	PreSuccession  *HeirPreHistoryProfile
	InheritedFrom  string
	SuccessionTick kernel.Tick
	NarrativeCtx   func(tick kernel.Tick) NarrativeContext
	PeakRole       string
	FinalNWText    string
	DeathAge       int
}

// JournalNote carries one player-authored 1-line memoir annotation woven into Life Book chapters (v2.14.0 D1).
type JournalNote struct {
	Tick kernel.Tick
	Seq  uint64
	Text string
}

// BuildInput holds all immutable inputs required to deterministically synthesize a LifeBook.
type BuildInput struct {
	Seed           uint64
	Lang           string
	Voice          VoiceMode
	Clock          kernel.Clock
	Actor          ActorProfile
	Entries        []kernel.ChronicleEntry
	Journal        []JournalSnapshot
	StarredSeqs    []uint64
	PlayerNotes    []JournalNote
	Catalog        *i18n.Catalog
	NarrativeCtx   func(tick kernel.Tick) NarrativeContext
	FormatAmount   func(amt kernel.Amount) string
	ResolveParams  func(ref kernel.TextRef, atTick kernel.Tick) map[string]i18n.Param
	RenderFallback func(ref kernel.TextRef, atTick kernel.Tick) string
}

// StatDelta summarizes one highlight metric or marker in a chapter.
// Kind distinguishes chapter telemetry ("stat_delta") from starred narrative beats ("milestone").
type StatDelta struct {
	Kind  string `json:"kind,omitempty"`
	Label string `json:"label"`
	Value string `json:"value"`
}

// Paragraph is one cohesive literary paragraph or quiet-years bridge inside a chapter.
type Paragraph struct {
	Tick     kernel.Tick `json:"tick"`
	Date     string      `json:"date"`
	AgeYears int         `json:"age_years"`
	Text     string      `json:"text"`
	Tone     string      `json:"tone,omitempty"`
	IsBridge bool        `json:"is_bridge,omitempty"`
}

// Chapter groups temporally and thematically related narrative paragraphs.
type Chapter struct {
	Number       int              `json:"number"`
	Title        string           `json:"title"`
	Archetype    ChapterArchetype `json:"archetype"`
	StartTick    kernel.Tick      `json:"start_tick"`
	EndTick      kernel.Tick      `json:"end_tick"`
	StartYear    int              `json:"start_year"`
	EndYear      int              `json:"end_year"`
	StartAge     int              `json:"start_age"`
	EndAge       int              `json:"end_age"`
	City         string           `json:"city,omitempty"`
	Generation   int              `json:"generation,omitempty"`
	ActorName    string           `json:"actor_name,omitempty"`
	IsPreHistory bool             `json:"is_pre_history,omitempty"`
	Paragraphs   []Paragraph      `json:"paragraphs,omitempty"`
	Highlights   []StatDelta      `json:"highlights,omitempty"`
}

// LifeBook is the complete chaptered literary biography ready for display and export.
type LifeBook struct {
	Title       string      `json:"title"`
	Subtitle    string      `json:"subtitle"`
	AuthorName  string      `json:"author_name"`
	Lang        string      `json:"lang"`
	Voice       VoiceMode   `json:"voice"`
	Scope       MemoirScope `json:"scope,omitempty"`
	Generations int         `json:"generations,omitempty"`
	StartYear   int         `json:"start_year"`
	EndYear     int         `json:"end_year"`
	FinalAge    int         `json:"final_age"`
	Alive       bool        `json:"alive"`
	Retired     bool        `json:"retired"`
	Chapters    []Chapter   `json:"chapters,omitempty"`
	Epilogue    string      `json:"epilogue,omitempty"`
	TotalEvents int         `json:"total_events"`
}

func ticksPerYear(c kernel.Clock) int64 {
	if c.Calendar.TicksPerYear > 0 {
		return c.Calendar.TicksPerYear
	}
	return 12
}

func ageAtTick(input BuildInput, tick kernel.Tick) int {
	tpy := ticksPerYear(input.Clock)
	if input.Actor.BirthTick > 0 || input.Actor.CurrentAge == 0 {
		if delta := int64(tick - input.Actor.BirthTick); delta >= 0 {
			return int(delta / tpy)
		}
	}
	diffYears := int((int64(input.Actor.CurrentTick) - int64(tick)) / tpy)
	age := input.Actor.CurrentAge - diffYears
	if age < 0 {
		return 0
	}
	return age
}

func normalizeLang(lang string) string {
	if lang == "ru" {
		return "ru"
	}
	return "en"
}

func actorDisplayFirstName(a ActorProfile) string {
	if s := strings.TrimSpace(a.FirstName); s != "" {
		return s
	}
	fields := strings.Fields(strings.TrimSpace(a.FullName))
	if len(fields) > 0 {
		return fields[0]
	}
	return strings.TrimSpace(a.FullName)
}
