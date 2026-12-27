package sim

import (
	"context"
	"fmt"
	"strings"

	"birthseed/internal/chronicle"
	"birthseed/internal/domain/modern"
	"birthseed/internal/i18n"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
)

// BuildLifeBook deterministically synthesizes the active character's chaptered literary Life Book.
func (e *Engine) BuildLifeBook(lang string, voice chronicle.VoiceMode) (chronicle.LifeBook, error) {
	if e == nil || e.State == nil || e.State.ActiveActorID == 0 {
		return chronicle.LifeBook{}, fmt.Errorf("%w: no active character", ErrInvalidCommand)
	}
	if lang != "ru" {
		lang = "en"
	}
	ws := e.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil {
		return chronicle.LifeBook{}, fmt.Errorf("%w: active character missing", ErrInvalidCommand)
	}
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	ch := e.QueryCharacter(lang)

	fullName := ch.FullName
	if fullName == "" {
		fullName = e.RenderTextRef(lang, actor.NameRef)
	}
	firstName := ""
	if fields := strings.Fields(fullName); len(fields) > 0 {
		firstName = fields[0]
	}

	birthCity := ch.BirthCityName
	birthCountry := ""
	if pc.BirthCityID != 0 {
		if bEnt := ws.Entities.Get(pc.BirthCityID); bEnt != nil {
			if cityComp, okC, _ := kernel.GetComponent[modern.CityComponent](bEnt, e.Components, modern.CompCity); okC && cityComp.CountryID != 0 {
				if ctEnt := ws.Entities.Get(cityComp.CountryID); ctEnt != nil {
					birthCountry = e.RenderTextRef(lang, ctEnt.NameRef)
				}
			}
		}
	}
	if birthCity == "" {
		birthCity = ch.ResidenceCityName
	}
	if birthCountry == "" {
		birthCountry = ch.ResidenceCountryName
	}

	entries := e.mergedActorChronicleEntries(actor.ID)
	var cat *i18n.Catalog
	if e.Bundle != nil {
		cat = e.Bundle.Catalog
	}
	journal := buildChronicleJournal(pc.JournalHistory)
	narrCtx := e.buildNarrativeContextFn(actor, pc, journal)
	var chronNotes []chronicle.JournalNote
	for _, n := range pc.PlayerNotes {
		chronNotes = append(chronNotes, chronicle.JournalNote{Tick: n.Tick, Seq: n.Seq, Text: n.Text})
	}

	book := chronicle.Build(chronicle.BuildInput{
		Seed:        ws.Seed,
		Lang:        lang,
		Voice:       voice,
		Clock:       ws.Clock,
		StarredSeqs: pc.StarredChronicleSeqs,
		PlayerNotes: chronNotes,
		Actor: chronicle.ActorProfile{
			ID:             actor.ID,
			FullName:       fullName,
			FirstName:      firstName,
			BirthCity:      birthCity,
			BirthCountry:   birthCountry,
			CurrentCity:    ch.ResidenceCityName,
			CurrentCountry: ch.ResidenceCountryName,
			CurrentRole:    ch.RoleName,
			BirthTick:      pc.BirthTick,
			CurrentTick:    ws.Clock.Tick,
			CurrentAge:     ch.AgeYears,
			Alive:          actor.Alive,
			Retired:        pc.Retired,
			GenderAtTick: func(tick kernel.Tick) i18n.Gender {
				if tick == 0 && pc.PronounPolicy == "historical" && len(pc.IdentityHistory) > 0 {
					for _, rec := range pc.IdentityHistory {
						if rec.Tick <= 0 && rec.GenderIdentity != "" {
							if g := i18n.ParseGender(rec.GenderIdentity); g != i18n.GenderUnknown {
								return g
							}
						}
					}
					if g := i18n.ParseGender(pc.BiologicalSex); g != i18n.GenderUnknown {
						return g
					}
				}
				return e.personGenderAtTick(lang, pc, tick)
			},
			NameAtTick: func(tick kernel.Tick) (string, string) {
				if pc.PronounPolicy == "historical" && len(pc.IdentityHistory) > 0 {
					var matchedEN, matchedRU string
					for _, rec := range pc.IdentityHistory {
						if rec.Tick <= tick {
							if rec.FullNameEN != "" {
								matchedEN = rec.FullNameEN
							}
							if rec.FullNameRU != "" {
								matchedRU = rec.FullNameRU
							}
						}
					}
					picked := matchedEN
					if lang == "ru" && matchedRU != "" {
						picked = matchedRU
					}
					if picked == "" {
						picked = matchedRU
					}
					if picked != "" {
						f := picked
						if fields := strings.Fields(picked); len(fields) > 0 {
							f = fields[0]
						}
						return picked, f
					}
				}
				return fullName, firstName
			},
		},
		Entries:      entries,
		Journal:      journal,
		Catalog:      cat,
		NarrativeCtx: narrCtx,
		FormatAmount: func(amt kernel.Amount) string {
			return e.FormatDisplayMoneyPreferLocal(amt, e.State.ReserveCurrency())
		},
		ResolveParams: func(ref kernel.TextRef, atTick kernel.Tick) map[string]i18n.Param {
			params, _ := e.ResolveTextRefParamsAtTick(lang, ref, atTick, 0)
			return params
		},
		RenderFallback: func(ref kernel.TextRef, atTick kernel.Tick) string {
			return e.RenderTextRefAtTick(lang, ref, atTick)
		},
	})
	book.Scope = chronicle.ScopeCurrentLife
	book.Generations = max(1, pc.DynastyGeneration)
	echoedCount := 0
	for _, anc := range pc.MemoryAnchors {
		if anc.Echoed {
			echoedCount++
		}
	}
	if echoedCount > 0 {
		echoLine := e.RenderTextRef(lang, kernel.NewTextRef("modern.chron.echo_epilogue", map[string]kernel.ParamValue{
			"Count": kernel.IntParam(int64(echoedCount)),
		}))
		if strings.TrimSpace(book.Epilogue) == "" {
			book.Epilogue = echoLine
		} else {
			book.Epilogue = strings.TrimSpace(book.Epilogue) + " " + echoLine
		}
	}
	if howLived := e.buildHowTheyLivedMemoirParagraph(lang, pc); howLived != "" {
		if strings.TrimSpace(book.Epilogue) == "" {
			book.Epilogue = howLived
		} else {
			book.Epilogue = strings.TrimSpace(book.Epilogue) + " " + howLived
		}
	}
	return book, nil
}

