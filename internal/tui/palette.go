package tui

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"unicode"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/sim"
)

// PaletteItem describes one searchable action in the localized fuzzy Command Palette.
// Every mutating simulation command specifies Preview != nil so it routes strictly through the 3-part Action Preview modal.
type PaletteItem struct {
	ID       string
	Category string
	Title    string
	Keywords string
	Shortcut string
	Preview  *kernel.CommandEnvelope
	Action   func(m *Model)
}

type scoredPaletteItem struct {
	item  PaletteItem
	score int
	order int
}

// OpenPalette opens the localized fuzzy Command Palette and traps text input at Layer 1.
func (m *Model) OpenPalette() {
	m.ShowPalette = true
	m.PaletteQuery = ""
	m.PaletteCursor = 0
}

// FuzzyMatchScore computes a deterministic Unicode case-folded fuzzy subsequence match score.
// Higher scores represent tighter matches (exact substring / prefix / contiguous runes).
func FuzzyMatchScore(query, target string) (int, bool) {
	q := []rune(strings.TrimSpace(strings.ToLower(query)))
	if len(q) == 0 {
		return 100, true
	}
	t := []rune(strings.ToLower(target))
	if len(t) == 0 || len(q) > len(t) {
		return 0, false
	}

	// Exact substring fast-path gets top priority.
	qStr := string(q)
	tStr := string(t)
	if idx := strings.Index(tStr, qStr); idx >= 0 {
		bonus := 0
		if idx == 0 {
			bonus = 300
		} else {
			prev := []rune(tStr[:idx])
			if len(prev) > 0 && !unicode.IsLetter(prev[len(prev)-1]) && !unicode.IsDigit(prev[len(prev)-1]) {
				bonus = 200
			}
		}
		return 1000 + bonus - idx*2 - len(t), true
	}

	// Ordered fuzzy subsequence match across Unicode runes.
	score := 0
	qi := 0
	lastMatch := -2
	for ti, tr := range t {
		if qi < len(q) && tr == q[qi] {
			score += 20
			if ti == lastMatch+1 {
				score += 35 // contiguous rune bonus
			}
			if ti == 0 || (!unicode.IsLetter(t[ti-1]) && !unicode.IsDigit(t[ti-1])) {
				score += 25 // word boundary bonus
			}
			lastMatch = ti
			qi++
		}
	}
	if qi < len(q) {
		return 0, false
	}
	return score - len(t)/2, true
}

