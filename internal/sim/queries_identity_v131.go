package sim

import (
	"fmt"
	"slices"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/statsdb"
)

// HostLawDTO projects pure display-ready 5-axis family, union, surrogacy, LGR & care law summaries for TUI without importing modern.
type HostLawDTO struct {
	CountryISO3           string
	SummaryChip           string
	UnionTier             string
	UnionTierLabel        string
	ParentingTierLabel    string
	SurrogacyLabel        string
	LGRLabel              string
	MedLabel              string
	ForeignRecLabel       string
	PublicExprRestricted  bool
	DiscreetRecommended   bool
	CanCivilUnion         bool
	CivilUnionTargetID    kernel.EntityID
	CivilUnionTargetName  string
	CanDiscreetToggle     bool
	DiscreetTargetID      kernel.EntityID
	DiscreetTargetName    string
	DiscreetActive        bool
	CanSocialTransition   bool
	CanClinicalTransition bool
	CanLegalMarker        bool
}

// IdentityOverviewDTO projects all v0.13.1 protagonist identity, heritage, belief, church tax, and host law states as strings/flags.
type IdentityOverviewDTO struct {
	FullNameEN              string
	FullNameRU              string
	BioSexID                string
	BioSexLabel             string
	GenderID                string
	GenderLabel             string
	OrientationID           string
	OrientationLabel        string
	TransitionID            string
	TransitionLabel         string
	HeritageInline          string
	HeritageFull            string
	ReligionID              string
	ReligionLabel           string
	ReligiosityID           string
	ReligiosityLabel        string
	UpbringingReligionLabel string
	BeliefSummary           string
	CongregationActive      bool
	CongregationSummary     string
	ChurchTaxActive         bool
	ChurchTaxNotice         string
	CanChangeBelief         bool
	ChangeBeliefReason      string
	CanChurchTaxOptOut      bool
	PronounPolicy           string
	PronounPolicyLabel      string
	AgeYears                int
	HostLaw                 HostLawDTO
}

func (e *Engine) formatHeritageSummary(lang string, heritage []modern.HeritageShare) (inline string, full string) {
	if len(heritage) == 0 {
		return "", ""
	}
	norm := modern.NormalizeHeritage(heritage)
	var parts []string
	for _, h := range norm {
		if h.EthnicityID == "" || h.WeightBPS <= 0 {
			continue
		}
		label := h.EthnicityID
		if spec, ok := statsdb.LookupEthnicity(h.EthnicityID); ok {
			if lang == "ru" && spec.LabelRU != "" {
				label = spec.LabelRU
			} else if spec.LabelEN != "" {
				label = spec.LabelEN
			}
		}
		pct := (h.WeightBPS + 50) / 100
		if len(norm) == 1 && pct >= 99 {
			parts = append(parts, label)
		} else {
			parts = append(parts, fmt.Sprintf("%s %d%%", label, pct))
		}
	}
	if len(parts) == 0 {
		return "", ""
	}
	full = strings.Join(parts, " / ")
	if len(parts) > 2 {
		inline = strings.Join(parts[:2], " / ")
	} else {
		inline = full
	}
	return inline, full
}

func (e *Engine) formatBeliefSummary(lang, relID, obsID string) (relLabel, obsLabel, combined string) {
	if relID == "" {
		return "", "", ""
	}
	relLabel = e.RenderTextRef(lang, kernel.NewTextRef("modern.religion."+relID, nil))
	if obsID == "" {
		return relLabel, "", relLabel
	}
	obsLabel = e.RenderTextRef(lang, kernel.NewTextRef("modern.religiosity."+obsID, nil))
	if relID == string(modern.ReligionUnaffiliated) && obsID == string(modern.ReligiositySecular) {
		return relLabel, obsLabel, relLabel
	}
	return relLabel, obsLabel, relLabel + " · " + obsLabel
}