func buildChronicleJournal(src []modern.JournalPoint) []chronicle.JournalSnapshot {
	if len(src) == 0 {
		return nil
	}
	out := make([]chronicle.JournalSnapshot, 0, len(src))
	for _, j := range src {
		out = append(out, chronicle.JournalSnapshot{
			Tick:      j.Tick,
			AgeYears:  j.AgeYears,
			Health:    j.Health,
			Stress:    j.Stress,
			Education: j.Education,
			CashUSD:   j.EffectiveNetWorthUSD(),
		})
	}
	return out
}

func (e *Engine) buildNarrativeContextFn(actor *kernel.Entity, pc modern.PersonComponent, journal []chronicle.JournalSnapshot) func(kernel.Tick) chronicle.NarrativeContext {
	traits := append([]string(nil), pc.Traits...)
	curStress := actor.BaseStats["core:stat:stress"]
	curNW := modern.EstimateNetWorthUSD(e.State, e.Components, actor.ID)
	classify := func(stress float64, nw kernel.Amount) chronicle.NarrativeContext {
		strain := "strained"
		switch {
		case stress >= 70:
			strain = "burnout"
		case stress < 35:
			strain = "calm"
		}
		wealth := "modest"
		switch {
		case nw < 500_000:
			wealth = "distressed"
		case nw >= 100_000_000:
			wealth = "ultra"
		case nw >= 10_000_000:
			wealth = "affluent"
		}
		return chronicle.NarrativeContext{Traits: traits, WealthTier: wealth, StrainBand: strain}
	}
	return func(tick kernel.Tick) chronicle.NarrativeContext {
		if len(journal) > 0 {
			best := journal[0]
			bestDist := int64(1 << 60)
			for _, s := range journal {
				d := int64(s.Tick) - int64(tick)
				if d < 0 {
					d = -d
				}
				if d < bestDist {
					bestDist = d
					best = s
				}
			}
			return classify(best.Stress, best.CashUSD)
		}
		return classify(curStress, curNW)
	}
}

