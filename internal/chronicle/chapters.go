package chronicle

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"birthseed/internal/i18n"
	"birthseed/internal/kernel"
)

type narrativeUnit struct {
	tick         kernel.Tick
	seq          uint64
	age          int
	tier         BeatTier
	slug         string
	arch         ChapterArchetype
	tone         string
	entry        kernel.ChronicleEntry
	isAgg        bool
	aggGroup     string
	aggCount     int
	cityParam    string
	countryParam string
	roleParam    string
}

// Build deterministically synthesizes a multi-chapter literary LifeBook from chronological entries.
func Build(input BuildInput) LifeBook {
	lang := normalizeLang(input.Lang)
	voice := ParseVoiceMode(string(input.Voice))
	input.Lang = lang
	input.Voice = voice

	r := newProseRenderer(input)
	units, filteredCount := prepareNarrativeUnits(input)

	chaptersRaw := segmentNarrativeUnits(units)
	if len(chaptersRaw) == 0 {
		prologueTick := input.Actor.BirthTick
		prologueAge := ageAtTick(input, prologueTick)
		prologueUnit := narrativeUnit{
			tick: prologueTick,
			age:  prologueAge,
			tier: Tier3TurningPoint,
			slug: "prologue_fallback",
			arch: ArchPrologue,
		}
		chaptersRaw = [][]narrativeUnit{{prologueUnit}}
	}

	chapters := make([]Chapter, 0, len(chaptersRaw))
	usedArchCount := make(map[ChapterArchetype]int)
	activeCity := strings.TrimSpace(input.Actor.BirthCity)
	if activeCity == "" {
		activeCity = strings.TrimSpace(input.Actor.CurrentCity)
	}
	activeCountry := strings.TrimSpace(input.Actor.BirthCountry)
	if activeCountry == "" {
		activeCountry = strings.TrimSpace(input.Actor.CurrentCountry)
	}
	activeRole := ""

	var prevRenderTick kernel.Tick
	hasPrevRenderTick := false

	for idx, rawUnits := range chaptersRaw {
		arch := pickChapterArchetype(rawUnits, idx)
		chapterCity := activeCity

		var paras []Paragraph
		for i := 0; i < len(rawUnits); {
			u := rawUnits[i]
			if hasPrevRenderTick && u.tick-prevRenderTick >= 36 {
				paras = append(paras, r.renderBridge(prevRenderTick, u.tick, u.age, activeCity))
			}

			if u.slug == "prologue_fallback" {
				paras = append(paras, Paragraph{
					Tick:     u.tick,
					Date:     input.Clock.FormatLang(u.tick, lang),
					AgeYears: u.age,
					Text:     renderPrologueSentence(r, input, u.tick, u.age),
				})
				prevRenderTick = u.tick
				hasPrevRenderTick = true
				i++
				continue
			}

			// Stitch up to 2 close consecutive sentences within 6 ticks inside the same paragraph.
			groupStart := i
			var sentences []string
			tone := u.tone
			for j := i; j < len(rawUnits) && j < groupStart+2; j++ {
				cur := rawUnits[j]
				if j > groupStart && cur.tick-rawUnits[j-1].tick > 6 {
					break
				}
				if updatesLocationSlug(cur.slug) {
					if cur.cityParam != "" {
						activeCity = cur.cityParam
						chapterCity = activeCity
					}
					if cur.countryParam != "" {
						activeCountry = cur.countryParam
					}
				}
				if updatesRoleSlug(cur.slug) && cur.roleParam != "" {
					activeRole = cur.roleParam
				}

				sentenceIdx := j - groupStart
				var sent string
				var properNouns []string
				if cur.isAgg {
					sent, properNouns = r.renderAggregated(cur.aggGroup, cur.aggCount, cur.tick, cur.age, sentenceIdx, idx, activeCity, activeCountry, activeRole)
				} else {
					sent, properNouns = r.renderCatalogOrFallback("chron.book."+cur.slug, cur.entry.Text, cur.tick, sentenceIdx, idx, cur.age, activeCity, activeCountry, activeRole)
				}
				if clearsRoleSlug(cur.slug) {
					activeRole = ""
				}
				if j == groupStart && len(paras) == 0 {
					sent = r.maybeWithSeasonLead(sent, cur.tick, true, properNouns)
				} else if j == groupStart && hasPrevRenderTick && cur.tick-prevRenderTick >= 18 {
					sent = r.maybeWithSeasonLead(sent, cur.tick, false, properNouns)
				}
				sentences = append(sentences, ensurePeriod(sent))
				if tone == "" {
					tone = cur.tone
				}
				i = j + 1
			}

			lastU := rawUnits[i-1]
			paras = append(paras, Paragraph{
				Tick:     u.tick,
				Date:     input.Clock.FormatLang(u.tick, lang),
				AgeYears: u.age,
				Text:     strings.Join(sentences, " "),
				Tone:     tone,
			})
			prevRenderTick = lastU.tick
			hasPrevRenderTick = true
		}

		startTick := rawUnits[0].tick
		endTick := rawUnits[len(rawUnits)-1].tick
		if idx == len(chaptersRaw)-1 && input.Actor.CurrentTick > endTick {
			endTick = input.Actor.CurrentTick
		}
		startAge := rawUnits[0].age
		endAge := rawUnits[len(rawUnits)-1].age
		if idx == len(chaptersRaw)-1 && input.Actor.CurrentAge > endAge {
			endAge = input.Actor.CurrentAge
		}

		variantShift := usedArchCount[arch]
		usedArchCount[arch] = variantShift + 1
		title := renderChapterTitle(r, input, arch, chapterCity, startTick, variantShift)

		milestoneCount := 0
		for _, u := range rawUnits {
			if !u.isAgg {
				milestoneCount++
			}
		}
		highlights := buildChapterHighlights(input, lang, startTick, endTick, len(paras), milestoneCount)
		// v2.14.0 D1: Weave starred beats into chapter highlights and player notes into chapter paragraphs.
		if len(input.StarredSeqs) > 0 {
			starSet := make(map[uint64]bool, len(input.StarredSeqs))
			for _, sq := range input.StarredSeqs {
				starSet[sq] = true
			}
			for _, entry := range input.Entries {
				if starSet[entry.Seq] && entry.Tick >= startTick && entry.Tick <= endTick {
					txt := ""
					if input.RenderFallback != nil {
						txt = strings.TrimSpace(input.RenderFallback(entry.Text, entry.Tick))
					}
					if txt != "" {
						highlights = append(highlights, StatDelta{
							Kind:  "milestone",
							Label: "★ " + input.Clock.FormatLang(entry.Tick, lang),
							Value: txt,
						})
					}
				}
			}
		}
		for _, note := range input.PlayerNotes {
			if strings.TrimSpace(note.Text) == "" {
				continue
			}
			inRange := note.Tick >= startTick && note.Tick <= endTick
			if idx == len(chaptersRaw)-1 && note.Tick >= startTick {
				inRange = true
			}
			if inRange {
				paras = append(paras, Paragraph{
					Tick:     note.Tick,
					Date:     input.Clock.FormatLang(note.Tick, lang),
					AgeYears: ageAtTick(input, note.Tick),
					Text:     "✎ " + strings.TrimSpace(note.Text),
					Tone:     "note",
				})
			}
		}
		chapters = append(chapters, Chapter{
			Number:     idx + 1,
			Title:      title,
			Archetype:  arch,
			StartTick:  startTick,
			EndTick:    endTick,
			StartYear:  input.Clock.Year(startTick),
			EndYear:    input.Clock.Year(endTick),
			StartAge:   startAge,
			EndAge:     endAge,
			City:       chapterCity,
			Paragraphs: paras,
			Highlights: highlights,
		})
	}

	epilogue := renderEpilogueSentence(r, input, activeCity, activeCountry, activeRole)
	title, subtitle := buildBookTitleAndSubtitle(input, lang, chapters[0].StartYear, chapters[len(chapters)-1].EndYear)
	return LifeBook{
		Title:       title,
		Subtitle:    subtitle,
		AuthorName:  strings.TrimSpace(input.Actor.FullName),
		Lang:        lang,
		Voice:       voice,
		StartYear:   chapters[0].StartYear,
		EndYear:     chapters[len(chapters)-1].EndYear,
		FinalAge:    input.Actor.CurrentAge,
		Alive:       input.Actor.Alive,
		Retired:     input.Actor.Retired,
		Chapters:    chapters,
		Epilogue:    epilogue,
		TotalEvents: filteredCount,
	}
}

