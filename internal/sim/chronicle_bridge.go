package sim

import (
	"context"
	"fmt"
	"strings"

	"worldline/internal/chronicle"
	"worldline/internal/domain/modern"
	"worldline/internal/i18n"
	"worldline/internal/kernel"
	"worldline/internal/sim/wire"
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

	return chronicle.Build(chronicle.BuildInput{
		Seed:  ws.Seed,
		Lang:  lang,
		Voice: voice,
		Clock: ws.Clock,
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
		Entries: entries,
		Catalog: cat,
		ResolveParams: func(ref kernel.TextRef, atTick kernel.Tick) map[string]i18n.Param {
			params, _ := e.ResolveTextRefParamsAtTick(lang, ref, atTick, 0)
			return params
		},
		RenderFallback: func(ref kernel.TextRef, atTick kernel.Tick) string {
			return e.RenderTextRefAtTick(lang, ref, atTick)
		},
	}), nil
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
	book, err := e.BuildLifeBook(lang, chronicle.VoiceThirdPerson)
	if err != nil {
		return wire.LifeBookDTO{Lang: lang}
	}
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
				Label: h.Label,
				Value: h.Value,
			})
		}
		chapters = append(chapters, wire.LifeBookChapterDTO{
			Number:     ch.Number,
			Title:      ch.Title,
			Archetype:  string(ch.Archetype),
			StartTick:  ch.StartTick,
			EndTick:    ch.EndTick,
			StartYear:  ch.StartYear,
			EndYear:    ch.EndYear,
			StartAge:   ch.StartAge,
			EndAge:     ch.EndAge,
			City:       ch.City,
			Paragraphs: paras,
			Highlights: highlights,
		})
	}
	return wire.LifeBookDTO{
		Title:       book.Title,
		Subtitle:    book.Subtitle,
		AuthorName:  book.AuthorName,
		Lang:        book.Lang,
		Voice:       string(book.Voice),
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
	book, err := e.BuildLifeBook(lang, chronicle.VoiceThirdPerson)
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
