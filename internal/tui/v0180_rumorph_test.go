package tui_test

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/tui"
)

func collapsePaneText(plain string) string {
	var leftCols, rightCols []string
	for _, ln := range strings.Split(plain, "\n") {
		clean := strings.ReplaceAll(ln, "┃", "│")
		parts := strings.Split(clean, "│")
		switch {
		case len(parts) >= 4:
			leftCols = append(leftCols, strings.TrimSpace(parts[1]))
			rightCols = append(rightCols, strings.TrimSpace(parts[len(parts)-2]))
		case len(parts) == 3:
			leftCols = append(leftCols, strings.TrimSpace(parts[1]))
		default:
			leftCols = append(leftCols, strings.TrimSpace(ln))
		}
	}
	leftNorm := strings.Join(strings.Fields(strings.Join(leftCols, " ")), " ")
	rightNorm := strings.Join(strings.Fields(strings.Join(rightCols, " ")), " ")
	if rightNorm == "" {
		return leftNorm
	}
	return leftNorm + "\n" + rightNorm
}

func TestV0180RUMorphologyHotkeysDeskEndScreenAndContacts(t *testing.T) {
	t.Parallel()

	// 1. Cyrillic period hotkeys ('ю' / 'Ю' -> '.').
	if got := tui.NormalizeKey(keyRune('ю')); got != "." {
		t.Fatalf("NormalizeKey('ю') = %q, want %q", got, ".")
	}
	if got := tui.NormalizeKey(keyRune('Ю')); got != "." {
		t.Fatalf("NormalizeKey('Ю') = %q, want %q", got, ".")
	}

	eng, err := sim.NewPlayableModernEngine(18020, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		StartingAge:         62,
		CountryISO3:         "DEU",
		CityDefID:           "modern:city:berlin",
		StartingCashUSD:     9_000_000,
		BiologicalSex:       modern.BioSexFemale,
		GenderIdentity:      modern.GenderWoman,
		RomanticOrientation: modern.OrientHetero,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	actor.NameRef = kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
		"en": kernel.StrParam("Anna Sokolova"),
		"ru": kernel.StrParam("Анна Соколова"),
	})
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.FullNameEN = "Anna Sokolova"
	pc.FullNameRU = "Анна Соколова"
	pc.CulturePoolID = "east_slavic"
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	// Add female living contact, female deceased contact, and NB deceased contact.
	addPerson := func(nameEN, nameRU, gender, relKind string, alive bool) kernel.EntityID {
		e := ws.Entities.Add(kernel.Entity{
			Kind: kernel.KindPerson, DefID: "modern:person:contact", Alive: alive,
			NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
				"en": kernel.StrParam(nameEN),
				"ru": kernel.StrParam(nameRU),
			}),
		})
		_ = kernel.SetComponent(e, eng.Components, modern.CompPerson, modern.PersonComponent{
			FullNameEN: nameEN, FullNameRU: nameRU,
			NationalityEN: "German", NationalityRU: "Немка",
			AgeYears: 58, BiologicalSex: modern.BioSexFemale, GenderIdentity: gender,
			ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID,
		})
		ws.Graph.Add(kernel.Relation{
			From: actor.ID, To: e.ID, Kind: relKind, Symmetric: true, Strength: 82, CreatedAt: 1,
		})
		return e.ID
	}
	femLivingID := addPerson("Svetlana Ivanova", "Светлана Иванова", modern.GenderWoman, kernel.RelFriend, true)
	femDeadID := addPerson("Elena Petrova", "Елена Петрова", modern.GenderWoman, kernel.RelParent, false)
	nbDeadID := addPerson("Alex Rowan", "Алекс Роуэн", modern.GenderNonBinary, kernel.RelSibling, false)
	ws.Entities.RebuildIndexes()
	ws.Graph.RebuildIndexes()

	// Find Frankfurt city entity ID if present, otherwise use String param.
	ws.Chronicle = append(ws.Chronicle,
		kernel.ChronicleEntry{
			Tick: 1, Seq: ws.NextEventSeq(), Category: "life",
			Text: kernel.NewTextRef("modern.chron.relocated", map[string]kernel.ParamValue{
				"City":    kernel.StrParam("Франкфурт"),
				"Country": kernel.StrParam("Германия"),
			}),
		},
		kernel.ChronicleEntry{
			Tick: 2, Seq: ws.NextEventSeq(), Category: "autopilot",
			Text: kernel.NewTextRef("modern.chron.retired", map[string]kernel.ParamValue{
				"Age": kernel.IntParam(62),
			}),
		},
	)

	// 2. RU Desk renders "Родом из Берлина" (wide view), "Автопилот", inflected chronicle, and satisfies 120x36, 100x30 & 80x24 geometry.
	m := tui.NewModel(eng, tui.Options{Lang: "ru", ForceColorUnicode: true, Width: 120, Height: 36})
	for _, vp := range [][2]int{{120, 36}, {100, 30}, {80, 24}} {
		m.Width, m.Height = vp[0], vp[1]
		frame := m.View()
		assertFrameGeometry(t, "v0180_desk_ru", frame, vp[0], vp[1])
		plain := collapsePaneText(ansi.Strip(frame))
		if vp[0] >= 100 {
			if !strings.Contains(plain, "Родом из Берлина") {
				t.Fatalf("vp %dx%d missing 'Родом из Берлина':\n%s", vp[0], vp[1], plain)
			}
			if strings.Contains(plain, "Родом из Берлин ·") {
				t.Fatalf("vp %dx%d uninflected birth city:\n%s", vp[0], vp[1], plain)
			}
		}
		if !strings.Contains(plain, "Автопилот") {
			t.Fatalf("vp %dx%d missing 'Автопилот' chronicle badge:\n%s", vp[0], vp[1], plain)
		}
		if !strings.Contains(plain, "во Франкфурт") {
			t.Fatalf("vp %dx%d missing inflected 'во Франкфурт':\n%s", vp[0], vp[1], plain)
		}
		if !strings.Contains(plain, "Вышла на пенсию в 62 года") {
			t.Fatalf("vp %dx%d missing feminine agreed retirement line:\n%s", vp[0], vp[1], plain)
		}
	}

	// Verify EN label for "autopilot" category too.
	m.Lang = "en"
	m.Width, m.Height = 120, 36
	if plainEN := ansi.Strip(m.View()); !strings.Contains(plainEN, "Autopilot") {
		t.Fatalf("expected EN 'Autopilot' chronicle label:\n%s", plainEN)
	}

	// 3. Social tab & InspectPerson drawer gender-agreed "Жива", "Умерла", "Умерли".
	m.Lang = "ru"
	m.ActiveTab = tui.TabSocial
	m.ShowDrawer = true
	soc := eng.QuerySocial("ru")
	all := append(append(append([]sim.SocialContactRow(nil), soc.Contacts...), soc.Peers...), soc.Memorial...)
	findIdx := func(id kernel.EntityID) int {
		for idx, row := range all {
			if row.PersonID == id {
				return idx
			}
		}
		return -1
	}

	m.SocialCursor = findIdx(femLivingID)
	if m.SocialCursor < 0 {
		t.Fatal("missing femLivingID in social list")
	}
	drawerFemLiving := ansi.Strip(m.View())
	assertFrameGeometry(t, "v0180_drawer_fem_living", m.View(), 120, 36)
	if !strings.Contains(drawerFemLiving, "Жива") {
		t.Fatalf("expected 'Жива' in drawer for living woman:\n%s", drawerFemLiving)
	}

	m.SocialCursor = findIdx(femDeadID)
	drawerFemDead := ansi.Strip(m.View())
	if !strings.Contains(drawerFemDead, "Умерла") {
		t.Fatalf("expected 'Умерла' in drawer & memorial for deceased woman:\n%s", drawerFemDead)
	}

	m.SocialCursor = findIdx(nbDeadID)
	drawerNBDead := ansi.Strip(m.View())
	if !strings.Contains(drawerNBDead, "Умерли") {
		t.Fatalf("expected 'Умерли' in drawer & memorial for deceased NB contact:\n%s", drawerNBDead)
	}

	// 4. RU EndScreen memorial subtitle ("Памяти Анны Соколовой — прожито 82 года").
	actor.Alive = false
	pc.AgeYears = 82
	pc.DeathCauseKey = "old_age"
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	m.ShowDrawer = false
	m.OpenModal("end_screen")
	for _, vp := range [][2]int{{120, 36}, {80, 24}} {
		m.Width, m.Height = vp[0], vp[1]
		frame := m.View()
		assertFrameGeometry(t, "v0180_endscreen_ru", frame, vp[0], vp[1])
		plain := collapsePaneText(ansi.Strip(frame))
		if !strings.Contains(plain, "Памяти Анны Соколовой — прожито 82 года") {
			t.Fatalf("vp %dx%d missing RU genitive memorial subtitle:\n%s", vp[0], vp[1], plain)
		}
	}
}