// BuildPaletteItems constructs the bilingual catalog of navigation, timeline, and Preview-routed simulation actions.
func (m *Model) BuildPaletteItems() []PaletteItem {
	ru := m.Lang == "ru"
	pick := func(en, ruText string) string {
		if ru {
			return ruText
		}
		return en
	}

	items := []PaletteItem{
		{
			ID: "toggle_play", Category: pick("Time", "Время"),
			Title:    pick("Play / Pause Live Time", "Запустить / поставить на паузу время"),
			Keywords: "play pause clock time space время пауза старт",
			Shortcut: "[Space]",
			Action:   func(mod *Model) { _ = mod.TogglePlay() },
		},
		{
			ID: "step_month", Category: pick("Time", "Время"),
			Title:    pick("Step 1 Month Forward", "Шаг на 1 месяц вперёд"),
			Keywords: "advance step turn next month ход шаг вперёд месяц",
			Shortcut: "[.]",
			Action:   func(mod *Model) { mod.StepOneMonth() },
		},
		{
			ID: "open_graph", Category: pick("Life", "Жизнь"),
			Title:    pick("Open Life Journal & Progress Graph", "Открыть дневник и график прогресса"),
			Keywords: "journal graph chart progress history дневник график история прогресс",
			Shortcut: "[J]",
			Action:   func(mod *Model) { mod.OpenJournalGraph() },
		},
		{
			ID: "tab_desk", Category: pick("View", "Вид"),
			Title:    pick("Go to Life Story & Profile", "Раздел 1: Жизнь и профиль"),
			Keywords: "life story desk opportunities chronicle focus жизнь история пульт",
			Shortcut: "[1]",
			Action:   func(mod *Model) { mod.ActiveTab = TabDesk },
		},
		{
			ID: "tab_career", Category: pick("View", "Вид"),
			Title:    pick("Go to Career, Jobs & Lifestyle", "Раздел 2: Карьера, работа и быт"),
			Keywords: "career jobs profile gear items карьера работа профиль",
			Shortcut: "[2]",
			Action:   func(mod *Model) { mod.ActiveTab = TabCareer },
		},
		{
			ID: "tab_business", Category: pick("View", "Вид"),
			Title:    pick("Go to My Businesses & Ventures", "Раздел 2: Мои бизнесы"),
			Keywords: "business company venture levers manager бизнес компания предприятие",
			Shortcut: "[4]",
			Action:   func(mod *Model) { mod.ActiveTab = TabBusiness },
		},
		{
			ID: "tab_markets", Category: pick("View", "Вид"),
			Title:    pick("Go to Stock Markets & Bonds", "Раздел 2: Рынки и облигации"),
			Keywords: "markets equities stocks bonds debt рынки акции облигации",
			Shortcut: "",
			Action:   func(mod *Model) { mod.ActiveTab = TabMarkets },
		},
		{
			ID: "tab_social", Category: pick("View", "Вид"),
			Title:    pick("Go to People, Family & Peers", "Раздел 3: Люди, семья и сверстники"),
			Keywords: "social family peers friends marry heir связи семья сверстники брак наследник",
			Shortcut: "[3]",
			Action:   func(mod *Model) { mod.ActiveTab = TabSocial },
		},
		{
			ID: "tab_world", Category: pick("View", "Вид"),
			Title:    pick("Go to World Economies & Cities", "Раздел 3: Мир и города"),
			Keywords: "world macro cities relocate timeline мир макро города таймлайн",
			Shortcut: "[6]",
			Action:   func(mod *Model) { mod.ActiveTab = TabWorld },
		},
		{
			ID: "toggle_drawer", Category: pick("View", "Вид"),
			Title:    pick("Toggle Details Inspector", "Открыть / закрыть Инспектор"),
			Keywords: "inspect drawer modifiers provenance инспектор детали",
			Shortcut: "[i]",
			Action:   func(mod *Model) { mod.ShowDrawer = !mod.ShowDrawer },
		},
		{
			ID: "cycle_focus", Category: pick("Life", "Жизнь"),
			Title:    pick("Change Current Life Focus", "Сменить главное занятие"),
			Keywords: "focus grind upskill network scout recover фокус обучение отдых",
			Shortcut: "[F]",
			Action:   func(mod *Model) { mod.cycleFocus() },
		},
		{
			ID: "fork_timeline", Category: pick("Sandbox", "Песочница"),
			Title:    pick("Fork Branching Timeline (Sandbox)", "Создать ветку таймлайна (Песочница)"),
			Keywords: "fork branch timeline savepoint форк ветка таймлайн песочница",
			Shortcut: "[K]",
			Action:   func(mod *Model) { mod.ForkTimeline() },
		},
		{
			ID: "diff_timelines", Category: pick("Sandbox", "Песочница"),
			Title:    pick("Compare 2 Timeline Branches (Sandbox)", "Сравнить 2 ветки таймлайна (Песочница)"),
			Keywords: "diff compare branch common tick сравнить ветки",
			Shortcut: "[D]",
			Action:   func(mod *Model) { mod.OpenTimelineDiff() },
		},
		{
			ID: "life_review", Category: pick("Life", "Жизнь"),
			Title:    pick("Open Full Life Dossier", "Открыть полное досье жизни"),
			Keywords: "life review dossier markdown export итоги жизни досье экспорт",
			Shortcut: "[E]",
			Action: func(mod *Model) {
				mod.ShowLifeReview = true
				mod.LifeReviewScroll = 0
			},
		},
		{
			ID: "toggle_lang", Category: pick("View", "Вид"),
			Title:    pick("Switch Language (EN <-> RU)", "Переключить язык (RU <-> EN)"),
			Keywords: "language locale english russian язык локаль русский английский",
			Shortcut: "[L]",
			Action:   func(mod *Model) { mod.ToggleLang() },
		},
		{
			ID: "cycle_icons", Category: pick("View", "Вид"),
			Title:    pick("Cycle Icon Style (Unicode / Nerd Fonts / ASCII)", "Сменить стиль иконок (Юникод / Nerd Fonts / ASCII)"),
			Keywords: "icons nerd fonts ascii unicode visual theme иконки шрифт визуал",
			Shortcut: "[V]",
			Action:   func(mod *Model) { mod.CycleIconMode() },
		},
		{
			ID: "open_help", Category: pick("View", "Вид"),
			Title:    pick("Open Controls & Help", "Открыть справку и управление"),
			Keywords: "help controls hotkeys keys справка помощь клавиши",
			Shortcut: "[?]",
			Action:   func(mod *Model) { mod.ShowHelp = true },
		},
	}

	// Dynamic mutating simulation actions — ALL routed strictly through the 3-part Action Preview modal!
	mkts := m.Engine.QueryMarkets(m.Lang, 0, 36)
	if len(mkts.Equities) > 0 {
		idx := minInt(maxInt(m.MarketCursor, 0), len(mkts.Equities)-1)
		eq := mkts.Equities[idx]
		rawBuy, _ := sim.MarshalPayload(sim.BuyAssetPayload{MarketID: eq.MarketID, Qty: 1})
		envBuy := kernel.CommandEnvelope{Type: sim.CmdBuyAsset, Payload: rawBuy}
		items = append(items, PaletteItem{
			ID: "buy_equity", Category: pick("Market", "Рынок"),
			Title:    fmt.Sprintf("%s: %s %s", pick("Buy 1 Share", "Купить 1 акцию"), eq.CountryISO3, eq.Name),
			Keywords: "buy equity stock market invest купить акцию рынок инвестиции",
			Shortcut: "[B]",
			Preview:  &envBuy,
		})
		rawSell, _ := sim.MarshalPayload(sim.SellAssetPayload{MarketID: eq.MarketID, Qty: 1})
		envSell := kernel.CommandEnvelope{Type: sim.CmdSellAsset, Payload: rawSell}
		items = append(items, PaletteItem{
			ID: "sell_equity", Category: pick("Market", "Рынок"),
			Title:    fmt.Sprintf("%s: %s %s", pick("Sell 1 Share", "Продать 1 акцию"), eq.CountryISO3, eq.Name),
			Keywords: "sell equity stock market продать акцию рынок",
			Shortcut: "[S]",
			Preview:  &envSell,
		})
	}
	if len(mkts.Bonds) > 0 {
		idx := minInt(maxInt(m.BondCursor, 0), len(mkts.Bonds)-1)
		bd := mkts.Bonds[idx]
		rawBond, _ := sim.MarshalPayload(sim.BuyBondPayload{CountryID: bd.CountryID, Principal: 100_000})
		envBond := kernel.CommandEnvelope{Type: sim.CmdBuyBond, Payload: rawBond}
		items = append(items, PaletteItem{
			ID: "buy_bond", Category: pick("Market", "Рынок"),
			Title:    fmt.Sprintf("%s: %s", pick("Buy Sovereign Bond", "Купить гособлигации"), bd.ISO3),
			Keywords: "buy bond sovereign treasury yield купить облигацию гособлигации",
			Shortcut: "[O]",
			Preview:  &envBond,
		})
	}

	ch := m.Engine.QueryCharacter(m.Lang)
	if len(ch.Careers) > 0 {
		idx := minInt(maxInt(m.CareerCursor, 0), len(ch.Careers)-1)
		role := ch.Careers[idx]
		rawApply, _ := sim.MarshalPayload(sim.ApplyJobPayload{CareerDefID: role.DefID, RemoteTier: role.RemoteTier})
		envApply := kernel.CommandEnvelope{Type: sim.CmdApplyJob, Payload: rawApply}
		items = append(items, PaletteItem{
			ID: "apply_job", Category: pick("Career", "Карьера"),
			Title:    fmt.Sprintf("%s: %s", pick("Apply for Role", "Откликнуться на вакансию"), role.Name),
			Keywords: "apply job career work remote работа вакансия отклик карьера",
			Shortcut: "[Enter]",
			Preview:  &envApply,
		})
	}
	rawLife, _ := sim.MarshalPayload(sim.SetLifestylePayload{Tier: nextLifestyle(ch.LifestyleTier)})
	envLife := kernel.CommandEnvelope{Type: sim.CmdSetLifestyle, Payload: rawLife}
	items = append(items, PaletteItem{
		ID: "set_lifestyle", Category: pick("Career", "Карьера"),
		Title:    pick("Cycle Lifestyle Tier", "Сменить уровень жизни"),
		Keywords: "lifestyle frugal modest comfortable luxury уровень жизни расходы",
		Shortcut: "[S]",
		Preview:  &envLife,
	})
	rawLaptop, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "used_laptop"})
	envLaptop := kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawLaptop}
	items = append(items, PaletteItem{
		ID: "buy_laptop", Category: pick("Career", "Карьера"),
		Title:    pick("Buy Used Laptop", "Купить б/у ноутбук"),
		Keywords: "buy item gear laptop купить ноутбук имущество",
		Shortcut: "[B]",
		Preview:  &envLaptop,
	})
	envRetire := kernel.CommandEnvelope{Type: sim.CmdRetire}
	items = append(items, PaletteItem{
		ID: "retire", Category: pick("Career", "Карьера"),
		Title:    pick("Voluntary Retire (Age >= 55)", "Выйти на пенсию (возраст >= 55)"),
		Keywords: "retire retirement life review пенсия завершить карьеру",
		Shortcut: "[X]",
		Preview:  &envRetire,
	})

	sectors := m.Engine.Bundle.SectorList()
	if len(sectors) > 0 {
		idx := minInt(maxInt(m.BizSectorCursor, 0), len(sectors)-1)
		sec := sectors[idx]
		secName := m.Engine.RenderTextRef(m.Lang, kernel.NewTextRef(sec.NameKey, nil))
		seedCap := m.defaultSeedCapital()
		rawBiz, _ := sim.MarshalPayload(sim.StartBusinessPayload{SectorID: sec.ID, SeedCapital: seedCap})
		envBiz := kernel.CommandEnvelope{Type: sim.CmdStartBusiness, Payload: rawBiz}
		items = append(items, PaletteItem{
			ID: "start_business", Category: pick("Biz", "Бизнес"),
			Title:    fmt.Sprintf("%s: %s", pick("Start Business Venture", "Основать бизнес"), secName),
			Keywords: "start business company venture founder бизнес основать предприятие стартап",
			Shortcut: "[N]",
			Preview:  &envBiz,
		})
	}
	bizList := m.Engine.QueryBusinesses(m.Lang)
	if len(bizList) > 0 {
		idx := minInt(maxInt(m.BizCursor, 0), len(bizList)-1)
		bz := bizList[idx]
		rawGM, _ := sim.MarshalPayload(sim.SetBusinessLeversPayload{
			BusinessID: bz.BusinessID, Headcount: bz.Headcount,
			PricingLever: bz.PricingLever, MarketingLever: bz.MarketingLever, ReinvestLever: bz.ReinvestLever,
			HasGM: !bz.HasGM,
		})
		envGM := kernel.CommandEnvelope{Type: sim.CmdSetBusinessLevers, Payload: rawGM}
		items = append(items, PaletteItem{
			ID: "toggle_gm", Category: pick("Biz", "Бизнес"),
			Title:    fmt.Sprintf("%s: %s", pick("Toggle Business GM", "Нанять/снять директора"), bz.Name),
			Keywords: "business gm manager delegate bandwidth бизнес директор делегировать",
			Shortcut: "[G]",
			Preview:  &envGM,
		})
		rawExit, _ := sim.MarshalPayload(sim.ExitBusinessPayload{BusinessID: bz.BusinessID})
		envExit := kernel.CommandEnvelope{Type: sim.CmdExitBusiness, Payload: rawExit}
		items = append(items, PaletteItem{
			ID: "exit_business", Category: pick("Biz", "Бизнес"),
			Title:    fmt.Sprintf("%s: %s", pick("Exit Business (Equity Value)", "Продать бизнес"), bz.Name),
			Keywords: "exit sell business equity value cgt продать бизнес выход",
			Shortcut: "[X]",
			Preview:  &envExit,
		})
	}

	soc := m.Engine.QuerySocial(m.Lang)
	allPeople := append(append(append([]sim.SocialContactRow(nil), soc.Contacts...), soc.Peers...), soc.Memorial...)
	if len(allPeople) > 0 {
		idx := minInt(maxInt(m.SocialCursor, 0), len(allPeople)-1)
		p := allPeople[idx]
		rawDeepen, _ := sim.MarshalPayload(sim.SocialActionPayload{TargetID: p.PersonID, Kind: "deepen_bond"})
		envDeepen := kernel.CommandEnvelope{Type: sim.CmdSocialAction, Payload: rawDeepen}
		items = append(items, PaletteItem{
			ID: "social_deepen", Category: pick("Social", "Связи"),
			Title:    fmt.Sprintf("%s: %s", pick("Deepen Bond", "Укрепить связь"), p.Name),
			Keywords: "social deepen bond friend trust связи укрепить дружба доверие",
			Shortcut: "[G]",
			Preview:  &envDeepen,
		})
		if m.IsSandboxMode() {
			rawSwitch, _ := sim.MarshalPayload(sim.SwitchActorPayload{TargetPersonID: p.PersonID})
			envSwitch := kernel.CommandEnvelope{Type: sim.CmdSwitchActor, Payload: rawSwitch}
			items = append(items, PaletteItem{
				ID: "switch_actor", Category: pick("Sandbox", "Песочница"),
				Title:    fmt.Sprintf("%s: %s", pick("Switch Active Character (Sandbox)", "Переключить персонажа (Песочница)"), p.Name),
				Keywords: "switch actor character peer dynasty sandbox переключить персонаж сверстник песочница",
				Shortcut: "[W]",
				Preview:  &envSwitch,
			})
		}
	}

	world := m.Engine.QueryWorld(m.Lang)
	if len(world.Cities) > 0 {
		idx := minInt(maxInt(m.CityCursor, 0), len(world.Cities)-1)
		ci := world.Cities[idx]
		if ci.IsCurrent {
			for _, other := range world.Cities {
				if !other.IsCurrent {
					ci = other
					break
				}
			}
		}
		rawReloc, _ := sim.MarshalPayload(sim.RelocatePayload{TargetCityID: ci.CityID})
		envReloc := kernel.CommandEnvelope{Type: sim.CmdRelocate, Payload: rawReloc}
		items = append(items, PaletteItem{
			ID: "relocate", Category: pick("World", "Мир"),
			Title:    fmt.Sprintf("%s: %s (%s)", pick("Relocate to City", "Переехать в город"), ci.Name, ci.CountryISO3),
			Keywords: "relocate move city country exit tax переезд переехать город страна",
			Shortcut: "[R]",
			Preview:  &envReloc,
		})
	}
	items = append(items, PaletteItem{
		ID: "global_city_search", Category: pick("World", "Мир"),
		Title:    pick("Search World Cities (186 Countries)", "Поиск городов мира (186 стран)"),
		Keywords: "global earth 1080 1116 180 186 city move search мир планета поиск город",
		Shortcut: "[G]",
		Action:   func(mod *Model) { mod.OpenGlobalSearch() },
	})

	// v0.2 Deep World actions: Politics Lobbying, Biotech Longevity, Offshore Custody, Legal Defense (all Preview-routed).
	rawLobbyTax, _ := sim.MarshalPayload(sim.LobbyPolicyPayload{Target: sim.LobbyTargetTaxRelief})
	envLobbyTax := kernel.CommandEnvelope{Type: sim.CmdLobbyPolicy, Payload: rawLobbyTax}
	items = append(items, PaletteItem{
		ID: "lobby_tax_relief", Category: pick("Pol", "Полит"),
		Title:    pick("Lobby Policy: Tax Relief Campaign", "Лоббизм: кампания за снижение налогов"),
		Keywords: "lobby politics election tax relief coalition лобби политика налоги выборы",
		Shortcut: "",
		Preview:  &envLobbyTax,
	})
	rawLobbyCtrl, _ := sim.MarshalPayload(sim.LobbyPolicyPayload{Target: sim.LobbyTargetEaseControls})
	envLobbyCtrl := kernel.CommandEnvelope{Type: sim.CmdLobbyPolicy, Payload: rawLobbyCtrl}
	items = append(items, PaletteItem{
		ID: "lobby_ease_controls", Category: pick("Pol", "Полит"),
		Title:    pick("Lobby Policy: Ease Capital Controls", "Лоббизм: смягчить валютный контроль"),
		Keywords: "lobby politics capital controls fx outflow лобби валютный контроль капитал",
		Shortcut: "",
		Preview:  &envLobbyCtrl,
	})
	envBiotech := kernel.CommandEnvelope{Type: sim.CmdBiotechTherapy}
	items = append(items, PaletteItem{
		ID: "biotech_therapy", Category: pick("Tech", "Техн"),
		Title:    pick("Biotech Longevity Therapy (+4y Bio Offset)", "Терапия биотех-долголетия (+4 г. резерва)"),
		Keywords: "biotech longevity therapy health age tech wave биотех долголетие здоровье терапия",
		Shortcut: "",
		Preview:  &envBiotech,
	})
	rawOffDep, _ := sim.MarshalPayload(sim.OffshoreTransferPayload{Direction: sim.OffshoreDeposit, AmountUSD: 5_000_000, Jurisdiction: "CHE"})
	envOffDep := kernel.CommandEnvelope{Type: sim.CmdOffshoreTransfer, Payload: rawOffDep}
	items = append(items, PaletteItem{
		ID: "offshore_deposit", Category: pick("Legal", "Право"),
		Title:    pick("Offshore Custody Deposit ($50K -> CHE)", "Перевод в офшорную юрисдикцию ($50K -> CHE)"),
		Keywords: "offshore deposit switzerland che legal tax custody офшор перевод швейцария капитал",
		Shortcut: "",
		Preview:  &envOffDep,
	})
	rawLegalDef, _ := sim.MarshalPayload(sim.LegalDefensePayload{Tier: 1})
	envLegalDef := kernel.CommandEnvelope{Type: sim.CmdLegalDefense, Payload: rawLegalDef}
	items = append(items, PaletteItem{
		ID: "legal_defense_t1", Category: pick("Legal", "Право"),
		Title:    pick("Retain Legal Defense Counsel (Tier 1)", "Нанять юридическую защиту (уровень T1)"),
		Keywords: "legal defense lawyer counsel audit compliance trial юрист защита суд проверка комплаенс",
		Shortcut: "",
		Preview:  &envLegalDef,
	})

	// v0.6 Structured Education, Degrees, Campaigns & Child Schooling actions (all Preview-routed).
	rawNight, _ := sim.MarshalPayload(sim.EnrollEducationPayload{Kind: "night_school"})
	envNight := kernel.CommandEnvelope{Type: sim.CmdEnrollEducation, Payload: rawNight}
	items = append(items, PaletteItem{
		ID: "edu_night_school", Category: pick("Edu", "Учёба"),
		Title:    pick("Enroll in Night School (Catch-Up)", "Записаться в вечернюю школу"),
		Keywords: "night school catch up education study вечерняя школа учёба образование",
		Shortcut: "",
		Preview:  &envNight,
	})
	for _, deg := range []struct {
		tier  string
		en    string
		ru    string
		kw    string
		short string
	}{
		{modern.DegreeVocational, "Apply: Vocational Diploma (2y)", "Поступить: Проф. диплом / СПО (2 г.)", "vocational college trade diploma колледж диплом ремесло", ""},
		{modern.DegreeBachelors, "Apply: Bachelor's Degree (3-4y)", "Поступить: Бакалавриат (3-4 г.)", "bachelors university degree college бакалавриат университет вуз", "[U]"},
		{modern.DegreeMasters, "Apply: Master's Degree (2y)", "Поступить: Магистратура (2 г.)", "masters degree msc ma graduate магистратура магистр", ""},
		{modern.DegreeMBA, "Apply: MBA Program (2y)", "Поступить: Программа MBA (2 г.)", "mba business school finance management мба бизнес школа", ""},
		{modern.DegreeProfessional, "Apply: Professional Degree (MD / JD / Specialist)", "Поступить: Специалитет / MD / JD / Staatsexamen", "professional md jd medicine law specialist специалитет медицина право", ""},
		{modern.DegreePhD, "Apply: PhD Doctorate (4y — Scientist Track)", "Поступить: Аспирантура PhD (4 г. — наука)", "phd doctorate scientist research lab аспирантура наука учёный", ""},
	} {
		rawDeg, _ := sim.MarshalPayload(sim.EnrollEducationPayload{Kind: "degree", DegreeTier: deg.tier})
		envDeg := kernel.CommandEnvelope{Type: sim.CmdEnrollEducation, Payload: rawDeg}
		items = append(items, PaletteItem{
			ID: "edu_degree_" + deg.tier, Category: pick("Edu", "Учёба"),
			Title:    pick(deg.en, deg.ru),
			Keywords: deg.kw,
			Shortcut: deg.short,
			Preview:  &envDeg,
		})
	}
	// v0.9.0 Academic Publishing, Patents & Deep-Tech Spinout actions (all Preview-routed).
	rawPub, _ := sim.MarshalPayload(sim.PublishPaperPayload{})
	envPub := kernel.CommandEnvelope{Type: sim.CmdPublishPaper, Payload: rawPub}
	items = append(items, PaletteItem{
		ID: "publish_paper", Category: pick("Research", "Наука"),
		Title:    pick("Publish Peer-Reviewed Paper", "Опубликовать научную статью"),
		Keywords: "publish paper academic journal research science phd статья наука публикация исследование",
		Shortcut: "",
		Preview:  &envPub,
	})
	rawPat, _ := sim.MarshalPayload(sim.FilePatentPayload{})
	envPat := kernel.CommandEnvelope{Type: sim.CmdFilePatent, Payload: rawPat}
	items = append(items, PaletteItem{
		ID: "file_patent", Category: pick("Research", "Наука"),
		Title:    pick("File IP Patent (5-10y Royalties)", "Подать патентную заявку (роялти 5-10 лет)"),
		Keywords: "patent ip royalty invention tech wave research патент роялти изобретение наука",
		Shortcut: "",
		Preview:  &envPat,
	})
	rawSpin, _ := sim.MarshalPayload(sim.SpinoutDeepTechPayload{PatentID: ch.UnlaunchedPatentID})
	envSpin := kernel.CommandEnvelope{Type: sim.CmdSpinoutDeepTech, Payload: rawSpin}
	items = append(items, PaletteItem{
		ID: "spinout_deep_tech", Category: pick("Research", "Наука"),
		Title:    pick("Launch Deep-Tech Spinout (From Patent)", "Запустить наукоёмкий спин-аут (по патенту)"),
		Keywords: "spinout deep tech startup patent business founder спин-аут стартап патент бизнес наука",
		Shortcut: "",
		Preview:  &envSpin,
	})

	nextJSActive := !ch.JobSearchActive && !ch.NotSeekingJob
	nextJSNotSeek := ch.JobSearchActive
	rawToggleJS, _ := sim.MarshalPayload(sim.ToggleJobSearchPayload{
		Active:        nextJSActive,
		NotSeekingJob: &nextJSNotSeek,
		TargetTrack:   ch.JobSearchTargetTrack,
		TargetBranch:  ch.JobSearchTargetBranch,
	})
	envToggleJS := kernel.CommandEnvelope{Type: sim.CmdToggleJobSearch, Payload: rawToggleJS}
	items = append(items, PaletteItem{
		ID: "toggle_job_search", Category: pick("Career", "Карьера"),
		Title:    pick("Cycle Job Search (Active / Not Looking / Off)", "Переключить поиск работы (Активен / Не ищу / Выкл)"),
		Keywords: "job search toggle interview recruiter active not looking opt out поиск работы собеседование рекрутер не ищу",
		Shortcut: "[H]",
		Preview:  &envToggleJS,
	})
	if ch.Employed {
		envResign := kernel.CommandEnvelope{Type: sim.CmdResignJob}
		items = append(items, PaletteItem{
			ID: "resign_job", Category: pick("Career", "Карьера"),
			Title:    pick("Resign from Current Job (Keep Resume, No Severance)", "Уволиться с текущей работы (опыт сохранится, без пособия)"),
			Keywords: "resign quit leave job employer уволиться уйти работа работодатель",
			Shortcut: "[R]",
			Preview:  &envResign,
		})
	}
	rawHunt, _ := sim.MarshalPayload(sim.RunCampaignPayload{Kind: "job_hunt"})
	envHunt := kernel.CommandEnvelope{Type: sim.CmdRunCampaign, Payload: rawHunt}
	items = append(items, PaletteItem{
		ID: "campaign_job_hunt", Category: pick("Career", "Карьера"),
		Title:    pick("Run Job Hunt Campaign (Likely / Stretch / Dream)", "Запустить кампанию поиска работы (3 уровня)"),
		Keywords: "job hunt career campaign headhunter likely stretch dream работа поиск карьера хедхантер",
		Shortcut: "",
		Preview:  &envHunt,
	})
	rawPitch, _ := sim.MarshalPayload(sim.RunCampaignPayload{Kind: "venture_pitch"})
	envPitch := kernel.CommandEnvelope{Type: sim.CmdRunCampaign, Payload: rawPitch}
	items = append(items, PaletteItem{
		ID: "campaign_venture_pitch", Category: pick("Biz", "Бизнес"),
		Title:    pick("Run Venture Pitch Campaign (Likely / Stretch / Dream)", "Запустить кампанию поиска проектов (3 уровня)"),
		Keywords: "venture pitch business cofounder franchise campaign бизнес стартап франшиза поиск",
		Shortcut: "",
		Preview:  &envPitch,
	})
	for _, c := range soc.Contacts {
		if c.Relation == kernel.RelChild && c.Alive && c.AgeYears < 18 {
			rawTut, _ := sim.MarshalPayload(sim.SetChildSchoolPayload{ChildID: c.PersonID, Plan: modern.ChildSchoolTutored})
			envTut := kernel.CommandEnvelope{Type: sim.CmdSetChildSchool, Payload: rawTut}
			items = append(items, PaletteItem{
				ID: fmt.Sprintf("child_school_tutored_%d", c.PersonID), Category: pick("Family", "Семья"),
				Title:    fmt.Sprintf("%s: %s", pick("Child Schooling -> Public + Tutoring", "Обучение ребёнка -> Репетиторы"), c.Name),
				Keywords: "child school tutoring education family ребёнок школа репетиторы обучение",
				Preview:  &envTut,
			})
			rawPriv, _ := sim.MarshalPayload(sim.SetChildSchoolPayload{ChildID: c.PersonID, Plan: modern.ChildSchoolPrivate})
			envPriv := kernel.CommandEnvelope{Type: sim.CmdSetChildSchool, Payload: rawPriv}
			items = append(items, PaletteItem{
				ID: fmt.Sprintf("child_school_private_%d", c.PersonID), Category: pick("Family", "Семья"),
				Title:    fmt.Sprintf("%s: %s", pick("Child Schooling -> Private Academy", "Обучение ребёнка -> Частная академия"), c.Name),
				Keywords: "child school private academy education family ребёнок частная школа академия",
				Preview:  &envPriv,
			})
			break
		}
	}

	return items
}