// BuildDynastySaga synthesizes the full multi-generational literary Dynasty Saga across all recorded ancestors and the active heir.
func (e *Engine) BuildDynastySaga(lang string, voice chronicle.VoiceMode) (chronicle.LifeBook, error) {
	if e == nil || e.State == nil || e.State.ActiveActorID == 0 {
		return chronicle.LifeBook{}, fmt.Errorf("%w: no active character", ErrInvalidCommand)
	}
	if lang != "ru" {
		lang = "en"
	}
	ws := e.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil {
		return chronicle.LifeBook{}, fmt.Errorf("%w: active character missing", ErrInvalidCommand)
	}
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	ch := e.QueryCharacter(lang)
	var cat *i18n.Catalog
	if e.Bundle != nil {
		cat = e.Bundle.Catalog
	}

	members := make([]chronicle.DynastyMemberInput, 0, len(pc.DynastyLineage)+1)
	var prevName string
	for _, anc := range pc.DynastyLineage {
		ancName := anc.FullNameEN
		if lang == "ru" && anc.FullNameRU != "" {
			ancName = anc.FullNameRU
		}
		if ancName == "" {
			ancName = anc.FullNameRU
		}
		firstName := ancName
		if fields := strings.Fields(ancName); len(fields) > 0 {
			firstName = fields[0]
		}
		var ancEntries []kernel.ChronicleEntry
		var ancJournal []chronicle.JournalSnapshot
		var ancCity string
		var ancNarr func(kernel.Tick) chronicle.NarrativeContext
		var ancGenderFn func(kernel.Tick) i18n.Gender
		deathAge := int(max(0, int64(anc.EndTick-anc.BirthTick)) / 12)
		if anc.EntityID != 0 {
			ancEntries = e.mergedActorChronicleEntries(anc.EntityID)
			if ancEnt := ws.Entities.Get(anc.EntityID); ancEnt != nil {
				if apc, okA, _ := kernel.GetComponent[modern.PersonComponent](ancEnt, e.Components, modern.CompPerson); okA {
					ancJournal = buildChronicleJournal(apc.JournalHistory)
					ancNarr = e.buildNarrativeContextFn(ancEnt, apc, ancJournal)
					apcCopy := apc
					ancGenderFn = func(tick kernel.Tick) i18n.Gender {
						return e.personGenderAtTick(lang, apcCopy, tick)
					}
					if apc.AgeYears > 0 {
						deathAge = apc.AgeYears
					}
					if cEnt := ws.Entities.Get(apc.ResidenceCityID); cEnt != nil {
						ancCity = e.RenderTextRef(lang, cEnt.NameRef)
					}
				}
			}
		}
		peakRole := ""
		if anc.PeakCareerDefID != "" {
			peakRole = e.ResolveCareerRoleLabelForEntity(lang, anc.PeakCareerDefID, "", anc.EntityID)
		}
		members = append(members, chronicle.DynastyMemberInput{
			Generation: anc.Generation,
			Actor: chronicle.ActorProfile{
				ID:           anc.EntityID,
				FullName:     ancName,
				FirstName:    firstName,
				BirthCity:    ancCity,
				CurrentCity:  ancCity,
				CurrentRole:  peakRole,
				BirthTick:    anc.BirthTick,
				CurrentTick:  anc.EndTick,
				CurrentAge:   deathAge,
				Alive:        false,
				GenderAtTick: ancGenderFn,
			},
			Entries:       ancEntries,
			Journal:       ancJournal,
			InheritedFrom: prevName,
			NarrativeCtx:  ancNarr,
			PeakRole:      peakRole,
			FinalNWText:   e.FormatDisplayMoney(anc.FinalNetWorthUSD, "usd"),
			DeathAge:      deathAge,
		})
		prevName = ancName
	}

	curGen := max(1, pc.DynastyGeneration)
	if len(members) >= curGen {
		curGen = len(members) + 1
	}
	var preHist *chronicle.HeirPreHistoryProfile
	if curGen >= 2 {
		succTick := ws.Clock.Tick
		if len(pc.DynastyLineage) > 0 && pc.DynastyLineage[len(pc.DynastyLineage)-1].EndTick > 0 {
			succTick = pc.DynastyLineage[len(pc.DynastyLineage)-1].EndTick
		}
		succAge := int(max(0, int64(succTick-pc.BirthTick)) / 12)
		if succAge > 0 {
			var degs []string
			for _, ed := range pc.EarnedDegrees {
				degs = append(degs, e.RenderTextRef(lang, kernel.NewTextRef("modern.degree."+ed.Tier, nil)))
			}
			devFocus := ""
			if pc.ChildDev != nil && pc.ChildDev.Focus != "" {
				devFocus = e.RenderTextRef(lang, kernel.NewTextRef("modern.child_focus."+pc.ChildDev.Focus, nil))
			}
			schoolPlan := ""
			if pc.ChildSchoolPlan != "" {
				schoolPlan = e.RenderTextRef(lang, kernel.NewTextRef("modern.school_plan."+pc.ChildSchoolPlan, nil))
			}
			var spouseName string
			var spouseGender i18n.Gender
			for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelSpouse) {
				if sp := ws.Entities.Get(edge.OtherEnd(actor.ID)); sp != nil {
					spouseName = e.RenderTextRef(lang, sp.NameRef)
					spouseGender = e.ResolveEntityGender(lang, sp.ID, ws.Clock.Tick)
					break
				}
			}
			var childNames []string
			for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelChild) {
				if ce := ws.Entities.Get(edge.OtherEnd(actor.ID)); ce != nil {
					childNames = append(childNames, e.RenderTextRef(lang, ce.NameRef))
				}
			}
			preHist = &chronicle.HeirPreHistoryProfile{
				BirthYear:      ws.Clock.Year(pc.BirthTick),
				SuccessionAge:  succAge,
				BirthCity:      ch.BirthCityName,
				SchoolPlan:     schoolPlan,
				SecondaryTrack: ch.SecondaryTrackText,
				DevFocus:       devFocus,
				EarnedDegrees:  degs,
				InitialRole:    ch.RoleName,
				SpouseName:     spouseName,
				SpouseGender:   spouseGender,
				ChildrenNames:  childNames,
			}
		}
	}

	curJournal := buildChronicleJournal(pc.JournalHistory)
	fullName := ch.FullName
	if fullName == "" {
		fullName = e.RenderTextRef(lang, actor.NameRef)
	}
	firstName := fullName
	if fields := strings.Fields(fullName); len(fields) > 0 {
		firstName = fields[0]
	}
	members = append(members, chronicle.DynastyMemberInput{
		Generation: curGen,
		Actor: chronicle.ActorProfile{
			ID:             actor.ID,
			FullName:       fullName,
			FirstName:      firstName,
			BirthCity:      ch.BirthCityName,
			CurrentCity:    ch.ResidenceCityName,
			CurrentCountry: ch.ResidenceCountryName,
			CurrentRole:    ch.RoleName,
			BirthTick:      pc.BirthTick,
			CurrentTick:    ws.Clock.Tick,
			CurrentAge:     ch.AgeYears,
			Alive:          actor.Alive,
			Retired:        pc.Retired,
			GenderAtTick: func(tick kernel.Tick) i18n.Gender {
				return e.personGenderAtTick(lang, pc, tick)
			},
			NameAtTick: func(kernel.Tick) (string, string) {
				return fullName, firstName
			},
		},
		Entries:        e.mergedActorChronicleEntries(actor.ID),
		Journal:        curJournal,
		PreSuccession:  preHist,
		InheritedFrom:  prevName,
		SuccessionTick: ws.Clock.Tick,
		NarrativeCtx:   e.buildNarrativeContextFn(actor, pc, curJournal),
	})

	dynTitle := ""
	surname := pc.DynastySurnameEN
	if lang == "ru" && pc.DynastySurnameRU != "" {
		surname = pc.DynastySurnameRU
	}
	if surname != "" {
		if lang == "ru" {
			dynTitle = "Сага рода " + surname
		} else {
			dynTitle = "The " + surname + " Dynasty Saga"
		}
	}

	return chronicle.BuildDynastySaga(
		ws.Seed,
		lang,
		voice,
		ws.Clock,
		cat,
		dynTitle,
		members,
		func(ref kernel.TextRef, atTick kernel.Tick) map[string]i18n.Param {
			params, _ := e.ResolveTextRefParamsAtTick(lang, ref, atTick, 0)
			return params
		},
		func(ref kernel.TextRef, atTick kernel.Tick) string {
			return e.RenderTextRefAtTick(lang, ref, atTick)
		},
		func(amt kernel.Amount) string {
			return e.FormatDisplayMoney(amt, "usd")
		},
	), nil
}

