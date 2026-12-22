package sim

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/statsdb"
)

// FamilyTreeNode projects one living or deceased relative across the multi-generation Family Tree.
type FamilyTreeNode struct {
	PersonID              kernel.EntityID
	Tier                  int // -2 Grandparents, -1 Parents/Aunts-Uncles, 0 Actor/Spouse/Siblings/Cousins/InLaws, +1 Children/Nieces-Nephews, +2 Grandchildren
	TierLabel             string
	Name                  string
	Relation              string
	RelationText          string
	Stage                 string
	StageText             string
	AgeYears              int
	Alive                 bool
	StatusText            string
	IsActiveActor         bool
	CityName              string
	OccupationText        string
	SpouseName            string
	ChildrenCount         int
	TypologyFogTier       int
	TypologyBadge         string
	TypologyColorHex      string
	TypologyArchetype     string
	TypologyArchetypeName string
	TypologyAxes          []int8
}

// AncestorView projects one predecessor ruler recorded along DynastyLineage.
type AncestorView struct {
	EntityID          kernel.EntityID
	Generation        int
	Name              string
	LifespanText      string
	DeathCauseText    string
	FinalNetWorthUSD  kernel.Amount
	FinalNetWorthText string
	CareerText        string
	CountryName       string
}

// FamilyTreeView aggregates the active character's generational tree, lineage archive, and heirlooms.
type FamilyTreeView struct {
	DynastyGeneration  int
	DynastySurname     string
	FounderName        string
	LivingCount        int
	DeceasedCount      int
	HeirloomCount      int
	MaxHeirloomGen     int
	HeirloomResaleText string
	Nodes              []FamilyTreeNode
	Ancestors          []AncestorView
}

func familyTreeTierInfo(tier int, ru bool) (int, string) {
	switch {
	case tier <= -2:
		if ru {
			return -2, "Бабушки и дедушки (Пок. -2)"
		}
		return -2, "Grandparents (Tier -2)"
	case tier == -1:
		if ru {
			return -1, "Родители, тёти и дяди (Пок. -1)"
		}
		return -1, "Parents & Aunts/Uncles (Tier -1)"
	case tier == 0:
		if ru {
			return 0, "Ваше поколение: супруги, братья, сёстры и кузены"
		}
		return 0, "Your Generation: Partner, Siblings, Cousins & In-Laws"
	case tier == 1:
		if ru {
			return 1, "Дети и племянники (Пок. +1)"
		}
		return 1, "Children & Nieces/Nephews (Tier +1)"
	default:
		if ru {
			return 2, "Внуки и внучки (Пок. +2)"
		}
		return 2, "Grandchildren (Tier +2)"
	}
}

func tierForRelationKind(kind string) int {
	switch kind {
	case kernel.RelGrandparent:
		return -2
	case kernel.RelParent, kernel.RelAuntUncle:
		return -1
	case kernel.RelChild, kernel.RelNieceNephew:
		return 1
	case kernel.RelGrandchild:
		return 2
	default:
		return 0
	}
}