// FilterPaletteItems returns matching PaletteItems ranked deterministically by FuzzyMatchScore.
func (m *Model) FilterPaletteItems(query string) []PaletteItem {
	all := m.BuildPaletteItems()
	if strings.TrimSpace(query) == "" {
		return all
	}
	var scored []scoredPaletteItem
	for idx, it := range all {
		haystack := it.Title + " " + it.Category + " " + it.Keywords
		if sc, ok := FuzzyMatchScore(query, haystack); ok {
			scored = append(scored, scoredPaletteItem{item: it, score: sc, order: idx})
		}
	}
	slices.SortFunc(scored, func(a, b scoredPaletteItem) int {
		if n := cmp.Compare(b.score, a.score); n != 0 {
			return n
		}
		return cmp.Compare(a.order, b.order)
	})
	out := make([]PaletteItem, len(scored))
	for i, s := range scored {
		out[i] = s.item
	}
	return out
}

// handlePaletteKey traps raw tea.KeyMsg at Input Dispatch Stack Layer 1 so typing Cyrillic or Latin
// search characters never triggers single-key navigation shortcuts.
func (m *Model) handlePaletteKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.Type {
	case tea.KeyCtrlC:
		m.Quitting = true
		return m, tea.Quit
	case tea.KeyEsc:
		m.ShowPalette = false
		m.PaletteQuery = ""
		m.PaletteCursor = 0
		return m, nil
	case tea.KeyUp, tea.KeyCtrlP:
		if m.PaletteCursor > 0 {
			m.PaletteCursor--
		}
		return m, nil
	case tea.KeyDown, tea.KeyCtrlN:
		matches := m.FilterPaletteItems(m.PaletteQuery)
		if m.PaletteCursor+1 < len(matches) {
			m.PaletteCursor++
		}
		return m, nil
	case tea.KeyBackspace:
		runes := []rune(m.PaletteQuery)
		if len(runes) > 0 {
			m.PaletteQuery = string(runes[:len(runes)-1])
			m.PaletteCursor = 0
		}
		return m, nil
	case tea.KeyEnter:
		matches := m.FilterPaletteItems(m.PaletteQuery)
		m.ShowPalette = false
		m.PaletteQuery = ""
		if len(matches) == 0 {
			m.PaletteCursor = 0
			return m, nil
		}
		idx := minInt(maxInt(m.PaletteCursor, 0), len(matches)-1)
		chosen := matches[idx]
		m.PaletteCursor = 0
		if chosen.Preview != nil {
			prev := m.Engine.Preview(m.Lang, *chosen.Preview)
			if !prev.Valid {
				m.StatusMsg = prev.ErrorText
				return m, nil
			}
			return m, m.queuePreview(*chosen.Preview)
		}
		if chosen.Action != nil {
			chosen.Action(m)
		}
		return m, nil
	case tea.KeySpace:
		m.PaletteQuery += " "
		m.PaletteCursor = 0
		return m, nil
	case tea.KeyRunes:
		if len(msg.Runes) > 0 {
			m.PaletteQuery += string(msg.Runes)
			m.PaletteCursor = 0
		}
		return m, nil
	default:
		return m, nil
	}
}