func prepareNarrativeUnits(input BuildInput) ([]narrativeUnit, int) {
	filtered := make([]kernel.ChronicleEntry, 0, len(input.Entries))
	for _, entry := range input.Entries {
		if input.Actor.ID != 0 && entry.ActorID != 0 && entry.ActorID != input.Actor.ID {
			continue
		}
		b := classifyBeat(entry, ageAtTick(input, entry.Tick))
		if b.tier == Tier0Noise {
			continue
		}
		filtered = append(filtered, entry)
	}

	slices.SortStableFunc(filtered, func(a, b kernel.ChronicleEntry) int {
		if c := cmp.Compare(a.Tick, b.Tick); c != 0 {
			return c
		}
		return cmp.Compare(a.Seq, b.Seq)
	})

	units := make([]narrativeUnit, 0, len(filtered))
	for i := 0; i < len(filtered); {
		cur := classifyBeat(filtered[i], ageAtTick(input, filtered[i].Tick))
		if cur.tier == Tier1Routine && cur.aggGroup != "" {
			end := i + 1
			for end < len(filtered) {
				nxt := classifyBeat(filtered[end], ageAtTick(input, filtered[end].Tick))
				if nxt.tier != Tier1Routine || nxt.aggGroup != cur.aggGroup || nxt.entry.Tick-filtered[end-1].Tick > 24 {
					break
				}
				end++
			}
			if end-i >= 2 {
				units = append(units, narrativeUnit{
					tick:     cur.entry.Tick,
					seq:      cur.entry.Seq,
					age:      cur.age,
					tier:     Tier1Routine,
					arch:     cur.arch,
					tone:     cur.tone,
					entry:    cur.entry,
					isAgg:    true,
					aggGroup: cur.aggGroup,
					aggCount: end - i,
				})
				i = end
				continue
			}
		}

		cityParam, countryParam, roleParam := extractUnitLocationRole(input, cur.entry)
		units = append(units, narrativeUnit{
			tick:         cur.entry.Tick,
			seq:          cur.entry.Seq,
			age:          cur.age,
			tier:         cur.tier,
			slug:         cur.slug,
			arch:         cur.arch,
			tone:         cur.tone,
			entry:        cur.entry,
			cityParam:    cityParam,
			countryParam: countryParam,
			roleParam:    roleParam,
		})
		i++
	}
	return units, len(filtered)
}