func (e *Engine) mergedActorChronicleEntries(actorID kernel.EntityID) []kernel.ChronicleEntry {
	live := e.State.Chronicle
	if e.timelineStore == nil || e.timelineID == "" {
		return live
	}
	archived, err := e.timelineStore.QueryActorChronicle(context.Background(), e.timelineID, actorID, 0)
	if err != nil || len(archived) == 0 {
		return live
	}
	seen := make(map[uint64]bool, len(archived)+len(live))
	merged := make([]kernel.ChronicleEntry, 0, len(archived)+len(live))
	for _, entry := range archived {
		if entry.Seq != 0 {
			seen[entry.Seq] = true
		}
		merged = append(merged, entry)
	}
	for _, entry := range live {
		if entry.Seq != 0 && seen[entry.Seq] {
			continue
		}
		merged = append(merged, entry)
	}
	return merged
}

// QueryLifeBook returns the transport-safe structured memoir DTO for client panels and overlays.
func (e *Engine) QueryLifeBook(lang string) wire.LifeBookDTO {
	return e.QueryLifeBookWithOptions(lang, string(chronicle.VoiceThirdPerson), string(chronicle.ScopeCurrentLife))
}

// QueryLifeBookWithOptions synthesizes a LifeBookDTO honoring explicit voice (1p/2p/3p) and scope (current_life/dynasty_saga).
func (e *Engine) QueryLifeBookWithOptions(lang, voice, scope string) wire.LifeBookDTO {
	v := chronicle.ParseVoiceMode(voice)
	sc := chronicle.ParseMemoirScope(scope)
	var (
		book chronicle.LifeBook
		err  error
	)
	if sc == chronicle.ScopeDynastySaga {
		book, err = e.BuildDynastySaga(lang, v)
	} else {
		book, err = e.BuildLifeBook(lang, v)
	}
	if err != nil {
		return wire.LifeBookDTO{Lang: lang}
	}
	return lifeBookToDTO(book)
}

