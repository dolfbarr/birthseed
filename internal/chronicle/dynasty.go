package chronicle

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"birthseed/internal/i18n"
	"birthseed/internal/kernel"
)

// BuildDynastySaga synthesizes a multi-generational literary saga across all dynasty members
// in ascending Generation order, including "Before the Mantle" pre-history chapters for Gen 2+ heirs
// and graceful ancestor-summary fallback for legacy v1.0.0 saves without archived ancestor logs.
func BuildDynastySaga(
	seed uint64,
	lang string,
	voice VoiceMode,
	clock kernel.Clock,
	catalog *i18n.Catalog,
	dynastyTitle string,
	members []DynastyMemberInput,
	resolveParams func(ref kernel.TextRef, atTick kernel.Tick) map[string]i18n.Param,
	renderFallback func(ref kernel.TextRef, atTick kernel.Tick) string,
	formatAmount func(amt kernel.Amount) string,
) LifeBook {
	lang = normalizeLang(lang)
	ru := lang == "ru"
	if voice == "" {
		voice = VoiceThirdPerson
	}
	if len(members) == 0 {
		return LifeBook{
			Title:       pickText(ru, "Dynasty Saga", "Семейная сага"),
			Lang:        lang,
			Voice:       voice,
			Scope:       ScopeDynastySaga,
			Generations: 0,
		}
	}

	sorted := slices.Clone(members)
	slices.SortFunc(sorted, func(a, b DynastyMemberInput) int {
		if c := cmp.Compare(a.Generation, b.Generation); c != 0 {
			return c
		}
		return cmp.Compare(a.Actor.ID, b.Actor.ID)
	})

	var allChapters []Chapter
	totalEvents := 0
	chapterNum := 1
	startYear := 0
	endYear := 0

	for idx, m := range sorted {
		gen := m.Generation
		if gen <= 0 {
			gen = idx + 1
		}
		// 1. Synthesize "Before the Mantle" pre-history chapter for Generation >= 2 heirs.
		if gen >= 2 && m.PreSuccession != nil && m.PreSuccession.SuccessionAge > 0 {
			preCh := synthesizeHeirPreHistoryChapter(lang, voice, clock, m, chapterNum)
			allChapters = append(allChapters, preCh)
			chapterNum++
			if startYear == 0 || (preCh.StartYear > 0 && preCh.StartYear < startYear) {
				startYear = preCh.StartYear
			}
			if preCh.EndYear > endYear {
				endYear = preCh.EndYear
			}
		}

		// 2. Build the member's own playable biography chapters.
		if len(m.Entries) > 0 || idx == len(sorted)-1 {
			sub := Build(BuildInput{
				Seed:           seed,
				Lang:           lang,
				Voice:          voice,
				Clock:          clock,
				Actor:          m.Actor,
				Entries:        m.Entries,
				Journal:        m.Journal,
				Catalog:        catalog,
				NarrativeCtx:   m.NarrativeCtx,
				FormatAmount:   formatAmount,
				ResolveParams:  resolveParams,
				RenderFallback: renderFallback,
			})
			totalEvents += sub.TotalEvents
			for _, ch := range sub.Chapters {
				ch.Number = chapterNum
				ch.Generation = gen
				ch.ActorName = strings.TrimSpace(m.Actor.FullName)
				allChapters = append(allChapters, ch)
				chapterNum++
				if startYear == 0 || (ch.StartYear > 0 && ch.StartYear < startYear) {
					startYear = ch.StartYear
				}
				if ch.EndYear > endYear {
					endYear = ch.EndYear
				}
			}
		} else {
			// Legacy v1.0.0 save fallback: synthesize an Ancestor Summary chapter from AncestorRecord metadata.
			ancCh := synthesizeAncestorSummaryChapter(lang, clock, m, chapterNum)
			allChapters = append(allChapters, ancCh)
			chapterNum++
			if startYear == 0 || (ancCh.StartYear > 0 && ancCh.StartYear < startYear) {
				startYear = ancCh.StartYear
			}
			if ancCh.EndYear > endYear {
				endYear = ancCh.EndYear
			}
		}
	}

	latest := sorted[len(sorted)-1]
	title := strings.TrimSpace(dynastyTitle)
	if title == "" {
		if ru {
			title = fmt.Sprintf("Сага династии: %s", strings.TrimSpace(latest.Actor.FullName))
		} else {
			title = fmt.Sprintf("Dynasty Saga of %s", strings.TrimSpace(latest.Actor.FullName))
		}
	}
	subtitle := fmt.Sprintf(pickText(ru, "%d Generations · %d–%d", "Поколений: %d · %d–%d"), len(sorted), startYear, endYear)
	epilogue := fmt.Sprintf(
		pickText(ru,
			"Across %d generations, the family chronicle continues in the hands of %s.",
			"Спустя %d поколений семейная летопись продолжается в руках %s.",
		),
		len(sorted),
		strings.TrimSpace(latest.Actor.FullName),
	)

	return LifeBook{
		Title:       title,
		Subtitle:    subtitle,
		AuthorName:  strings.TrimSpace(latest.Actor.FullName),
		Lang:        lang,
		Voice:       voice,
		Scope:       ScopeDynastySaga,
		Generations: len(sorted),
		StartYear:   startYear,
		EndYear:     endYear,
		FinalAge:    latest.Actor.CurrentAge,
		Alive:       latest.Actor.Alive,
		Retired:     latest.Actor.Retired,
		Chapters:    allChapters,
		Epilogue:    epilogue,
		TotalEvents: totalEvents,
	}
}