func updatesLocationSlug(slug string) bool {
	switch slug {
	case "born", "relocated", "expat_posting_relocated", "ict_transferred",
		"witness_protection_active", "study_abroad_enrolled", "visa_deported",
		"started_school", "graduated_secondary":
		return true
	default:
		return false
	}
}

func updatesRoleSlug(slug string) bool {
	switch slug {
	case "hired", "rung_promoted", "civic_elected", "civic_appointed":
		return true
	default:
		return false
	}
}

func clearsRoleSlug(slug string) bool {
	switch slug {
	case "retired", "resigned_job", "job_lost",
		"layoff_severance", "layoff_lump_sum", "layoff_recovery",
		"incarcerated", "plea_accepted", "trial_convicted_case", "rico_convicted":
		return true
	default:
		return false
	}
}

func extractUnitLocationRole(input BuildInput, entry kernel.ChronicleEntry) (city, country, role string) {
	pickRaw := func(k string) string {
		if pv, ok := entry.Text.Params[k]; ok && strings.TrimSpace(pv.Str) != "" {
			return strings.TrimSpace(pv.Str)
		}
		return ""
	}
	if input.ResolveParams != nil {
		params := input.ResolveParams(entry.Text, entry.Tick)
		if p, ok := params["City"]; ok && strings.TrimSpace(p.Text) != "" {
			city = strings.TrimSpace(p.Text)
		}
		if p, ok := params["Country"]; ok && strings.TrimSpace(p.Text) != "" {
			country = strings.TrimSpace(p.Text)
		}
		if p, ok := params["Role"]; ok && strings.TrimSpace(p.Text) != "" {
			role = strings.TrimSpace(p.Text)
		} else if p, ok := params["Title"]; ok && strings.TrimSpace(p.Text) != "" {
			role = strings.TrimSpace(p.Text)
		}
	}
	if city == "" {
		city = pickRaw("City")
	}
	if country == "" {
		country = pickRaw("Country")
	}
	if role == "" {
		role = pickRaw("Role")
	}
	if role == "" {
		role = pickRaw("Title")
	}
	return city, country, role
}

