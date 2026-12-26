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

// FamilyTreeEdge represents one pairwise genealogical or partnership link between two FamilyTreeNodes (UP-40).
type FamilyTreeEdge struct {
	FromID kernel.EntityID
	ToID   kernel.EntityID
	Kind   string   // "parent_child" | "spouse" | "partner" | "ex_partner" | "sibling"
	Stage  string   // raw relationship stage when applicable
	Tags   []string // e.g. "adoptive", "foster", "twin", "estranged"
}

// FamilyTreeNode projects one living or deceased relative across the multi-generation Family Tree.
type FamilyTreeNode struct {
	PersonID              kernel.EntityID
	ParentIDs             []kernel.EntityID
	Tier                  int // -3 Great-Grandparents, -2 Grandparents, -1 Parents/Aunts-Uncles, 0 Actor/Spouse/Siblings/Cousins/InLaws, +1 Children/Nieces-Nephews, +2 Grandchildren, +3 Great-Grandchildren
	TierLabel             string
	Name                  string
	Relation              string
	RelationText          string
	Stage                 string
	StageText             string
	BioSex                string
	BirthYear             int
	DeathYear             int
	DeathCause            string
	AgeYears              int
	Alive                 bool
	StatusText            string
	IsActiveActor         bool
	CityName              string
	OccupationText        string
	SpouseName            string
	ChildrenCount         int
	Trust                 float64
	Traits                []string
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
	Edges              []FamilyTreeEdge
	Ancestors          []AncestorView
}