func synthesizeHeirPreHistoryChapter(lang string, voice VoiceMode, clock kernel.Clock, m DynastyMemberInput, num int) Chapter {
	ru := lang == "ru"
	pre := m.PreSuccession
	name := strings.TrimSpace(m.Actor.FullName)
	if name == "" {
		name = pickText(ru, "The heir", "Наследник")
	}
	subject := name
	switch voice {
	case VoiceFirstPerson:
		subject = pickText(ru, "I", "Я")
	case VoiceSecondPerson:
		subject = pickText(ru, "You", "Вы")
	case VoiceThirdPerson:
		subject = name
	}

	var paras []Paragraph
	// Paragraph 1: Upbringing & childhood development.
	upParts := make([]string, 0, 4)
	if pre.BirthCity != "" {
		if ru {
			upParts = append(upParts, fmt.Sprintf("%s: ранние годы прошли в городе %s.", subject, pre.BirthCity))
		} else {
			upParts = append(upParts, fmt.Sprintf("%s grew up in %s.", subject, pre.BirthCity))
		}
	}
	if pre.SchoolPlan != "" || pre.DevFocus != "" {
		if ru {
			upParts = append(upParts, fmt.Sprintf("Школьный путь: %s; уклон развития — %s.", nonEmpty(pre.SchoolPlan, "общеобразовательный"), nonEmpty(pre.DevFocus, "гармоничное развитие")))
		} else {
			upParts = append(upParts, fmt.Sprintf("Upbringing centered on %s schooling with a focus on %s.", nonEmpty(pre.SchoolPlan, "public"), nonEmpty(pre.DevFocus, "balanced growth")))
		}
	}
	if pre.SecondaryTrack != "" {
		if ru {
			upParts = append(upParts, fmt.Sprintf("В старшей школе был выбран профиль «%s».", pre.SecondaryTrack))
		} else {
			upParts = append(upParts, fmt.Sprintf("Secondary studies specialized in %s.", pre.SecondaryTrack))
		}
	}
	if len(upParts) > 0 {
		paras = append(paras, Paragraph{
			Tick:     m.Actor.BirthTick,
			Date:     clock.FormatLang(m.Actor.BirthTick, lang),
			AgeYears: 0,
			Text:     strings.Join(upParts, " "),
			IsBridge: true,
		})
	}

	// Paragraph 2: Adulthood before succession.
	var adultParts []string
	if len(pre.EarnedDegrees) > 0 {
		if ru {
			adultParts = append(adultParts, fmt.Sprintf("До принятия семейного наследия получены дипломы: %s.", strings.Join(pre.EarnedDegrees, ", ")))
		} else {
			adultParts = append(adultParts, fmt.Sprintf("Before taking up the family mantle, earned %s.", strings.Join(pre.EarnedDegrees, ", ")))
		}
	}
	if pre.InitialRole != "" {
		if ru {
			adultParts = append(adultParts, fmt.Sprintf("Самостоятельная карьера началась на позиции «%s».", pre.InitialRole))
		} else {
			adultParts = append(adultParts, fmt.Sprintf("Independent career began in the role of %s.", pre.InitialRole))
		}
	}
	if pre.SpouseName != "" {
		if ru {
			switch pre.SpouseGender {
			case i18n.GenderFem:
				adultParts = append(adultParts, fmt.Sprintf("К этому рубежу рядом уже находилась супруга — %s.", pre.SpouseName))
			case i18n.GenderMasc:
				adultParts = append(adultParts, fmt.Sprintf("К этому рубежу рядом уже находился супруг — %s.", pre.SpouseName))
			default:
				adultParts = append(adultParts, fmt.Sprintf("К этому рубежу рядом уже был близкий партнёр — %s.", pre.SpouseName))
			}
		} else {
			adultParts = append(adultParts, fmt.Sprintf("Along the way, life was shared with %s.", pre.SpouseName))
		}
	}
	if len(pre.ChildrenNames) > 0 {
		if ru {
			adultParts = append(adultParts, fmt.Sprintf("В семье уже подрастали дети: %s.", strings.Join(pre.ChildrenNames, ", ")))
		} else {
			adultParts = append(adultParts, fmt.Sprintf("The next branch had already taken root with %s.", strings.Join(pre.ChildrenNames, ", ")))
		}
	}
	if len(adultParts) > 0 {
		paras = append(paras, Paragraph{
			Tick:     m.SuccessionTick,
			Date:     clock.FormatLang(m.SuccessionTick, lang),
			AgeYears: pre.SuccessionAge,
			Text:     strings.Join(adultParts, " "),
		})
	}

	// Paragraph 3: Passing of the mantle bridge.
	pred := strings.TrimSpace(m.InheritedFrom)
	if pred == "" {
		pred = pickText(ru, "the prior generation", "предыдущего поколения")
	}
	mantleText := fmt.Sprintf("At age %d, the family torch passed from %s to %s.", pre.SuccessionAge, pred, name)
	if ru {
		mantleText = fmt.Sprintf("В %d лет эстафета династии перешла от %s к %s.", pre.SuccessionAge, pred, name)
	}
	paras = append(paras, Paragraph{
		Tick:     m.SuccessionTick,
		Date:     clock.FormatLang(m.SuccessionTick, lang),
		AgeYears: pre.SuccessionAge,
		Text:     mantleText,
		Tone:     "good",
		IsBridge: true,
	})

	startYr := pre.BirthYear
	if startYr <= 0 {
		startYr = clock.Year(m.Actor.BirthTick)
	}
	endYr := clock.Year(m.SuccessionTick)
	if endYr < startYr {
		endYr = startYr + pre.SuccessionAge
	}
	title := pickText(ru, "Before the Mantle", "До принятия эстафеты")
	highlights := []StatDelta{
		{Label: pickText(ru, "Ages", "Возраст"), Value: fmt.Sprintf("0–%d", pre.SuccessionAge)},
		{Label: pickText(ru, "Origin", "Истоки"), Value: nonEmpty(pre.BirthCity, pickText(ru, "Family Home", "Родной дом"))},
	}
	return Chapter{
		Number:       num,
		Title:        title,
		Archetype:    ArchPrologue,
		StartTick:    m.Actor.BirthTick,
		EndTick:      m.SuccessionTick,
		StartYear:    startYr,
		EndYear:      endYr,
		StartAge:     0,
		EndAge:       pre.SuccessionAge,
		City:         pre.BirthCity,
		Generation:   m.Generation,
		ActorName:    name,
		IsPreHistory: true,
		Paragraphs:   paras,
		Highlights:   highlights,
	}
}

