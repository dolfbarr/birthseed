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
			ID: "advance_turn", Category: pick("Turn", "Ход"),
			Title:    pick("Advance Turn (active cadence)", "Прокрутить ход (активный шаг)"),
			Keywords: "advance step turn next month quarter ход шаг вперёд",
			Shortcut: "[Space]",
			Action: func(mod *Model) {
				if len(mod.Engine.State.PendingInterrupts) > 0 {
					mod.ShowInterrupt = true
					mod.InterruptCursor = 0
					return
				}
				mod.AdvanceTurn()
			},
		},
		{
			ID: "tab_desk", Category: pick("Nav", "Нав"),
			Title:    pick("Go to Tab 1: Desk", "Вкладка 1: Пульт"),
			Keywords: "desk opportunities chronicle focus пульт хроника сделки",
			Shortcut: "[1]",
			Action:   func(mod *Model) { mod.ActiveTab = TabDesk },
		},
		{
			ID: "tab_markets", Category: pick("Nav", "Нав"),
			Title:    pick("Go to Tab 2: Markets & Bonds", "Вкладка 2: Рынки и облигации"),
			Keywords: "markets equities stocks bonds debt рынки акции облигации",
			Shortcut: "[2]",
			Action:   func(mod *Model) { mod.ActiveTab = TabMarkets },
		},
		{
			ID: "tab_career", Category: pick("Nav", "Нав"),
			Title:    pick("Go to Tab 3: Career & Lifestyle", "Вкладка 3: Карьера и образ жизни"),
			Keywords: "career jobs profile gear items карьера работа профиль",
			Shortcut: "[3]",
			Action:   func(mod *Model) { mod.ActiveTab = TabCareer },
		},
		{
			ID: "tab_business", Category: pick("Nav", "Нав"),
			Title:    pick("Go to Tab 4: Business Ventures", "Вкладка 4: Бизнес и предприятия"),
			Keywords: "business company venture levers gm бизнес компания предприятие",
			Shortcut: "[4]",
			Action:   func(mod *Model) { mod.ActiveTab = TabBusiness },
		},
		{
			ID: "tab_social", Category: pick("Nav", "Нав"),
			Title:    pick("Go to Tab 5: Social & Parallel Peers", "Вкладка 5: Связи и сверстники"),
			Keywords: "social family peers friends marry heir связи семья сверстники брак наследник",
			Shortcut: "[5]",
			Action:   func(mod *Model) { mod.ActiveTab = TabSocial },
		},
		{
			ID: "tab_world", Category: pick("Nav", "Нав"),
			Title:    pick("Go to Tab 6: World & Timelines", "Вкладка 6: Мир и таймлайны"),
			Keywords: "world macro cities relocate timeline мир макро города таймлайн",
			Shortcut: "[6]",
			Action:   func(mod *Model) { mod.ActiveTab = TabWorld },
		},
		{
			ID: "toggle_drawer", Category: pick("UI", "Вид"),
			Title:    pick("Toggle Cross-Tab Inspect Drawer", "Открыть / закрыть Инспектор"),
			Keywords: "inspect drawer modifiers provenance инспектор модификаторы",
			Shortcut: "[i]",
			Action:   func(mod *Model) { mod.ShowDrawer = !mod.ShowDrawer },
		},
		{
			ID: "cycle_cadence", Category: pick("Turn", "Ход"),
			Title:    pick("Cycle Turn Cadence (1m / 3m / 12m)", "Сменить шаг хода (1m / 3m / 12m)"),
			Keywords: "cadence speed monthly quarterly yearly шаг темп квартал год",
			Shortcut: "[C]",
			Action:   func(mod *Model) { mod.cycleCadence() },
		},
		{
			ID: "cycle_focus", Category: pick("Turn", "Ход"),
			Title:    pick("Cycle Standing Quarterly Focus", "Сменить фокус квартала"),
			Keywords: "focus grind upskill network scout recover фокус обучение сделки",
			Shortcut: "[F]",
			Action:   func(mod *Model) { mod.cycleFocus() },
		},
		{
			ID: "fork_timeline", Category: pick("Time", "Ветка"),
			Title:    pick("Fork Branching Timeline Here", "Создать форк таймлайна"),
			Keywords: "fork branch timeline savepoint форк ветка таймлайн",
			Shortcut: "[K]",
			Action:   func(mod *Model) { mod.ForkTimeline() },
		},
		{
			ID: "diff_timelines", Category: pick("Time", "Ветка"),
			Title:    pick("Open 2-Branch Visual Timeline Diff", "Сравнить 2 ветки таймлайна"),
			Keywords: "diff compare branch lca common tick сравнить ветки дифф",
			Shortcut: "[D]",
			Action:   func(mod *Model) { mod.OpenTimelineDiff() },
		},
		{
			ID: "life_review", Category: pick("Time", "Ветка"),
			Title:    pick("Open Life Review & Markdown Dossier", "Открыть Итоги жизни (Markdown)"),
			Keywords: "life review dossier markdown export итоги жизни досье экспорт",
			Shortcut: "[E]",
			Action: func(mod *Model) {
				mod.ShowLifeReview = true
				mod.LifeReviewScroll = 0
			},
		},
		{
			ID: "toggle_lang", Category: pick("UI", "Вид"),
			Title:    pick("Switch Display Language (EN <-> RU)", "Переключить язык (RU <-> EN)"),
			Keywords: "language locale english russian язык локаль русский английский",
			Shortcut: "[L]",
			Action:   func(mod *Model) { mod.ToggleLang() },
		},
		{
			ID: "open_help", Category: pick("UI", "Вид"),
			Title:    pick("Open Controls & Simulation Help", "Открыть справку и управление"),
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
	allPeople := append(append([]sim.SocialContactRow(nil), soc.Contacts...), soc.Peers...)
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
		rawSwitch, _ := sim.MarshalPayload(sim.SwitchActorPayload{TargetPersonID: p.PersonID})
		envSwitch := kernel.CommandEnvelope{Type: sim.CmdSwitchActor, Payload: rawSwitch}
		items = append(items, PaletteItem{
			ID: "switch_actor", Category: pick("Social", "Связи"),
			Title:    fmt.Sprintf("%s: %s", pick("Switch Active Character", "Переключить персонажа"), p.Name),
			Keywords: "switch actor character peer dynasty переключить персонаж сверстник",
			Shortcut: "[W]",
			Preview:  &envSwitch,
		})
	}

	world := m.Engine.QueryWorld(m.Lang)
	if len(world.Cities) > 0 {
		idx := minInt(maxInt(m.CityCursor, 0), len(world.Cities)-1)
		ci := world.Cities[idx]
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
		Title:    pick("Search 1,080 Global SimLOD Cities (180 Countries)", "Поиск 1 080 городов мира SimLOD (180 стран)"),
		Keywords: "global earth simlod 1080 180 city promote search мир планета поиск город",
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
	seedCap := kernel.Amount(3_000_000)
	if actor := m.Engine.State.Entities.Get(m.Engine.State.ActiveActorID); actor != nil {
		if pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, m.Engine.Components, modern.CompPerson); ok {
			if cityEnt := m.Engine.State.Entities.Get(pc.ResidenceCityID); cityEnt != nil {
				if ci, hasCi, _ := kernel.GetComponent[modern.CityComponent](cityEnt, m.Engine.Components, modern.CompCity); hasCi && ci.MedianFormalWage > 0 {
					seedCap = ci.MedianFormalWage * 6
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
		for i := start; i < end; i++ {
			it := matches[i]
			prefix := "  "
			if i == m.PaletteCursor {
				prefix = "> "
			}
			rightMeta := it.Shortcut
			if it.Preview != nil {
				if it.Shortcut != "" {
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
			if i == m.PaletteCursor {
				lines = append(lines, m.Theme.Selected.Render(row))
			} else if it.Preview != nil {
				lines = append(lines, m.Theme.Value.Render(row))
			} else {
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