func segmentNarrativeUnits(units []narrativeUnit) [][]narrativeUnit {
	if len(units) == 0 {
		return nil
	}
	var chapters [][]narrativeUnit
	var cur []narrativeUnit
	for _, u := range units {
		if len(cur) > 0 && shouldStartNewChapter(cur, u) {
			chapters = append(chapters, cur)
			cur = nil
		}
		cur = append(cur, u)
	}
	if len(cur) > 0 {
		if len(chapters) > 0 && len(cur) == 1 && cur[0].tier < Tier3TurningPoint {
			chapters[len(chapters)-1] = append(chapters[len(chapters)-1], cur...)
		} else {
			chapters = append(chapters, cur)
		}
	}
	return chapters
}

func shouldStartNewChapter(cur []narrativeUnit, next narrativeUnit) bool {
	first := cur[0]
	prev := cur[len(cur)-1]
	// Age stage boundaries.
	if first.age < 15 && next.age >= 15 && len(cur) >= 1 {
		return true
	}
	if first.age < 23 && next.age >= 23 && len(cur) >= 2 && next.tier >= Tier2Milestone {
		return true
	}
	if len(cur) < 2 {
		return false
	}
	if next.tier == Tier3TurningPoint {
		switch next.slug {
		case "relocated", "ict_transferred", "expat_posting_relocated",
			"naturalized", "asylum_granted", "visa_deported", "climate_tps_granted",
			"witness_protection_active", "witsec_protocol_breach",
			"business_started", "business_exit", "firm_bankrupt", "bankruptcy_filed",
			"firm_acquired", "strategic_buyout_accepted", "company_ipo", "angel_exit_win",
			"philanthropist_earned", "foundation_established", "charity_legacy_bequest",
			"disaster_major", "disaster_tsunami",
			"entered_emergency_housing", "incarcerated", "plea_accepted",
			"trial_convicted_case", "rico_convicted", "prison_escape_success",
			"civil_lawsuit_won", "civil_lawsuit_lost",
			"civic_elected", "civic_appointed", "civic_scandal_impeached",
			"dynasty_succeeded", "bucket_list_all_completed",
			"retired", "passed_to_heir", "death":
			return true
		case "married", "civil_union_registered", "divorced", "divorced_settlement",
			"child_born", "child_born_solo", "child_born_marital", "child_born_v122",
			"surrogacy_completed", "adoption_completed",
			"wedding_ceremony", "funeral_rites":
			return dominantArchetype(cur) != ArchLoveFamily
		}
	}
	return len(cur) >= 4 && next.tick-first.tick >= 120 && next.tick-prev.tick >= 12
}

func dominantArchetype(units []narrativeUnit) ChapterArchetype {
	if len(units) == 0 {
		return ArchChildhood
	}
	scores := make(map[ChapterArchetype]int)
	for _, u := range units {
		if u.arch == "" || u.arch == ArchPrologue || u.arch == ArchEpilogue {
			continue
		}
		weight := 1
		switch u.tier {
		case Tier3TurningPoint:
			weight = 3
		case Tier2Milestone:
			weight = 2
		case Tier0Noise, Tier1Routine:
		}
		scores[u.arch] += weight
	}
	order := []ChapterArchetype{
		ArchMigration,
		ArchVentureWealth,
		ArchCivicPower,
		ArchCrisisTrial,
		ArchLoveFamily,
		ArchCareerAscent,
		ArchEarlyCareer,
		ArchYouthEducation,
		ArchChildhood,
		ArchAutumnWisdom,
	}
	best := ArchEarlyCareer
	bestScore := -1
	for _, arch := range order {
		if s := scores[arch]; s > bestScore {
			bestScore = s
			best = arch
		}
	}
	if bestScore <= 0 {
		// AUD-12: Age-aware fallback chapter archetype instead of unconditional ArchEarlyCareer.
		avgAge := units[len(units)/2].age
		switch {
		case avgAge < 13:
			return ArchChildhood
		case avgAge < 22:
			return ArchYouthEducation
		case avgAge < 32:
			return ArchEarlyCareer
		case avgAge < 50:
			return ArchCareerAscent
		case avgAge < 65:
			return ArchLoveFamily
		default:
			return ArchAutumnWisdom
		}
	}
	return best
}