func (e *Engine) buildHostLawDTO(lang string, ws *kernel.WorldState, actor *kernel.Entity, pc modern.PersonComponent, iso3, cityDefID string) HostLawDTO {
	law, ok := modern.IdentityFamilyLawFor(iso3)
	if !ok {
		return HostLawDTO{CountryISO3: iso3}
	}
	effUnion := modern.EffectiveUnionTierForCity(iso3, cityDefID)
	unionLbl := e.RenderTextRef(lang, kernel.NewTextRef("modern.law.union."+string(effUnion), nil))
	parLbl := e.RenderTextRef(lang, kernel.NewTextRef("modern.law.parenting."+string(law.ParentingTier), nil))
	surrLbl := e.RenderTextRef(lang, kernel.NewTextRef("modern.law.surrogacy."+string(law.Surrogacy), nil))
	lgrLbl := e.RenderTextRef(lang, kernel.NewTextRef("modern.law.lgr."+string(law.GenderLGR), nil))
	medLbl := e.RenderTextRef(lang, kernel.NewTextRef("modern.law.med."+string(law.GenderMed), nil))
	frecLbl := e.RenderTextRef(lang, kernel.NewTextRef("modern.law.frec."+string(law.ForeignUnionRec), nil))

	lawRestrictive := effUnion == modern.UnionCriminalizedPrison || effUnion == modern.UnionCriminalizedCapital || law.PublicExpressionRestricted
	chip := unionLbl + " · " + parLbl + " · " + surrLbl

	dto := HostLawDTO{
		CountryISO3:           iso3,
		SummaryChip:           chip,
		UnionTier:             string(effUnion),
		UnionTierLabel:        unionLbl,
		ParentingTierLabel:    parLbl,
		SurrogacyLabel:        surrLbl,
		LGRLabel:              lgrLbl,
		MedLabel:              medLbl,
		ForeignRecLabel:       frecLbl,
		PublicExprRestricted:  law.PublicExpressionRestricted,
		CanSocialTransition:   pc.AgeYears >= 16,
		CanClinicalTransition: pc.AgeYears >= 16 && law.GenderMed != modern.GenderMedBanned,
		CanLegalMarker:        pc.AgeYears >= 16 && law.GenderLGR != modern.GenderLGRRestricted,
	}

	hasSameSexPartner := false
	if actor != nil && ws != nil && pc.AgeYears >= 18 {
		for _, kind := range []string{kernel.RelSpouse, kernel.RelCivilPartner, kernel.RelPartner} {
			for _, edge := range ws.Graph.Outgoing(actor.ID, kind) {
				st := modern.RelationStage(edge)
				if st == modern.StageDivorced || st == modern.StageWidowed || st == modern.StageBrokenUp {
					continue
				}
				other := ws.Entities.Get(edge.OtherEnd(actor.ID))
				if other == nil || !other.Alive {
					continue
				}
				opc, okO, _ := kernel.GetComponent[modern.PersonComponent](other, e.Components, modern.CompPerson)
				if !okO {
					continue
				}
				otherName := e.RenderTextRef(lang, other.NameRef)
				if kind == kernel.RelPartner && effUnion == modern.UnionCivilUnion &&
					(st == modern.StageEngaged || st == modern.StageCohabiting || st == modern.StageExclusive) && edge.Strength >= 70 {
					dto.CanCivilUnion = true
					dto.CivilUnionTargetID = other.ID
					dto.CivilUnionTargetName = otherName
				}
				if modern.IsSameSexCouple(pc, opc) {
					hasSameSexPartner = true
					dto.CanDiscreetToggle = true
					dto.DiscreetTargetID = other.ID
					dto.DiscreetTargetName = otherName
					dto.DiscreetActive = slices.Contains(edge.Tags, "discreet_mode")
				}
			}
		}
	}
	// UX-P0-8: Gate discreet recommendation strictly to actors whose identity or partnership is
	// actually exposed under host law (never flag cisgender heteroromantic characters).
	actorExposed := modern.IsPublicExpressionExposed(iso3, cityDefID, pc.BiologicalSex, pc.GenderIdentity, pc.RomanticOrientation, false) || hasSameSexPartner
	if lawRestrictive && actorExposed {
		dto.DiscreetRecommended = true
		dto.SummaryChip = e.RenderTextRef(lang, kernel.NewTextRef("modern.law.discreet_recommended", nil))
	}
	return dto
}