func (m *Model) defaultSeedCapital() kernel.Amount {
	seedCap := kernel.Amount(1_000_000)
	if actor := m.Engine.State.Entities.Get(m.Engine.State.ActiveActorID); actor != nil {
		if pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, m.Engine.Components, modern.CompPerson); ok {
			if cityEnt := m.Engine.State.Entities.Get(pc.ResidenceCityID); cityEnt != nil {
				if ci, hasCi, _ := kernel.GetComponent[modern.CityComponent](cityEnt, m.Engine.Components, modern.CompCity); hasCi && ci.MedianFormalWage > 0 {
					cpi, redenom := 1.0, 1.0
					if cEnt := m.Engine.State.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
						if cc, hasCC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, m.Engine.Components, modern.CompCountry); hasCC {
							cpi = cc.CPIIndex
							redenom = m.Engine.State.RedenomFactor[cc.Currency]
						}
					}
					seedCap = modern.ScaledNominalAmount(ci.MedianFormalWage, cpi, redenom) * 2
				}
			}
		}
	}
	return seedCap
}

// RenderCommandPaletteModal renders the centered bilingual fuzzy Command Palette overlay.
func (m *Model) RenderCommandPaletteModal(width, height int) string {
	boxW := minInt(width-4, 94)
	if boxW < 64 {
		boxW = width - 2
	}
	innerW := maxInt(boxW-6, 24)
	maxRows := height - 11
	if maxRows < 5 {
		maxRows = 5
	}
	if maxRows > 14 {
		maxRows = 14
	}

	allItems := m.BuildPaletteItems()
	matches := m.FilterPaletteItems(m.PaletteQuery)
	if m.PaletteCursor >= len(matches) {
		m.PaletteCursor = maxInt(len(matches)-1, 0)
	}

	ruleChar := "─"
	if m.Theme.ASCII {
		ruleChar = "-"
	}
	counter := fmt.Sprintf("%d / %d", len(matches), len(allItems))
	header := joinLeftRight(m.Theme.PanelTitle.Render(m.tr("ui.palette.title")), m.Theme.Muted.Render(counter), innerW)

	var inputLine string
	if m.PaletteQuery == "" {
		inputLine = m.Theme.Badge.Render("> ") + m.Theme.Muted.Render(FitWidth(m.tr("ui.palette.placeholder"), innerW-2))
	} else {
		inputLine = m.Theme.Selected.Render(FitWidth("> "+m.PaletteQuery+"_", innerW))
	}

	lines := []string{
		header,
		inputLine,
		m.Theme.Rule.Render(strings.Repeat(ruleChar, innerW)),
	}

	if len(matches) == 0 {
		lines = append(lines, m.Theme.Muted.Render(FitWidth("  "+m.tr("ui.palette.empty"), innerW)))
	} else {
		start := 0
		if m.PaletteCursor >= maxRows {
			start = m.PaletteCursor - maxRows + 1
		}
		end := minInt(start+maxRows, len(matches))
		prevTag := m.tr("ui.palette.preview_tag")
		lockTag := pickLang(m.Lang == "ru", "[Locked]", "[Недоступно]")
		for i := start; i < end; i++ {
			it := matches[i]
			prefix := "  "
			if i == m.PaletteCursor {
				prefix = "> "
			}
			rightMeta := it.Shortcut
			isLocked := false
			if it.Preview != nil {
				if !m.Engine.Preview(m.Lang, *it.Preview).Valid {
					isLocked = true
					rightMeta = lockTag
				} else if it.Shortcut != "" {
					rightMeta = prevTag + " " + it.Shortcut
				} else {
					rightMeta = prevTag
				}
			}
			cat := it.Category
			if rLen := len([]rune(cat)); rLen < 6 {
				cat += strings.Repeat(" ", 6-rLen)
			}
			leftLabel := fmt.Sprintf("%s[%s] %s", prefix, cat, it.Title)
			row := joinLeftRight(leftLabel, rightMeta, innerW)
			row = FitWidth(row, innerW)
			switch {
			case isLocked:
				lines = append(lines, m.Theme.Locked.Render(row))
			case i == m.PaletteCursor:
				lines = append(lines, m.Theme.Selected.Render(row))
			case it.Preview != nil:
				lines = append(lines, m.Theme.Value.Render(row))
			default:
				lines = append(lines, m.Theme.Muted.Render(row))
			}
		}
	}

	lines = append(lines,
		m.Theme.Rule.Render(strings.Repeat(ruleChar, innerW)),
		m.Theme.Footer.Render(FitWidth(m.tr("ui.palette.footer"), innerW)),
	)

	modal := m.Theme.ModalBox.Width(boxW).Render(strings.Join(lines, "\n"))
	return ClampFrame(lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, modal), width, height)
}