func (e *Engine) familyTreeTierLabel(tier int, lang string) (int, string) {
	ru := lang == "ru"
	switch {
	case tier <= -3:
		return -3, e.RenderTextRef(lang, kernel.NewTextRef("modern.ftree.tier.great_grandparents", nil))
	case tier >= 3:
		return 3, e.RenderTextRef(lang, kernel.NewTextRef("modern.ftree.tier.great_grandchildren", nil))
	default:
		return familyTreeTierInfo(tier, ru)
	}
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
	case kernel.RelGreatGrandparent:
		return -3
	case kernel.RelGrandparent:
		return -2
	case kernel.RelParent, kernel.RelAuntUncle:
		return -1
	case kernel.RelChild, kernel.RelNieceNephew:
		return 1
	case kernel.RelGrandchild:
		return 2
	case kernel.RelGreatGrandchild:
		return 3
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

	tpy := ws.Clock.Calendar.TicksPerYear
	if tpy <= 0 {
		tpy = 12
	}
	resolveTraits := func(entID kernel.EntityID, pc modern.PersonComponent) []string {
		limit := min(len(pc.Traits), 3)
		if limit == 0 {
			return nil
		}
		out := make([]string, 0, limit)
		for i := 0; i < limit; i++ {
			out = append(out, e.RenderTextRefForEntity(lang, kernel.NewTextRef("modern.trait."+pc.Traits[i], nil), entID, 0))
		}
		return out
	}
	resolveBirthDeath := func(ent *kernel.Entity, pc modern.PersonComponent) (int, int, string) {
		birthYr := ws.Clock.Calendar.StartYear + int(int64(pc.BirthTick)/tpy)
		if pc.BirthTick == 0 && pc.AgeYears > 0 {
			birthYr = ws.Clock.Year(ws.Clock.Tick) - pc.AgeYears
		}
		var deathYr int
		var deathCause string
		if !ent.Alive {
			if pc.DeathTick > 0 {
				deathYr = ws.Clock.Calendar.StartYear + int(int64(pc.DeathTick)/tpy)
			}
			key := pc.DeathCauseKey
			if key == "" {
				key = modern.DeathCauseUnknown
			}
			deathCause = e.RenderTextRefForEntity(lang, kernel.NewTextRef("modern.death_cause."+key, nil), ent.ID, 0)
		}
		return birthYr, deathYr, deathCause
	}

	seen := map[kernel.EntityID]bool{actor.ID: true}
	city0, occ0, sp0, ch0 := resolvePersonOcc(actor, apc)
	bYr0, dYr0, dCause0 := resolveBirthDeath(actor, apc)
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
		BioSex:                apc.BiologicalSex,
		BirthYear:             bYr0,
		DeathYear:             dYr0,
		DeathCause:            dCause0,
		AgeYears:              apc.AgeYears,
		Alive:                 actor.Alive,
		StatusText:            e.ResolveLivingStatus(lang, actor.Alive, actor.ID),
		IsActiveActor:         true,
		CityName:              city0,
		OccupationText:        occ0,
		SpouseName:            sp0,
		ChildrenCount:         ch0,
		Trust:                 100,
		Traits:                resolveTraits(actor.ID, apc),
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
		kernel.RelExSpouse, kernel.RelExPartner,
		kernel.RelParent, kernel.RelChild, kernel.RelGrandchild, kernel.RelGreatGrandchild,
		kernel.RelSibling, kernel.RelGrandparent, kernel.RelGreatGrandparent,
		kernel.RelAuntUncle, kernel.RelNieceNephew, kernel.RelCousin, kernel.RelInLaw,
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
			if stage != "" && (rk == kernel.RelSpouse || rk == kernel.RelCivilPartner || rk == kernel.RelPartner || rk == kernel.RelExSpouse || rk == kernel.RelExPartner || stage != modern.StageAcquaintance) {
				stageText = e.RenderTextRefForEntity(lang, kernel.NewTextRef("modern."+strings.ReplaceAll(stage, ":", "."), nil), otherID, 0)
			}
			// SA-55: Resolve maternal/paternal side for grandparents & aunts/uncles so lineage ownership is explicit.
			relText := e.ResolveRelationLabel(lang, relKey, ws.ActiveActorID, otherID)
			if rk == kernel.RelGrandparent || rk == kernel.RelAuntUncle {
				sideTag := ""
				for _, t := range rel.Tags {
					if t == "maternal" || t == "paternal" {
						sideTag = t
						break
					}
				}
				if sideTag == "" {
					// Infer from parent/sibling graph links on legacy saves
					for _, pe := range ws.Graph.Outgoing(actor.ID, kernel.RelParent) {
						parentID := pe.OtherEnd(actor.ID)
						parentSide := ""
						for _, pt := range pe.Tags {
							switch pt {
							case "mother":
								parentSide = "maternal"
							case "father":
								parentSide = "paternal"
							}
						}
						if parentSide == "" {
							continue
						}
						if rk == kernel.RelGrandparent && len(ws.Graph.FindBetween(parentID, otherID, kernel.RelParent)) > 0 {
							sideTag = parentSide
							break
						}
						if rk == kernel.RelAuntUncle && len(ws.Graph.FindBetween(parentID, otherID, kernel.RelSibling)) > 0 {
							sideTag = parentSide
							break
						}
					}
				}
				if sideTag != "" {
					sideLbl := e.RenderTextRef(lang, kernel.NewTextRef("modern.rel_side."+sideTag, nil))
					if sideLbl != "" && !strings.HasPrefix(sideLbl, "[missing:") {
						relText = fmt.Sprintf("%s (%s)", relText, sideLbl)
					}
				}
			}
			tier, tierLbl := e.familyTreeTierLabel(tierForRelationKind(rk), lang)
			cName, oText, sName, cCount := resolvePersonOcc(ent, pc)
			bYr, dYr, dCause := resolveBirthDeath(ent, pc)
			nTyp := e.ProjectNPCTypology(lang, pc, rel.Strength, false, true)
			nodes = append(nodes, FamilyTreeNode{
				PersonID:              otherID,
				Tier:                  tier,
				TierLabel:             tierLbl,
				Name:                  e.RenderTextRef(lang, ent.NameRef),
				Relation:              rk,
				RelationText:          relText,
				Stage:                 stage,
				StageText:             stageText,
				BioSex:                pc.BiologicalSex,
				BirthYear:             bYr,
				DeathYear:             dYr,
				DeathCause:            dCause,
				AgeYears:              pc.AgeYears,
				Alive:                 ent.Alive,
				StatusText:            e.ResolveLivingStatus(lang, ent.Alive, otherID),
				CityName:              cName,
				OccupationText:        oText,
				SpouseName:            sName,
				ChildrenCount:         cCount,
				Trust:                 rel.Strength,
				Traits:                resolveTraits(otherID, pc),
				TypologyFogTier:       nTyp.FogTier,
				TypologyBadge:         nTyp.Badge,
				TypologyColorHex:      nTyp.ColorHex,
				TypologyArchetype:     nTyp.ArchetypeCode,
				TypologyArchetypeName: nTyp.ArchetypeName,
				TypologyAxes:          nTyp.Axes,
			})
		}
	}

	// Build pairwise genealogical Edges & populate ParentIDs across all included nodes (UP-40).
	parentMap := make(map[kernel.EntityID][]kernel.EntityID, len(nodes))
	type edgeKey struct {
		from, to kernel.EntityID
		kind     string
	}
	edgeSeen := make(map[edgeKey]bool)
	var treeEdges []FamilyTreeEdge
	addTreeEdge := func(from, to kernel.EntityID, kind, stage string, tags []string, undirected bool) {
		if from == 0 || to == 0 || from == to || !seen[from] || !seen[to] {
			return
		}
		if undirected && from > to {
			from, to = to, from
		}
		ek := edgeKey{from: from, to: to, kind: kind}
		if edgeSeen[ek] {
			return
		}
		edgeSeen[ek] = true
		var cleanTags []string
		for _, t := range tags {
			switch t {
			case "adoptive", "foster", "twin", "estranged", "civil_union":
				if !slices.Contains(cleanTags, t) {
					cleanTags = append(cleanTags, t)
				}
			}
		}
		treeEdges = append(treeEdges, FamilyTreeEdge{
			FromID: from,
			ToID:   to,
			Kind:   kind,
			Stage:  stage,
			Tags:   cleanTags,
		})
	}
	for _, n := range nodes {
		pid := n.PersonID
		for _, pe := range ws.Graph.Outgoing(pid, kernel.RelParent) {
			if seen[pe.To] {
				if !slices.Contains(parentMap[pid], pe.To) {
					parentMap[pid] = append(parentMap[pid], pe.To)
				}
				addTreeEdge(pe.To, pid, "parent_child", modern.RelationStage(pe), pe.Tags, false)
			}
		}
		for _, ce := range ws.Graph.Outgoing(pid, kernel.RelChild) {
			if seen[ce.To] {
				if !slices.Contains(parentMap[ce.To], pid) {
					parentMap[ce.To] = append(parentMap[ce.To], pid)
				}
				addTreeEdge(pid, ce.To, "parent_child", modern.RelationStage(ce), ce.Tags, false)
			}
		}
		for _, se := range ws.Graph.Outgoing(pid, kernel.RelSpouse) {
			addTreeEdge(pid, se.To, "spouse", modern.RelationStage(se), se.Tags, true)
		}
		for _, se := range ws.Graph.Outgoing(pid, kernel.RelCivilPartner) {
			tags := append(slices.Clone(se.Tags), "civil_union")
			addTreeEdge(pid, se.To, "spouse", modern.RelationStage(se), tags, true)
		}
		for _, se := range ws.Graph.Outgoing(pid, kernel.RelPartner) {
			addTreeEdge(pid, se.To, "partner", modern.RelationStage(se), se.Tags, true)
		}
		for _, se := range ws.Graph.Outgoing(pid, kernel.RelExSpouse) {
			addTreeEdge(pid, se.To, "ex_partner", modern.RelationStage(se), se.Tags, true)
		}
		for _, se := range ws.Graph.Outgoing(pid, kernel.RelExPartner) {
			addTreeEdge(pid, se.To, "ex_partner", modern.RelationStage(se), se.Tags, true)
		}
		for _, se := range ws.Graph.Outgoing(pid, kernel.RelSibling) {
			addTreeEdge(pid, se.To, "sibling", modern.RelationStage(se), se.Tags, true)
		}
	}
	for i := range nodes {
		if pids := parentMap[nodes[i].PersonID]; len(pids) > 0 {
			slices.Sort(pids)
			nodes[i].ParentIDs = pids
		}
	}
	slices.SortFunc(treeEdges, func(a, b FamilyTreeEdge) int {
		if a.FromID != b.FromID {
			return cmp.Compare(a.FromID, b.FromID)
		}
		if a.ToID != b.ToID {
			return cmp.Compare(a.ToID, b.ToID)
		}
		return cmp.Compare(a.Kind, b.Kind)
	})
	v.Edges = treeEdges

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