func lifeBookToDTO(book chronicle.LifeBook) wire.LifeBookDTO {
	chapters := make([]wire.LifeBookChapterDTO, 0, len(book.Chapters))
	for _, ch := range book.Chapters {
		paras := make([]wire.LifeBookParagraphDTO, 0, len(ch.Paragraphs))
		for _, p := range ch.Paragraphs {
			paras = append(paras, wire.LifeBookParagraphDTO{
				Tick:     p.Tick,
				Date:     p.Date,
				AgeYears: p.AgeYears,
				Text:     p.Text,
				Tone:     p.Tone,
				IsBridge: p.IsBridge,
			})
		}
		highlights := make([]wire.LifeBookStatDeltaDTO, 0, len(ch.Highlights))
		for _, h := range ch.Highlights {
			highlights = append(highlights, wire.LifeBookStatDeltaDTO{
				Kind:  h.Kind,
				Label: h.Label,
				Value: h.Value,
			})
		}
		chapters = append(chapters, wire.LifeBookChapterDTO{
			Number:       ch.Number,
			Title:        ch.Title,
			Archetype:    string(ch.Archetype),
			StartTick:    ch.StartTick,
			EndTick:      ch.EndTick,
			StartYear:    ch.StartYear,
			EndYear:      ch.EndYear,
			StartAge:     ch.StartAge,
			EndAge:       ch.EndAge,
			City:         ch.City,
			Generation:   ch.Generation,
			ActorName:    ch.ActorName,
			IsPreHistory: ch.IsPreHistory,
			Paragraphs:   paras,
			Highlights:   highlights,
		})
	}
	return wire.LifeBookDTO{
		Title:       book.Title,
		Subtitle:    book.Subtitle,
		AuthorName:  book.AuthorName,
		Lang:        book.Lang,
		Voice:       string(book.Voice),
		Scope:       string(book.Scope),
		Generations: book.Generations,
		StartYear:   book.StartYear,
		EndYear:     book.EndYear,
		FinalAge:    book.FinalAge,
		Alive:       book.Alive,
		Retired:     book.Retired,
		Chapters:    chapters,
		Epilogue:    book.Epilogue,
		TotalEvents: book.TotalEvents,
	}
}