func pickChapterArchetype(units []narrativeUnit, idx int) ChapterArchetype {
	if len(units) == 1 && units[0].arch == ArchPrologue {
		return ArchPrologue
	}
	if idx == 0 && units[0].age < 15 {
		for _, u := range units {
			if u.slug == "relocated" {
				return ArchMigration
			}
		}
		return ArchChildhood
	}
	return dominantArchetype(units)
}

func renderChapterTitle(r *proseRenderer, input BuildInput, arch ChapterArchetype, city string, tick kernel.Tick, shift int) string {
	if input.Catalog != nil {
		domain := "chron.book.chap." + string(arch)
		var keys []string
		for v := 0; v < 8; v++ {
			k := fmt.Sprintf("%s.v%d", domain, v)
			if !input.Catalog.HasKey(r.lang, k) {
				break
			}
			keys = append(keys, k)
		}
		if len(keys) > 0 {
			rng := kernel.SplitRNG(input.Seed, domain, input.Actor.ID, tick)
			key := keys[(rng.IntN(len(keys))+shift)%len(keys)]
			params := map[string]i18n.Param{}
			if city != "" {
				params["City"] = i18n.Param{Text: city, Class: i18n.ClassCity}
			}
			rendered := input.Catalog.RenderCtx(r.lang, key, i18n.RenderContext{
				ActorGender: r.genderAt(tick),
				Params:      params,
			})
			if rendered != "" && !i18n.HasUnresolvedMarkers(rendered) {
				return rendered
			}
		}
	}
	return fallbackChapterTitle(r.lang, arch)
}

func fallbackChapterTitle(lang string, arch ChapterArchetype) string {
	ru := lang == "ru"
	switch arch {
	case ArchPrologue:
		return pickText(ru, "Prologue", "Пролог")
	case ArchChildhood:
		return pickText(ru, "Early Years", "Ранние годы")
	case ArchYouthEducation:
		return pickText(ru, "Years of Study", "Годы учёбы")
	case ArchEarlyCareer:
		return pickText(ru, "First Steps", "Начало пути")
	case ArchCareerAscent:
		return pickText(ru, "Years of Ascent", "Годы подъёма")
	case ArchLoveFamily:
		return pickText(ru, "Home & Kinship", "Очаг и близкие")
	case ArchVentureWealth:
		return pickText(ru, "Ventures & Capital", "Дело и капитал")
	case ArchMigration:
		return pickText(ru, "Distant Shores", "Далёкие берега")
	case ArchCrisisTrial:
		return pickText(ru, "Trials & Reckoning", "Полоса испытаний")
	case ArchCivicPower:
		return pickText(ru, "Public Arena", "Общественная арена")
	case ArchAutumnWisdom:
		return pickText(ru, "Autumn Years", "Зрелые годы")
	case ArchEpilogue:
		return pickText(ru, "Epilogue", "Эпилог")
	}
	return pickText(ru, "Chapter", "Глава")
}

func renderPrologueSentence(r *proseRenderer, input BuildInput, tick kernel.Tick, age int) string {
	pool := "chron.book.prologue.start"
	if age == 0 {
		pool = "chron.book.prologue.born"
	}
	birthCity := strings.TrimSpace(input.Actor.BirthCity)
	if birthCity == "" {
		birthCity = strings.TrimSpace(input.Actor.CurrentCity)
	}
	birthCountry := strings.TrimSpace(input.Actor.BirthCountry)
	if birthCountry == "" {
		birthCountry = strings.TrimSpace(input.Actor.CurrentCountry)
	}
	ref := kernel.NewTextRef(pool, nil)
	if input.Catalog != nil {
		if key := r.pickVariantKey(pool, tick); key != "" {
			params := r.baseParams(tick, 0, 0, age, birthCity, birthCountry, "")
			out := input.Catalog.RenderCtx(r.lang, key, i18n.RenderContext{
				ActorGender: r.actorVerbGender(tick),
				Params:      params,
			})
			if out != "" && !i18n.HasUnresolvedMarkers(out) {
				return capitalizeFirstRune(strings.TrimSpace(out))
			}
		}
	}
	_ = ref
	subj, _ := r.actorSubject(tick, 0, 0)
	if r.lang == "ru" {
		return capitalizeFirstRune(fmt.Sprintf("%s: начало жизненного пути (%s).", subj, birthCity))
	}
	return capitalizeFirstRune(fmt.Sprintf("%s stood in %s, ready to trace the road ahead.", subj, birthCity))
}