// QueryIdentityOverview returns the complete pure-string v0.13.1 identity, heritage, belief, church tax, and host law DTO.
func (e *Engine) QueryIdentityOverview(lang string) IdentityOverviewDTO {
	if e == nil || e.State == nil || e.State.ActiveActorID == 0 {
		return IdentityOverviewDTO{}
	}
	ws := e.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil {
		return IdentityOverviewDTO{}
	}
	pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	if !hasPC {
		return IdentityOverviewDTO{}
	}
	resISO := e.countryISO3For(ws, pc.ResidenceCountryID, pc.CitizenshipCountryID)
	cityDefID := ""
	if cEnt := ws.Entities.Get(pc.ResidenceCityID); cEnt != nil {
		cityDefID = cEnt.DefID
	}
	taxISO := e.countryISO3For(ws, pc.TaxResidencyCountryID, pc.ResidenceCountryID)

	pcCopy := pc
	modern.EnsurePersonIdentity(ws.Seed, actor.ID, &pcCopy)
	modern.EnsurePersonReligion(ws.Seed, actor.ID, &pcCopy, resISO, cityDefID)

	trState := pcCopy.TransitionState
	if trState == "" {
		trState = modern.TransitionNone
	}
	herInline, herFull := e.formatHeritageSummary(lang, pcCopy.Heritage)
	relLbl, obsLbl, beliefSum := e.formatBeliefSummary(lang, pcCopy.ReligionID, pcCopy.Religiosity)
	upRelLbl := ""
	if pcCopy.UpbringingReligionID != "" {
		upRelLbl = e.RenderTextRef(lang, kernel.NewTextRef("modern.religion."+pcCopy.UpbringingReligionID, nil))
	}

	congBW, _, _ := modern.CongregationStressBuffer(modern.ReligionID(pcCopy.ReligionID), modern.ReligiosityLevel(pcCopy.Religiosity))
	congActive := congBW > 0 && pcCopy.AgeYears >= 18 && !pcCopy.ChronicBurnout && (pcCopy.BandwidthUsed <= pcCopy.BandwidthCap)
	congSum := ""
	if congActive {
		congSum = e.RenderTextRef(lang, kernel.NewTextRef("ui.identity.congregation_load", nil))
	}

	churchTaxActive := pcCopy.AgeYears >= 16 && modern.ComputeMonthlyChurchTax(taxISO, cityDefID, modern.ReligionID(pcCopy.ReligionID), pcCopy.ChurchTaxOptOut, 1_000_000, 200_000) > 0
	churchTaxNotice := ""
	if prof, okP := modern.CountryReligionProfileFor(taxISO); okP && prof.ChurchTax != nil {
		if churchTaxActive {
			churchTaxNotice = e.RenderTextRef(lang, kernel.NewTextRef(prof.ChurchTax.LocaleNameKey, nil))
		} else if pcCopy.ChurchTaxOptOut {
			if lang == "ru" {
				churchTaxNotice = "Церковный налог: отказ оформлен (0%)"
			} else {
				churchTaxNotice = "Church Tax: Opted Out (0%)"
			}
		}
	}

	prevBelief := e.Preview(lang, kernel.CommandEnvelope{
		Type:    CmdChangeBelief,
		Payload: []byte(`{"mode":"step_back"}`),
	})
	canBelief := prevBelief.Valid || pcCopy.AgeYears >= 16
	beliefReason := ""
	if pcCopy.AgeYears < 16 {
		canBelief = false
		beliefReason = prevBelief.ErrorText
	} else if pcCopy.CommandCooldowns != nil && pcCopy.CommandCooldowns["change_belief"] > ws.Clock.Tick {
		canBelief = false
		beliefReason = e.FormatCommandErrorText(lang, "modern.err.belief_cooldown")
	}

	pronounPolicy := "current"
	pronounLabel := "Current Identity"
	if lang == "ru" {
		pronounLabel = "Текущая идентичность"
	}
	if pcCopy.PronounPolicy == "historical" {
		pronounPolicy = "historical"
		pronounLabel = "Historical Per-Tick"
		if lang == "ru" {
			pronounLabel = "По эпохам (истор.)"
		}
	}

	genderKey := "ui.gender." + pcCopy.GenderIdentity
	if pcCopy.AgeYears < 18 {
		switch pcCopy.GenderIdentity {
		case "man":
			genderKey = "ui.gender.boy"
		case "woman":
			genderKey = "ui.gender.girl"
		}
	}

	return IdentityOverviewDTO{
		FullNameEN:              pcCopy.FullNameEN,
		FullNameRU:              pcCopy.FullNameRU,
		BioSexID:                pcCopy.BiologicalSex,
		BioSexLabel:             e.RenderTextRef(lang, kernel.NewTextRef("ui.bio_sex."+pcCopy.BiologicalSex, nil)),
		GenderID:                pcCopy.GenderIdentity,
		GenderLabel:             e.RenderTextRef(lang, kernel.NewTextRef(genderKey, nil)),
		OrientationID:           pcCopy.RomanticOrientation,
		OrientationLabel:        e.RenderTextRef(lang, kernel.NewTextRef("ui.orient."+pcCopy.RomanticOrientation, nil)),
		TransitionID:            trState,
		TransitionLabel:         e.RenderTextRef(lang, kernel.NewTextRef("ui.transition."+trState, nil)),
		HeritageInline:          herInline,
		HeritageFull:            herFull,
		ReligionID:              pcCopy.ReligionID,
		ReligionLabel:           relLbl,
		ReligiosityID:           pcCopy.Religiosity,
		ReligiosityLabel:        obsLbl,
		UpbringingReligionLabel: upRelLbl,
		BeliefSummary:           beliefSum,
		CongregationActive:      congActive,
		CongregationSummary:     congSum,
		ChurchTaxActive:         churchTaxActive,
		ChurchTaxNotice:         churchTaxNotice,
		CanChangeBelief:         canBelief,
		ChangeBeliefReason:      beliefReason,
		CanChurchTaxOptOut:      churchTaxActive && !pcCopy.ChurchTaxOptOut,
		PronounPolicy:           pronounPolicy,
		PronounPolicyLabel:      pronounLabel,
		AgeYears:                pcCopy.AgeYears,
		HostLaw:                 e.buildHostLawDTO(lang, ws, actor, pcCopy, resISO, cityDefID),
	}
}

func partnerHostLawChip(e *Engine, lang string, ws *kernel.WorldState, actor *kernel.Entity, rel *kernel.Relation, actorPC, otherPC modern.PersonComponent, iso3, cityDefID string) string {
	switch rel.Kind {
	case kernel.RelSpouse, kernel.RelCivilPartner, kernel.RelPartner, kernel.RelFling, kernel.RelAppMatch:
	default:
		return ""
	}
	if !modern.IsSameSexCouple(actorPC, otherPC) && rel.Kind != kernel.RelCivilPartner {
		return ""
	}
	lawDTO := e.buildHostLawDTO(lang, ws, actor, actorPC, iso3, cityDefID)
	return lawDTO.SummaryChip
}

func (s *HostLawDTO) HasAnyTransitionAction() bool {
	return s.CanSocialTransition || s.CanClinicalTransition || s.CanLegalMarker
}

var _ = strings.TrimSpace