// ExportBiography serializes the active character's Life Book in md, html, or json format
// alongside a Btrfs/UTF-8 rune-safe default filename.
func (e *Engine) ExportBiography(lang, format string) ([]byte, string, error) {
	return e.ExportBiographyWithOptions(lang, format, string(chronicle.VoiceThirdPerson), string(chronicle.ScopeCurrentLife))
}

// ExportBiographyWithOptions exports the Life Book or Dynasty Saga in the requested voice and format.
func (e *Engine) ExportBiographyWithOptions(lang, format, voice, scope string) ([]byte, string, error) {
	v := chronicle.ParseVoiceMode(voice)
	sc := chronicle.ParseMemoirScope(scope)
	var (
		book chronicle.LifeBook
		err  error
	)
	if sc == chronicle.ScopeDynastySaga {
		book, err = e.BuildDynastySaga(lang, v)
	} else {
		book, err = e.BuildLifeBook(lang, v)
	}
	if err != nil {
		return nil, "", err
	}
	fmtClean := strings.ToLower(strings.TrimSpace(format))
	switch fmtClean {
	case "", "md", "markdown":
		return chronicle.ExportMarkdown(book), chronicle.SafeBiographyFilename(book.AuthorName, e.State.Seed, book.Lang, "md"), nil
	case "html":
		return chronicle.ExportHTML(book), chronicle.SafeBiographyFilename(book.AuthorName, e.State.Seed, book.Lang, "html"), nil
	case "json":
		data, jErr := chronicle.ExportJSON(book)
		if jErr != nil {
			return nil, "", jErr
		}
		return data, chronicle.SafeBiographyFilename(book.AuthorName, e.State.Seed, book.Lang, "json"), nil
	default:
		return nil, "", fmt.Errorf("%w: unsupported biography format %q", ErrInvalidCommand, format)
	}
}