func renderEpilogueSentence(r *proseRenderer, input BuildInput, lastCity, lastCountry, lastRole string) string {
	pool := "chron.book.epilogue.ongoing"
	switch {
	case !input.Actor.Alive:
		pool = "chron.book.epilogue.death"
	case input.Actor.Retired:
		pool = "chron.book.epilogue.retire"
	}
	tick := input.Actor.CurrentTick
	epCity := strings.TrimSpace(input.Actor.CurrentCity)
	if epCity == "" {
		epCity = strings.TrimSpace(lastCity)
	}
	epCountry := strings.TrimSpace(input.Actor.CurrentCountry)
	if epCountry == "" {
		epCountry = strings.TrimSpace(lastCountry)
	}
	epRole := strings.TrimSpace(input.Actor.CurrentRole)
	if epRole == "" {
		epRole = strings.TrimSpace(lastRole)
	}
	if epRole == "" {
		epRole = pickText(r.lang == "ru", "private citizen", "частное лицо")
	}
	if input.Catalog != nil {
		if key := r.pickVariantKey(pool, tick); key != "" {
			params := r.baseParams(tick, 0, 99, input.Actor.CurrentAge, epCity, epCountry, epRole)
			out := input.Catalog.RenderCtx(r.lang, key, i18n.RenderContext{
				ActorGender: r.actorVerbGender(tick),
				Params:      params,
			})
			if out != "" && !i18n.HasUnresolvedMarkers(out) {
				return capitalizeFirstRune(strings.TrimSpace(out))
			}
		}
	}
	fullName, _ := r.actorNamesAt(tick)
	if fullName == "" {
		fullName, _ = r.actorSubject(tick, 0, 1)
	}
	if r.lang == "ru" {
		verb := "подошёл"
		switch r.actorVerbGender(tick) {
		case i18n.GenderFem:
			verb = "подошла"
		case i18n.GenderPlural:
			verb = "подошли"
		case i18n.GenderUnknown, i18n.GenderMasc, i18n.GenderNeut:
			verb = "подошёл"
		}
		return fmt.Sprintf("К %d годам %s %s к текущему рубежу истории.", input.Actor.CurrentAge, fullName, verb)
	}
	return fmt.Sprintf("By age %d, %s stood at the latest horizon of an unfinished story.", input.Actor.CurrentAge, fullName)
}