// QueryFamilyTree returns a deterministic 5-tier multi-generation Family Tree and Dynasty Lineage view.
func (e *Engine) QueryFamilyTree(lang string) FamilyTreeView {
	ru := lang == "ru"
	v := FamilyTreeView{DynastyGeneration: 1}
	if e == nil || e.State == nil {
		return v
	}
	ws := e.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil {
		return v
	}
	apc, hasAPC, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	if !hasAPC {
		return v
	}

	v.DynastyGeneration = modern.EffectiveDynastyGeneration(apc)
	if ru {
		v.DynastySurname = apc.DynastySurnameRU
		if v.DynastySurname == "" {
			v.DynastySurname = statsdb.ExtractSurname(apc.FullNameRU)
		}
	} else {
		v.DynastySurname = apc.DynastySurnameEN
		if v.DynastySurname == "" {
			v.DynastySurname = statsdb.ExtractSurname(apc.FullNameEN)
		}
	}
	if apc.DynastyFounderID != 0 {
		if fEnt := ws.Entities.Get(apc.DynastyFounderID); fEnt != nil {
			v.FounderName = e.RenderTextRef(lang, fEnt.NameRef)
		}
	}
	if v.FounderName == "" && len(apc.DynastyLineage) > 0 {
		if ru && apc.DynastyLineage[0].FullNameRU != "" {
			v.FounderName = apc.DynastyLineage[0].FullNameRU
		} else {
			v.FounderName = apc.DynastyLineage[0].FullNameEN
		}
	}
	if v.FounderName == "" {
		v.FounderName = e.RenderTextRef(lang, actor.NameRef)
	}

	for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelOwns) {
		if itEnt := ws.Entities.Get(edge.To); itEnt != nil && itEnt.Alive && itEnt.Kind == kernel.KindItem {
			if ic, okIC, _ := kernel.GetComponent[modern.ItemComponent](itEnt, e.Components, modern.CompItem); okIC && ic.IsHeirloom {
				v.HeirloomCount++
				if ic.HeirloomGenCount > v.MaxHeirloomGen {
					v.MaxHeirloomGen = ic.HeirloomGenCount
				}
			}
		}
	}
	if bps := modern.HeirloomResaleBonusBps(v.MaxHeirloomGen); bps > 0 {
		v.HeirloomResaleText = fmt.Sprintf("+%d%%", bps/100)
	}

	resolvePersonOcc := func(ent *kernel.Entity, pc modern.PersonComponent) (string, string, string, int) {
		cityName := ""
		if cEnt := ws.Entities.Get(pc.ResidenceCityID); cEnt != nil {
			cityName = e.RenderTextRef(lang, cEnt.NameRef)
		}
		occ := ""
		if pc.Retired {
			if ru {
				occ = "На пенсии"
			} else {
				occ = "Retired"
			}
		} else if tCar, okC, _ := kernel.GetComponent[modern.CareerComponent](ent, e.Components, modern.CompCareer); okC && tCar.EmployerID != 0 && tCar.CareerDefID != "" {
			occ = e.ResolveCareerRoleLabelForEntity(lang, tCar.CareerDefID, tCar.SectorID, ent.ID)
		}
		spName := ""
		for _, rk := range []string{kernel.RelSpouse, kernel.RelCivilPartner} {
			for _, se := range ws.Graph.Outgoing(ent.ID, rk) {
				if rel := ws.Graph.Get(se.ID); rel != nil {
					st := modern.RelationStage(rel)
					if st == modern.StageDivorced || st == modern.StageSeparated {
						continue
					}
					if spEnt := ws.Entities.Get(se.OtherEnd(ent.ID)); spEnt != nil {
						spName = e.RenderTextRef(lang, spEnt.NameRef)
						break
					}
				}
			}
			if spName != "" {
				break
			}
		}
		chCount := len(ws.Graph.Outgoing(ent.ID, kernel.RelChild))
		return cityName, occ, spName, chCount
	}

	seen := map[kernel.EntityID]bool{actor.ID: true}
	city0, occ0, sp0, ch0 := resolvePersonOcc(actor, apc)
	_, tLbl0 := familyTreeTierInfo(0, ru)
	selfRelText := "You"
	if ru {
		selfRelText = "Персонаж"
	}
	selfTyp := modern.ComputeLiveTypology(ws, e.Components, actor.ID)
	selfDef := modern.ArchetypeFor(selfTyp)
	selfPal := modern.ComputeTypologyPalette(selfTyp)
	nodes := []FamilyTreeNode{{
		PersonID:              actor.ID,
		Tier:                  0,
		TierLabel:             tLbl0,
		Name:                  e.RenderTextRef(lang, actor.NameRef),
		Relation:              "self",
		RelationText:          selfRelText,
		AgeYears:              apc.AgeYears,
		Alive:                 actor.Alive,
		StatusText:            e.ResolveLivingStatus(lang, actor.Alive, actor.ID),
		IsActiveActor:         true,
		CityName:              city0,
		OccupationText:        occ0,
		SpouseName:            sp0,
		ChildrenCount:         ch0,
		TypologyFogTier:       3,
		TypologyBadge:         modern.TypologyTUIBadge(selfTyp),
		TypologyColorHex:      selfPal.DarkPrimary,
		TypologyArchetype:     selfDef.Code,
		TypologyArchetypeName: e.RenderTextRef(lang, kernel.NewTextRef(selfDef.NameKey, nil)),
		TypologyAxes:          []int8{selfTyp[0], selfTyp[1], selfTyp[2], selfTyp[3]},
	}}
	if actor.Alive {
		v.LivingCount++
	} else {
		v.DeceasedCount++
	}

	kinOrder := []string{
		kernel.RelSpouse, kernel.RelCivilPartner, kernel.RelPartner,
		kernel.RelParent, kernel.RelChild, kernel.RelGrandchild,
		kernel.RelSibling, kernel.RelGrandparent, kernel.RelAuntUncle,
		kernel.RelNieceNephew, kernel.RelCousin, kernel.RelInLaw,
	}
	for _, rk := range kinOrder {
		edges := ws.Graph.Outgoing(actor.ID, rk)
		for _, edge := range edges {
			rel := ws.Graph.Get(edge.ID)
			if rel == nil {
				continue
			}
			otherID := rel.OtherEnd(actor.ID)
			if seen[otherID] {
				continue
			}
			ent := ws.Entities.Get(otherID)
			if ent == nil || ent.Kind != kernel.KindPerson {
				continue
			}
			pc, okP, _ := kernel.GetComponent[modern.PersonComponent](ent, e.Components, modern.CompPerson)
			if !okP {
				continue
			}
			seen[otherID] = true
			if ent.Alive {
				v.LivingCount++
			} else {
				v.DeceasedCount++
			}
			relKey := rk
			if rk == kernel.RelParent {
				for _, t := range rel.Tags {
					if t == "mother" || t == "father" {
						relKey = t
						break
					}
				}
			}
			stage := modern.RelationStage(rel)
			stageText := ""
			if stage != "" && (rk == kernel.RelSpouse || rk == kernel.RelCivilPartner || rk == kernel.RelPartner || stage != modern.StageAcquaintance) {
				stageText = e.RenderTextRef(lang, kernel.NewTextRef("modern."+strings.ReplaceAll(stage, ":", "."), nil))
			}
			tier, tierLbl := familyTreeTierInfo(tierForRelationKind(rk), ru)
			cName, oText, sName, cCount := resolvePersonOcc(ent, pc)
			nTyp := e.ProjectNPCTypology(lang, pc, rel.Strength, false, true)
			nodes = append(nodes, FamilyTreeNode{
				PersonID:              otherID,
				Tier:                  tier,
				TierLabel:             tierLbl,
				Name:                  e.RenderTextRef(lang, ent.NameRef),
				Relation:              rk,
				RelationText:          e.ResolveRelationLabel(lang, relKey, ws.ActiveActorID, otherID),
				Stage:                 stage,
				StageText:             stageText,
				AgeYears:              pc.AgeYears,
				Alive:                 ent.Alive,
				StatusText:            e.ResolveLivingStatus(lang, ent.Alive, otherID),
				CityName:              cName,
				OccupationText:        oText,
				SpouseName:            sName,
				ChildrenCount:         cCount,
				TypologyFogTier:       nTyp.FogTier,
				TypologyBadge:         nTyp.Badge,
				TypologyColorHex:      nTyp.ColorHex,
				TypologyArchetype:     nTyp.ArchetypeCode,
				TypologyArchetypeName: nTyp.ArchetypeName,
				TypologyAxes:          nTyp.Axes,
			})
		}
	}

	slices.SortFunc(nodes, func(a, b FamilyTreeNode) int {
		if a.Tier != b.Tier {
			return cmp.Compare(a.Tier, b.Tier)
		}
		if a.IsActiveActor != b.IsActiveActor {
			if a.IsActiveActor {
				return -1
			}
			return 1
		}
		if a.Alive != b.Alive {
			if a.Alive {
				return -1
			}
			return 1
		}
		if a.AgeYears != b.AgeYears {
			return cmp.Compare(b.AgeYears, a.AgeYears)
		}
		return cmp.Compare(a.PersonID, b.PersonID)
	})
	v.Nodes = nodes

	tpy := ws.Clock.Calendar.TicksPerYear
	if tpy <= 0 {
		tpy = 12
	}
	for _, anc := range apc.DynastyLineage {
		name := anc.FullNameEN
		if ru && anc.FullNameRU != "" {
			name = anc.FullNameRU
		}
		startYear := ws.Clock.Calendar.StartYear + int(int64(anc.BirthTick)/tpy)
		endYear := ws.Clock.Calendar.StartYear + int(int64(anc.EndTick)/tpy)
		lifespan := fmt.Sprintf("%d–%d", startYear, endYear)
		causeTxt := ""
		if anc.DeathCauseKey != "" {
			causeTxt = e.RenderTextRef(lang, kernel.NewTextRef("modern.death_cause."+anc.DeathCauseKey, nil))
		}
		careerTxt := ""
		if anc.PeakCareerDefID != "" && e.Bundle != nil {
			if cDef, okC := e.Bundle.Careers[anc.PeakCareerDefID]; okC {
				careerTxt = e.RenderTextRef(lang, kernel.NewTextRef(cDef.NameKey, nil))
			}
		}
		countryName := anc.CountryISO3
		if anc.CountryISO3 != "" {
			if dn := e.countryDisplayNameByISO3(lang, anc.CountryISO3); dn != "" {
				countryName = dn
			}
		}
		v.Ancestors = append(v.Ancestors, AncestorView{
			EntityID:          anc.EntityID,
			Generation:        anc.Generation,
			Name:              name,
			LifespanText:      lifespan,
			DeathCauseText:    causeTxt,
			FinalNetWorthUSD:  anc.FinalNetWorthUSD,
			FinalNetWorthText: e.FormatDisplayMoney(anc.FinalNetWorthUSD, kernel.ReserveCurrency),
			CareerText:        careerTxt,
			CountryName:       countryName,
		})
	}
	return v
}