func synthesizeAncestorSummaryChapter(lang string, clock kernel.Clock, m DynastyMemberInput, num int) Chapter {
	ru := lang == "ru"
	name := strings.TrimSpace(m.Actor.FullName)
	startYr := clock.Year(m.Actor.BirthTick)
	endYr := clock.Year(m.Actor.CurrentTick)
	if endYr < startYr {
		endYr = startYr + m.DeathAge
	}
	role := nonEmpty(m.PeakRole, pickText(ru, "steward of the family", "хранитель рода"))
	nw := nonEmpty(m.FinalNWText, pickText(ru, "modest means", "скромного достатка"))
	text := fmt.Sprintf("Generation %d was led by %s (%d–%d, age %d), remembered as %s and leaving a legacy of %s.",
		m.Generation, name, startYr, endYr, m.DeathAge, role, nw)
	if ru {
		text = fmt.Sprintf("Поколение %d возглавлял(а) %s (%d–%d, %d лет): вершина пути — %s, итоговое наследие — %s.",
			m.Generation, name, startYr, endYr, m.DeathAge, role, nw)
	}
	// Clean zero-(а) Russian prose for legacy ancestor summary.
	if ru {
		text = fmt.Sprintf("Поколение %d в летописи рода представляет %s (%d–%d, возраст %d): вершина пути — %s, итоговое наследие — %s.",
			m.Generation, name, startYr, endYr, m.DeathAge, role, nw)
	}
	return Chapter{
		Number:     num,
		Title:      pickText(ru, "Legacy of "+name, "Наследие: "+name),
		Archetype:  ArchEpilogue,
		StartTick:  m.Actor.BirthTick,
		EndTick:    m.Actor.CurrentTick,
		StartYear:  startYr,
		EndYear:    endYr,
		StartAge:   0,
		EndAge:     m.DeathAge,
		City:       m.Actor.CurrentCity,
		Generation: m.Generation,
		ActorName:  name,
		Paragraphs: []Paragraph{{
			Tick:     m.Actor.CurrentTick,
			Date:     clock.FormatLang(m.Actor.CurrentTick, lang),
			AgeYears: m.DeathAge,
			Text:     text,
			IsBridge: true,
		}},
		Highlights: []StatDelta{
			{Label: pickText(ru, "Generation", "Поколение"), Value: fmt.Sprintf("%d", m.Generation)},
			{Label: pickText(ru, "Peak Role", "Вершина"), Value: role},
			{Label: pickText(ru, "Legacy", "Наследие"), Value: nw},
		},
	}
}

func nonEmpty(v, fallback string) string {
	if s := strings.TrimSpace(v); s != "" {
		return s
	}
	return fallback
}