func buildChapterHighlights(input BuildInput, lang string, startTick, endTick kernel.Tick, paraCount, milestoneCount int) []StatDelta {
	ru := lang == "ru"
	var out []StatDelta
	if len(input.Journal) >= 2 {
		startSnap, endSnap, peakStress, ok := chapterJournalWindow(input.Journal, startTick, endTick)
		if ok {
			if deltaCash := endSnap.CashUSD - startSnap.CashUSD; deltaCash != 0 {
				sign := "+"
				absAmt := deltaCash
				if deltaCash < 0 {
					sign = "-"
					absAmt = -deltaCash
				}
				valStr := ""
				if input.FormatAmount != nil {
					valStr = sign + input.FormatAmount(absAmt)
				} else {
					valStr = fmt.Sprintf("%s$%d", sign, absAmt/100)
				}
				out = append(out, StatDelta{
					Kind:  "stat_delta",
					Label: pickText(ru, "Liquid Δ", "Капитал Δ"),
					Value: valStr,
				})
			}
			if dHP := endSnap.Health - startSnap.Health; dHP >= 2 || dHP <= -2 {
				out = append(out, StatDelta{
					Kind:  "stat_delta",
					Label: pickText(ru, "Health Δ", "Здоровье Δ"),
					Value: fmt.Sprintf("%.0f→%.0f (%+.0f)", startSnap.Health, endSnap.Health, dHP),
				})
			}
			if dEdu := endSnap.Education - startSnap.Education; dEdu >= 2 {
				out = append(out, StatDelta{
					Kind:  "stat_delta",
					Label: pickText(ru, "Education Δ", "Образование Δ"),
					Value: fmt.Sprintf("%.0f→%.0f (+%.0f)", startSnap.Education, endSnap.Education, dEdu),
				})
			}
			if peakStress > 0 {
				out = append(out, StatDelta{
					Kind:  "stat_delta",
					Label: pickText(ru, "Stress", "Стресс"),
					Value: fmt.Sprintf(pickText(ru, "Peak %.0f · End %.0f", "Пик %.0f · Финал %.0f"), peakStress, endSnap.Stress),
				})
			}
		}
	}
	if milestoneCount > 0 {
		out = append(out, StatDelta{
			Kind:  "stat_delta",
			Label: pickText(ru, "Milestones", "Вехи"),
			Value: fmt.Sprintf("%d", milestoneCount),
		})
	} else {
		out = append(out, StatDelta{
			Kind:  "stat_delta",
			Label: pickText(ru, "Passages", "Фрагменты"),
			Value: fmt.Sprintf("%d", paraCount),
		})
	}
	return out
}

func chapterJournalWindow(journal []JournalSnapshot, startTick, endTick kernel.Tick) (first, last JournalSnapshot, peakStress float64, ok bool) {
	if len(journal) == 0 {
		return JournalSnapshot{}, JournalSnapshot{}, 0, false
	}
	startIdx := 0
	endIdx := len(journal) - 1
	bestStartDist := int64(1 << 60)
	bestEndDist := int64(1 << 60)
	for i, s := range journal {
		dS := int64(s.Tick) - int64(startTick)
		if dS < 0 {
			dS = -dS
		}
		if dS < bestStartDist {
			bestStartDist = dS
			startIdx = i
		}
		dE := int64(s.Tick) - int64(endTick)
		if dE < 0 {
			dE = -dE
		}
		if dE <= bestEndDist {
			bestEndDist = dE
			endIdx = i
		}
	}
	if endIdx < startIdx {
		endIdx = startIdx
	}
	for i := startIdx; i <= endIdx; i++ {
		if journal[i].Stress > peakStress {
			peakStress = journal[i].Stress
		}
	}
	return journal[startIdx], journal[endIdx], peakStress, true
}

func buildBookTitleAndSubtitle(input BuildInput, lang string, startYear, endYear int) (string, string) {
	name := strings.TrimSpace(input.Actor.FullName)
	if name == "" {
		name = pickText(lang == "ru", "Unnamed Protagonist", "Без имени")
	}
	city := strings.TrimSpace(input.Actor.BirthCity)
	if city == "" {
		city = strings.TrimSpace(input.Actor.CurrentCity)
	}
	country := strings.TrimSpace(input.Actor.BirthCountry)
	if country == "" {
		country = strings.TrimSpace(input.Actor.CurrentCountry)
	}
	var originParts []string
	if city != "" {
		originParts = append(originParts, city)
	}
	if country != "" {
		originParts = append(originParts, country)
	}
	origin := strings.Join(originParts, ", ")
	if lang == "ru" {
		title := fmt.Sprintf("Хроника жизни: %s", name)
		sub := fmt.Sprintf("%d–%d", startYear, endYear)
		if origin != "" {
			sub = fmt.Sprintf("%s · %s", origin, sub)
		}
		return title, sub
	}
	title := fmt.Sprintf("The Life of %s", name)
	sub := fmt.Sprintf("%d–%d", startYear, endYear)
	if origin != "" {
		sub = fmt.Sprintf("%s · %s", origin, sub)
	}
	return title, sub
}

func ensurePeriod(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return s
	}
	last := s[len(s)-1]
	if last == '.' || last == '!' || last == '?' {
		return s
	}
	return s + "."
}

func pickText(ru bool, enVal, ruVal string) string {
	if ru {
		return ruVal
	}
	return enVal
}
