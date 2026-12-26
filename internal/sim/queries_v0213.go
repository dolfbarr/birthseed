package sim

import (
	"fmt"
	"math"
	"slices"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

// BucketGoalViewRow describes one canonical Bucket-List aspiration and live character progress.
type BucketGoalViewRow struct {
	GoalID        string
	Category      string
	CategoryText  string
	Title         string
	Description   string
	Selected      bool
	Completed     bool
	Current       int
	Target        int
	ProgressPct   int
	ProgressText  string
	SelectedTick  kernel.Tick
	CompletedTick kernel.Tick
}

// BucketListView is the localized snapshot of all 16 aspirations and active 3-5 player selections.
type BucketListView struct {
	Goals             []BucketGoalViewRow
	SelectedCount     int
	CompletedCount    int
	MinSelection      int
	MaxSelection      int
	FulfillmentRating string
	FulfillmentText   string
	SummaryText       string
}

// CivilCaseRow describes an active non-criminal civil lawsuit currently on the court docket.
type CivilCaseRow struct {
	CaseID          string
	Kind            string
	KindText        string
	Role            string
	RoleText        string
	CountryISO3     string
	ClaimText       string
	SettlementText  string
	RetainedCounsel bool
	CounselText     string
	MonthsRemaining int
	WinOddsPct      int
}

// CivilHistoryRow describes a resolved non-criminal civil suit.
type CivilHistoryRow struct {
	CaseID       string
	Kind         string
	KindText     string
	Role         string
	RoleText     string
	Outcome      string
	OutcomeText  string
	NetDeltaText string
	DateText     string
}

// CivilFileOption describes one plaintiff lawsuit cause fileable via CmdFileCivilLawsuit.
type CivilFileOption struct {
	Kind                  string
	KindText              string
	Eligible              bool
	ReasonText            string
	ClaimText             string
	FilingCostProSeText   string
	FilingCostCounselText string
	WinOddsProSePct       int
	WinOddsCounselPct     int
	CooldownMonths        int
}

// CivilLegalView exposes the active character's non-criminal civil litigation docket, history,
// judgment payment obligations, and eligible plaintiff filings.
type CivilLegalView struct {
	ActiveCases         []CivilCaseRow
	History             []CivilHistoryRow
	FileOptions         []CivilFileOption
	RetainerActive      bool
	DocketFull          bool
	MaxActiveCases      int
	ActiveJudgments     int
	MonthlyJudgmentText string
}

// QueryBucketList evaluates all 16 Bucket-List aspirations against live character state.
func (e *Engine) QueryBucketList(lang string) BucketListView {
	ru := lang == "ru"
	v := BucketListView{
		MinSelection:      modern.BucketListMinSelection,
		MaxSelection:      modern.BucketListMaxSelection,
		FulfillmentRating: "unfulfilled",
		FulfillmentText:   e.RenderTextRef(lang, kernel.NewTextRef("modern.bucket.rating.unfulfilled", nil)),
	}
	if e == nil || e.State == nil || e.State.ActiveActorID == 0 {
		return v
	}
	ws := e.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil {
		return v
	}
	pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	if !hasPC {
		return v
	}

	selMap := make(map[string]modern.BucketGoalRecord, len(pc.BucketList))
	for _, rec := range pc.BucketList {
		selMap[rec.GoalID] = rec
	}

	catalog := modern.BucketGoalCatalog()
	v.Goals = make([]BucketGoalViewRow, 0, len(catalog))
	for _, def := range catalog {
		rec, selected := selMap[def.ID]
		done, cur, target := modern.EvaluateBucketGoalProgress(ws, e.Components, actor.ID, def.ID)
		completed := rec.Completed
		if selected && completed {
			done = true
			cur = target
		} else if !selected && done {
			cur = target
		}

		var progText string
		if def.IsMoneyUSDK {
			curDisp := kernel.Amount(cur) * 100_000
			tgtDisp := kernel.Amount(target) * 100_000
			// PT-44: Bucket list targets ($1M, $25K) are fixed real-USD benchmarks; convert via spot FX
			// without double-deflating by Real2026 CPI.
			progText = fmt.Sprintf("%s / %s",
				e.FormatNominalMoney(curDisp, kernel.ReserveCurrency),
				e.FormatNominalMoney(tgtDisp, kernel.ReserveCurrency),
			)
		} else {
			progText = fmt.Sprintf("%d/%d", cur, target)
		}
		isDone := completed || (!selected && done && rec.CompletedTick > 0)
		pct := 0
		if isDone || done {
			pct = 100
		} else if target > 0 && cur > 0 {
			pct = int(math.Round(float64(cur) * 100.0 / float64(target)))
			if pct > 100 {
				pct = 100
			}
		}

		v.Goals = append(v.Goals, BucketGoalViewRow{
			GoalID:        def.ID,
			Category:      def.Category,
			CategoryText:  e.RenderTextRef(lang, kernel.NewTextRef("modern.bucket.cat."+def.Category, nil)),
			Title:         e.RenderTextRef(lang, kernel.NewTextRef("modern.bucket.goal."+def.ID, nil)),
			Description:   e.RenderTextRef(lang, kernel.NewTextRef("modern.bucket.goal_desc."+def.ID, nil)),
			Selected:      selected,
			Completed:     isDone,
			Current:       cur,
			Target:        target,
			ProgressPct:   pct,
			ProgressText:  progText,
			SelectedTick:  rec.SelectedTick,
			CompletedTick: rec.CompletedTick,
		})
	}

	comp, sel := modern.CountBucketProgress(pc.BucketList)
	v.SelectedCount = sel
	v.CompletedCount = comp
	rating := modern.BucketFulfillmentRating(comp, sel)
	v.FulfillmentRating = rating
	v.FulfillmentText = e.RenderTextRef(lang, kernel.NewTextRef("modern.bucket.rating."+rating, nil))
	if ru {
		v.SummaryText = fmt.Sprintf("%d/%d целей выполнено · %s", comp, sel, v.FulfillmentText)
	} else {
		v.SummaryText = fmt.Sprintf("%d/%d goals completed · %s", comp, sel, v.FulfillmentText)
	}
	return v
}

// QueryCivilLegal returns active civil cases, resolved civil verdicts, and eligible plaintiff causes.
func (e *Engine) QueryCivilLegal(lang string) CivilLegalView {
	ru := lang == "ru"
	v := CivilLegalView{
		MaxActiveCases: modern.MaxActiveCivilCases,
	}
	if e == nil || e.State == nil || e.State.ActiveActorID == 0 {
		return v
	}
	ws := e.State
	actor, pc, _, cc, err := e.activeActorContext(ws)
	if err != nil {
		return v
	}
	retainerActive := pc.TaxRetainerActive || actorHasTaxRetainerItem(ws, e.Components, actor.ID)
	v.RetainerActive = retainerActive
	v.DocketFull = len(pc.ActiveCivilCases) >= modern.MaxActiveCivilCases

	var monthlyJudgLocal kernel.Amount
	if ws.Contracts != nil {
		for _, c := range ws.Contracts.ActiveOutflows() {
			if c.Payer == actor.ID && c.Kind == "civil_judgment" {
				v.ActiveJudgments++
				monthlyJudgLocal += c.Amount
			}
		}
	}
	if monthlyJudgLocal > 0 && cc.Currency != "" {
		v.MonthlyJudgmentText = e.FormatDisplayMoney(monthlyJudgLocal, cc.Currency)
	}

	for _, c := range pc.ActiveCivilCases {
		rem := int(c.ResolveTick - ws.Clock.Tick)
		if rem < 1 {
			rem = 1
		}
		claimLoc := civilUSDToLocal(ws, e.Components, c.ClaimUSD, cc.Currency)
		settleUSD := c.SettlementUSD
		if settleUSD <= 0 {
			settleUSD = modern.CivilLawsuitSettlementUSD(c.ClaimUSD)
		}
		settleLoc := civilUSDToLocal(ws, e.Components, settleUSD, cc.Currency)
		counselTxt := "Pro Se"
		if ru {
			counselTxt = "Самостоятельно"
		}
		if c.RetainedCounsel {
			counselTxt = "Retained Counsel"
			if ru {
				counselTxt = "С адвокатом"
			}
		}
		v.ActiveCases = append(v.ActiveCases, CivilCaseRow{
			CaseID:          c.CaseID,
			Kind:            c.Kind,
			KindText:        e.RenderTextRef(lang, kernel.NewTextRef("modern.civil.kind."+c.Kind, nil)),
			Role:            c.Role,
			RoleText:        e.RenderTextRef(lang, kernel.NewTextRef("modern.civil.role."+c.Role, nil)),
			CountryISO3:     c.CountryISO3,
			ClaimText:       e.FormatDisplayMoney(claimLoc, cc.Currency),
			SettlementText:  e.FormatDisplayMoney(settleLoc, cc.Currency),
			RetainedCounsel: c.RetainedCounsel,
			CounselText:     counselTxt,
			MonthsRemaining: rem,
			WinOddsPct:      int(math.Round(c.WinOdds * 100)),
		})
	}

	// Render recent resolved civil verdicts newest-first.
	hist := slices.Clone(pc.CivilHistory)
	for i := len(hist) - 1; i >= 0; i-- {
		h := hist[i]
		netSign := "+"
		absUSD := h.NetDeltaUSD
		if absUSD < 0 {
			netSign = "-"
			absUSD = -absUSD
		}
		netText := e.FormatDisplayMoney(0, cc.Currency)
		if absUSD > 0 {
			absLoc := civilUSDToLocal(ws, e.Components, absUSD, cc.Currency)
			netText = netSign + e.FormatDisplayMoney(absLoc, cc.Currency)
		}
		v.History = append(v.History, CivilHistoryRow{
			CaseID:       h.CaseID,
			Kind:         h.Kind,
			KindText:     e.RenderTextRef(lang, kernel.NewTextRef("modern.civil.kind."+h.Kind, nil)),
			Role:         h.Role,
			RoleText:     e.RenderTextRef(lang, kernel.NewTextRef("modern.civil.role."+h.Role, nil)),
			Outcome:      h.Outcome,
			OutcomeText:  e.RenderTextRef(lang, kernel.NewTextRef("modern.civil.outcome."+h.Outcome, nil)),
			NetDeltaText: netText,
			DateText:     ws.Clock.FormatLang(h.ResolvedTick, lang),
		})
	}

	var monthlyIncUSD kernel.Amount
	if car, okC, _ := kernel.GetComponent[modern.CareerComponent](actor, e.Components, modern.CompCareer); okC && car.EmployerID != 0 {
		monthlyIncUSD = modern.ConvertCurrencyFX(ws, car.MonthlySalary, car.Currency, kernel.ReserveCurrency)
	}
	rep := actor.BaseStats["core:stat:reputation"]
	plaintiffKinds := []string{
		modern.CivilKindWrongfulTerm,
		modern.CivilKindLandlordTenant,
		modern.CivilKindIPPatent,
		modern.CivilKindDefamationNDA,
	}
	for _, kind := range plaintiffKinds {
		elig := evaluateCivilPlaintiffEligibility(ws, e.Components, actor, pc, kind)
		cdMonths := 0
		if pc.CivilCooldowns != nil && pc.CivilCooldowns[kind] > ws.Clock.Tick {
			cdMonths = int(pc.CivilCooldowns[kind] - ws.Clock.Tick)
		}
		reasonTxt := elig.ReasonEN
		if ru {
			reasonTxt = elig.ReasonRU
		}
		if pc.AgeYears < 18 {
			elig.Eligible = false
			reasonTxt = "Available from age 18"
			if ru {
				reasonTxt = "Доступно с 18 лет"
			}
		} else if pc.LegalStatus == modern.LegalStatusIncarcerated {
			elig.Eligible = false
			reasonTxt = "Unavailable while incarcerated"
			if ru {
				reasonTxt = "Недоступно в заключении"
			}
		} else if cdMonths > 0 {
			elig.Eligible = false
			if ru {
				reasonTxt = fmt.Sprintf("Пауза ещё %d мес.", cdMonths)
			} else {
				reasonTxt = fmt.Sprintf("Cooldown %d months", cdMonths)
			}
		} else if v.DocketFull && elig.Eligible {
			elig.Eligible = false
			reasonTxt = fmt.Sprintf("Docket full (%d/%d active)", len(pc.ActiveCivilCases), modern.MaxActiveCivilCases)
			if ru {
				reasonTxt = fmt.Sprintf("Максимум активных исков (%d/%d)", len(pc.ActiveCivilCases), modern.MaxActiveCivilCases)
			}
		}

		claimUSD := modern.CivilLawsuitBaseClaimUSD(kind, cc.GDPPerCapitaUSD, monthlyIncUSD)
		claimLoc := civilUSDToLocal(ws, e.Components, claimUSD, cc.Currency)
		proSeUSD := civilPlaintiffFilingCostUSD(kind, claimUSD, retainerActive, false)
		counselUSD := civilPlaintiffFilingCostUSD(kind, claimUSD, retainerActive, true)
		proSeLoc := civilUSDToLocal(ws, e.Components, proSeUSD, cc.Currency)
		counselLoc := civilUSDToLocal(ws, e.Components, counselUSD, cc.Currency)

		oddsProSe := modern.ComputeCivilWinOdds(kind, modern.CivilRolePlaintiff, cc.LayoffEPLMult, pc.LegalDefenseTier, retainerActive, false, rep)
		oddsCounsel := modern.ComputeCivilWinOdds(kind, modern.CivilRolePlaintiff, cc.LayoffEPLMult, pc.LegalDefenseTier, retainerActive, true, rep)

		v.FileOptions = append(v.FileOptions, CivilFileOption{
			Kind:                  kind,
			KindText:              e.RenderTextRef(lang, kernel.NewTextRef("modern.civil.kind."+kind, nil)),
			Eligible:              elig.Eligible,
			ReasonText:            reasonTxt,
			ClaimText:             e.FormatDisplayMoney(claimLoc, cc.Currency),
			FilingCostProSeText:   e.FormatDisplayMoney(proSeLoc, cc.Currency),
			FilingCostCounselText: e.FormatDisplayMoney(counselLoc, cc.Currency),
			WinOddsProSePct:       int(math.Round(oddsProSe * 100)),
			WinOddsCounselPct:     int(math.Round(oddsCounsel * 100)),
			CooldownMonths:        cdMonths,
		})
	}
	return v
}
