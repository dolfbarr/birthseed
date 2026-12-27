package tui

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/tui/kit"
)

type previewOptAction struct {
	key    string
	label  string
	onPick func(*Model)
}

func (m *Model) scaledUSDToLocal(usd2026 kernel.Amount) kernel.Amount {
	if usd2026 <= 0 {
		return 0
	}
	c := m.client()
	if c == nil {
		return usd2026
	}
	hud := m.cachedHUD()
	return c.ScaleUSD2026ToLocal(usd2026, hud.CashCurrency)
}

func (m *Model) hasLivingPartner() bool {
	c := m.client()
	if c == nil {
		return false
	}
	return c.QueryPartnerRelocatePreview(m.Lang, 0, "").HasLivingPartner
}

func (m *Model) previewPartnerRelocateOdds(targetCityID kernel.EntityID, globalCityID string) (float64, bool) {
	c := m.client()
	if c == nil {
		return 0, false
	}
	res := c.QueryPartnerRelocatePreview(m.Lang, targetCityID, globalCityID)
	return res.RelocateOdds, res.HasLivingPartner
}

// buildPreviewOptions returns interactive payload-editing actions available inside ActionPreviewModal.
func (m *Model) buildPreviewOptions() (banner string, opts []previewOptAction) {
	if m.PendingCmd == nil || m.client() == nil {
		return "", nil
	}
	ru := m.Lang == "ru"
	updatePayload := func(v any) {
		if raw, err := sim.MarshalPayload(v); err == nil {
			m.PendingCmd.Payload = raw
			prev := m.client().Preview(m.Lang, *m.PendingCmd)
			m.ActivePreview = &prev
		}
	}
	switchCmd := func(cmdType string, v any) {
		if raw, err := sim.MarshalPayload(v); err == nil {
			m.PendingCmd.Type = cmdType
			m.PendingCmd.Payload = raw
			prev := m.client().Preview(m.Lang, *m.PendingCmd)
			m.ActivePreview = &prev
		}
	}
	cyclePartnerPlan := func(cur string) string {
		order := []string{"", "move_together", "long_distance", "split_up"}
		return cycleOptionIndex(order, cur, 1)
	}
	partnerPlanLabel := func(plan string) string {
		switch plan {
		case "move_together":
			return kit.PickLang(ru, "Move Together", "Переехать вместе")
		case "long_distance":
			return kit.PickLang(ru, "Long Distance (LDR)", "Отношения на расстоянии")
		case "split_up":
			return kit.PickLang(ru, "Split Up", "Расстаться")
		default:
			return kit.PickLang(ru, "Auto", "Авто")
		}
	}

	buildPartnerRelocateOpt := func(targetCityID kernel.EntityID, globalCityID, currentPlan string, apply func(nextPlan string)) (string, previewOptAction) {
		odds, hasOdds := m.previewPartnerRelocateOdds(targetCityID, globalCityID)
		oddsTxt := ""
		if hasOdds {
			oddsTxt = fmt.Sprintf(" (%.0f%%)", odds*100)
		}
		b := fmt.Sprintf("%s: %s%s", kit.PickLang(ru, "Partner Plan", "План для пары"), partnerPlanLabel(currentPlan), oddsTxt)
		act := previewOptAction{
			key:   "p",
			label: kit.PickLang(ru, "[P: Cycle Partner Plan]", "[P: Сменить план пары]"),
			onPick: func(*Model) {
				apply(cyclePartnerPlan(currentPlan))
			},
		}
		return b, act
	}

	switch m.PendingCmd.Type {
	case sim.CmdRelocate:
		var p sim.RelocatePayload
		if json.Unmarshal(m.PendingCmd.Payload, &p) == nil && m.hasLivingPartner() {
			var act previewOptAction
			banner, act = buildPartnerRelocateOpt(p.TargetCityID, "", p.PartnerPlan, func(next string) {
				p.PartnerPlan = next
				updatePayload(p)
			})
			opts = append(opts, act)
		}

	case sim.CmdPromoteAndRelocate:
		var p sim.PromoteAndRelocatePayload
		if json.Unmarshal(m.PendingCmd.Payload, &p) == nil && m.hasLivingPartner() {
			var act previewOptAction
			banner, act = buildPartnerRelocateOpt(0, p.GlobalCityID, p.PartnerPlan, func(next string) {
				p.PartnerPlan = next
				updatePayload(p)
			})
			opts = append(opts, act)
		}

	case sim.CmdAdoptPet:
		var p sim.AdoptPetPayload
		if json.Unmarshal(m.PendingCmd.Payload, &p) == nil {
			orig := p.Origin
			if orig == "" {
				orig = "shelter"
			}
			origLbl := kit.PickLang(ru, "Shelter Adoption", "Приют")
			if orig == "breeder" {
				origLbl = kit.PickLang(ru, "Registered Breeder", "Питомник")
			}
			banner = fmt.Sprintf("%s: %s", kit.PickLang(ru, "Origin", "Источник"), origLbl)
			opts = append(opts, previewOptAction{
				key:   "o",
				label: kit.PickLang(ru, "[O: Shelter / Breeder]", "[O: Приют / Питомник]"),
				onPick: func(*Model) {
					if p.Origin == "breeder" {
						p.Origin = "shelter"
					} else {
						p.Origin = "breeder"
					}
					updatePayload(p)
				},
			})
		}

	case sim.CmdTrainPet:
		var p sim.TrainPetPayload
		if json.Unmarshal(m.PendingCmd.Payload, &p) == nil {
			cur := p.Mode
			if cur == "" {
				cur = "obedience"
			}
			banner = fmt.Sprintf("%s: %s", kit.PickLang(ru, "Training Mode", "Режим тренировки"), petTrainModeLabel(cur, ru))
			opts = append(opts,
				previewOptAction{
					key: "1", label: "[1: " + petTrainModeLabel("obedience", ru) + "]",
					onPick: func(*Model) { p.Mode = "obedience"; updatePayload(p) },
				},
				previewOptAction{
					key: "2", label: "[2: " + petTrainModeLabel("therapy_cert", ru) + "]",
					onPick: func(*Model) { p.Mode = "therapy_cert"; updatePayload(p) },
				},
				previewOptAction{
					key: "3", label: "[3: " + petTrainModeLabel("enter_show", ru) + "]",
					onPick: func(*Model) { p.Mode = "enter_show"; updatePayload(p) },
				},
			)
		}

	case sim.CmdStartSabbatical:
		var p sim.SabbaticalPayload
		if json.Unmarshal(m.PendingCmd.Payload, &p) == nil {
			if p.Months <= 0 {
				p.Months = 3
			}
			locLbl := kit.PickLang(ru, "At Home", "Дома")
			if p.Abroad {
				locLbl = kit.PickLang(ru, "Abroad", "За рубежом")
			}
			banner = fmt.Sprintf("%s: %s · %s",
				kit.PickLang(ru, "Sabbatical", "Творческий отпуск"),
				sim.FormatHumanDuration(p.Months, m.Lang), locLbl)
			opts = append(opts,
				previewOptAction{
					key: "o", label: kit.PickLang(ru, "[O: 3m/6m/12m]", "[O: 3м/6м/12м]"),
					onPick: func(*Model) {
						p.Months = cycleIntOptionIndex([]int{3, 6, 12}, p.Months, 1)
						updatePayload(p)
					},
				},
				previewOptAction{
					key: "p", label: kit.PickLang(ru, "[P: Home/Abroad]", "[P: Дома/За границей]"),
					onPick: func(*Model) {
						p.Abroad = !p.Abroad
						updatePayload(p)
					},
				},
			)
		}

	case sim.CmdRehabProgram:
		var p sim.RehabProgramPayload
		if json.Unmarshal(m.PendingCmd.Payload, &p) == nil {
			if p.Mode == "" {
				p.Mode = "outpatient"
			}
			modeLbl := kit.PickLang(ru, "Outpatient", "Амбулаторно")
			if p.Mode == "inpatient" {
				modeLbl = kit.PickLang(ru, "Inpatient", "Стационар")
			}
			banner = fmt.Sprintf("%s: %s", kit.PickLang(ru, "Rehab Mode", "Формат реабилитации"), modeLbl)
			opts = append(opts, previewOptAction{
				key: "o", label: kit.PickLang(ru, "[O: Outpatient / Inpatient]", "[O: Амбул. / Стационар]"),
				onPick: func(*Model) {
					if p.Mode == "inpatient" {
						p.Mode = "outpatient"
					} else {
						p.Mode = "inpatient"
					}
					updatePayload(p)
				},
			})
		}

	case sim.CmdPrepayLoan:
		var p sim.PrepayLoanPayload
		if json.Unmarshal(m.PendingCmd.Payload, &p) == nil {
			rem := p.Amount
			loans := m.client().QueryLoans(m.Lang)
			hud := m.cachedHUD()
			for _, ln := range loans {
				if ln.LoanID == p.LoanID {
					rem = ln.RemainingPrincipal
					break
				}
			}
			banner = fmt.Sprintf("%s: %s", kit.PickLang(ru, "Prepay Amount", "Сумма досроч. погашения"), m.formatMoney(p.Amount, hud.CashCurrency))
			for idx, pct := range []int64{10, 25, 50, 100} {
				pctCopy := pct
				opts = append(opts, previewOptAction{
					key: fmt.Sprintf("%d", idx+1), label: fmt.Sprintf("[%d: %d%%]", idx+1, pct),
					onPick: func(*Model) {
						amt := (rem * kernel.Amount(pctCopy)) / 100
						if amt < 10_000 && rem > 0 {
							amt = rem
						}
						p.Amount = amt
						updatePayload(p)
					},
				})
			}
		}

	case sim.CmdWithdrawRetirement:
		var p sim.WithdrawRetirementPayload
		if json.Unmarshal(m.PendingCmd.Payload, &p) == nil {
			rv := m.client().QueryRetirement(m.Lang)
			bal := p.Amount
			ccy := m.cachedHUD().CashCurrency
			for _, a := range rv.Accounts {
				if a.CountryISO3 == p.CountryISO3 {
					bal = a.Balance
					if a.Currency != "" {
						ccy = a.Currency
					}
					break
				}
			}
			banner = fmt.Sprintf("%s: %s", kit.PickLang(ru, "Withdraw", "Снятие"), m.formatMoney(p.Amount, ccy))
			for idx, pct := range []int64{10, 25, 50, 100} {
				pctCopy := pct
				opts = append(opts, previewOptAction{
					key: fmt.Sprintf("%d", idx+1), label: fmt.Sprintf("[%d: %d%%]", idx+1, pct),
					onPick: func(*Model) {
						amt := (bal * kernel.Amount(pctCopy)) / 100
						if amt <= 0 {
							amt = bal
						}
						p.Amount = amt
						updatePayload(p)
					},
				})
			}
		}

	case sim.CmdOffshoreTransfer:
		var p sim.OffshoreTransferPayload
		if json.Unmarshal(m.PendingCmd.Payload, &p) == nil {
			banner = fmt.Sprintf("%s: %s · %s",
				kit.PickLang(ru, "Offshore", "Офшор"), p.Jurisdiction, m.formatMoney(p.AmountUSD, kernel.ReserveCurrency))
			jurs := []string{"CHE", "SGP", "CYM"}
			amts := []kernel.Amount{1_000_000, 2_500_000, 10_000_000, 50_000_000}
			opts = append(opts,
				previewOptAction{
					key: "o", label: "[O: CHE/SGP/CYM]",
					onPick: func(*Model) {
						p.Jurisdiction = cycleOptionIndex(jurs, p.Jurisdiction, 1)
						updatePayload(p)
					},
				},
				previewOptAction{
					key: "p", label: kit.PickLang(ru, "[P: Cycle Amount]", "[P: Сумма]"),
					onPick: func(*Model) {
						cur := 0
						for i, a := range amts {
							if p.AmountUSD <= a {
								cur = i
								break
							}
						}
						p.AmountUSD = amts[(cur+1)%len(amts)]
						updatePayload(p)
					},
				},
			)
		}

	case sim.CmdDonateCharity:
		var p sim.DonateCharityPayload
		if json.Unmarshal(m.PendingCmd.Payload, &p) == nil {
			ov := m.client().QueryEstateOverview(m.Lang)
			hud := m.cachedHUD()
			base := max(ov.SuggestedDonationLocal, 10_000)
			banner = fmt.Sprintf("%s: %s", kit.PickLang(ru, "Donation", "Пожертвование"), m.formatMoney(p.Amount, hud.CashCurrency))
			opts = buildScaleTierOpts(base, hud.CashLocal, func(amt kernel.Amount) { p.Amount = amt; updatePayload(p) })
		}

	case sim.CmdCreateFoundation:
		var p sim.CreateFoundationPayload
		if json.Unmarshal(m.PendingCmd.Payload, &p) == nil {
			ov := m.client().QueryEstateOverview(m.Lang)
			hud := m.cachedHUD()
			base := max(ov.FoundationMinLocal, 10_000)
			if ov.FoundationActive {
				base = max(ov.SuggestedDonationLocal, 10_000)
			}
			banner = fmt.Sprintf("%s: %s", kit.PickLang(ru, "Foundation Grant", "Взнос в фонд"), m.formatMoney(p.Amount, hud.CashCurrency))
			opts = buildScaleTierOpts(base, hud.CashLocal, func(amt kernel.Amount) { p.Amount = amt; updatePayload(p) })
		}

	case sim.CmdCreateChildTrust:
		var p sim.CreateChildTrustPayload
		if json.Unmarshal(m.PendingCmd.Payload, &p) == nil {
			ov := m.client().QueryEstateOverview(m.Lang)
			hud := m.cachedHUD()
			base := max(ov.ChildTrustMinLocal, 10_000)
			banner = fmt.Sprintf("%s: %s", kit.PickLang(ru, "Child Trust", "Траст ребёнка"), m.formatMoney(p.Amount, hud.CashCurrency))
			opts = buildScaleTierOpts(base, hud.CashLocal, func(amt kernel.Amount) { p.Amount = amt; updatePayload(p) })
		}

	case sim.CmdInvestAngel:
		var p sim.InvestAngelPayload
		if json.Unmarshal(m.PendingCmd.Payload, &p) == nil {
			minTicket := offerMinAmount(m.cachedMarkets().AngelOffers, 1_000_000, func(a sim.AngelOfferDTO) (bool, kernel.Amount) {
				return a.Slot == p.OfferSlot, a.MinTicketUSD
			})
			banner, opts = m.buildOfferScalePreview(ru, "Angel Ticket", "Чек ангела", p.TicketUSD, minTicket, func(amt kernel.Amount) { p.TicketUSD = amt; updatePayload(p) })
		}

	case sim.CmdCommitLPFund:
		var p sim.CommitLPFundPayload
		if json.Unmarshal(m.PendingCmd.Payload, &p) == nil {
			minCommit := offerMinAmount(m.cachedMarkets().LPOffers, 5_000_000, func(lp sim.LPFundOfferDTO) (bool, kernel.Amount) {
				return lp.Slot == p.OfferSlot, lp.MinCommitUSD
			})
			banner, opts = m.buildOfferScalePreview(ru, "Fund Commitment", "Взнос в фонд", p.CommitmentUSD, minCommit, func(amt kernel.Amount) { p.CommitmentUSD = amt; updatePayload(p) })
		}

	case sim.CmdRecruitCofounder:
		var p sim.RecruitCofounderPayload
		if json.Unmarshal(m.PendingCmd.Payload, &p) == nil {
			cands := m.client().QueryEligibleCofounders(m.Lang, p.BusinessID)
			cName := fmt.Sprintf("#%d", p.PersonID)
			for _, c := range cands {
				if c.PersonID == p.PersonID {
					cName = c.Name
					break
				}
			}
			banner = fmt.Sprintf("%s: %s · %.0f%%", kit.PickLang(ru, "Co-Founder", "Сооснователь"), cName, float64(p.EquityBps)/100.0)
			if len(cands) > 1 {
				opts = append(opts, previewOptAction{
					key: "o", label: kit.PickLang(ru, "[O: Next Candidate]", "[O: Другой кандидат]"),
					onPick: func(*Model) {
						idx := 0
						for i, c := range cands {
							if c.PersonID == p.PersonID {
								idx = (i + 1) % len(cands)
								break
							}
						}
						p.PersonID = cands[idx].PersonID
						updatePayload(p)
					},
				})
			}
			opts = append(opts, previewOptAction{
				key: "p", label: kit.PickLang(ru, "[P: Equity 10-35%]", "[P: Доля 10-35%]"),
				onPick: func(*Model) {
					bps := []int64{1000, 1500, 2000, 2500, 3500}
					cur := p.EquityBps
					next := bps[0]
					for i, v := range bps {
						if v == cur {
							next = bps[(i+1)%len(bps)]
							break
						}
					}
					p.EquityBps = next
					updatePayload(p)
				},
			})
		}

	case sim.CmdAcquireFirm:
		var p sim.AcquireFirmPayload
		if json.Unmarshal(m.PendingCmd.Payload, &p) == nil {
			targets := m.client().QueryAcquirableFirms(m.Lang, p.BuyerBusinessID)
			tName := fmt.Sprintf("#%d", p.TargetFirmID)
			for _, t := range targets {
				if t.FirmID == p.TargetFirmID {
					tName = t.Name
					break
				}
			}
			banner = fmt.Sprintf("%s: %s · %s %d%%", kit.PickLang(ru, "Target", "Цель"), tName, kit.PickLang(ru, "Debt", "Плечо"), p.LeveragePct)
			if len(targets) > 1 {
				opts = append(opts, previewOptAction{
					key: "o", label: kit.PickLang(ru, "[O: Next Target]", "[O: Другая цель]"),
					onPick: func(*Model) {
						idx := 0
						for i, t := range targets {
							if t.FirmID == p.TargetFirmID {
								idx = (i + 1) % len(targets)
								break
							}
						}
						p.TargetFirmID = targets[idx].FirmID
						updatePayload(p)
					},
				})
			}
			opts = append(opts, previewOptAction{
				key: "p", label: kit.PickLang(ru, "[P: LBO 0/25/50/75%]", "[P: Долг 0/25/50/75%]"),
				onPick: func(*Model) {
					p.LeveragePct = cycleIntOptionIndex([]int{0, 25, 50, 75}, p.LeveragePct, 1)
					updatePayload(p)
				},
			})
		}

	case sim.CmdRaiseFundingRound:
		var p sim.RaiseFundingRoundPayload
		if json.Unmarshal(m.PendingCmd.Payload, &p) == nil {
			banner = fmt.Sprintf("%s: %d%%", kit.PickLang(ru, "Founder Secondary", "Вторичная продажа"), p.SecondaryPct)
			for idx, pct := range []int{0, 5, 10, 15} {
				pctCopy := pct
				opts = append(opts, previewOptAction{
					key: fmt.Sprintf("%d", idx+1), label: fmt.Sprintf("[%d: %d%%]", idx+1, pct),
					onPick: func(*Model) { p.SecondaryPct = pctCopy; updatePayload(p) },
				})
			}
		}

	case sim.CmdTakeCompanyPublic:
		var p sim.TakeCompanyPublicPayload
		if json.Unmarshal(m.PendingCmd.Payload, &p) == nil {
			banner = fmt.Sprintf("%s: %d%%", kit.PickLang(ru, "IPO Secondary Sale", "Продажа на IPO"), p.SecondarySellPct)
			for idx, pct := range []int{0, 10, 20, 25} {
				pctCopy := pct
				opts = append(opts, previewOptAction{
					key: fmt.Sprintf("%d", idx+1), label: fmt.Sprintf("[%d: %d%%]", idx+1, pct),
					onPick: func(*Model) { p.SecondarySellPct = pctCopy; updatePayload(p) },
				})
			}
		}

	case sim.CmdTakeBusinessDebt:
		var p sim.TakeBusinessDebtPayload
		if json.Unmarshal(m.PendingCmd.Payload, &p) == nil {
			hud := m.cachedHUD()
			banner = fmt.Sprintf("%s: %s", kit.PickLang(ru, "Business Loan", "Кредит бизнесу"), m.formatMoney(p.Amount, hud.CashCurrency))
			usdTiers := []kernel.Amount{500_000, 1_500_000, 5_000_000, 15_000_000}
			for i, u := range usdTiers {
				usdCopy := u
				amtLocal := m.scaledUSDToLocal(usdCopy)
				opts = append(opts, previewOptAction{
					key:    fmt.Sprintf("%d", i+1),
					label:  fmt.Sprintf("[%d: %s]", i+1, m.formatMoney(amtLocal, hud.CashCurrency)),
					onPick: func(*Model) { p.Amount = amtLocal; updatePayload(p) },
				})
			}
		}

	case sim.CmdSetBusinessLevers:
		var p sim.SetBusinessLeversPayload
		if json.Unmarshal(m.PendingCmd.Payload, &p) == nil {
			gmLbl := kit.PickLang(ru, "Self", "Сам")
			if p.HasGM {
				gmLbl = kit.PickLang(ru, "Manager", "Дир.")
			}
			banner = fmt.Sprintf("%s: %s · %s:%+.0f%% %s:%.0f%% %s:%.0f%%",
				kit.PickLang(ru, "Levers", "Рычаги"), gmLbl,
				kit.PickLang(ru, "P", "Ц"), p.PricingLever*100,
				kit.PickLang(ru, "M", "М"), p.MarketingLever*100,
				kit.PickLang(ru, "R", "Р"), p.ReinvestLever*100)
			opts = append(opts,
				previewOptAction{
					key: "1", label: kit.PickLang(ru, "[1: Manager]", "[1: Директор]"),
					onPick: func(*Model) { p.HasGM = !p.HasGM; updatePayload(p) },
				},
				previewOptAction{
					key: "2", label: kit.PickLang(ru, "[2: Price]", "[2: Цена]"),
					onPick: func(*Model) {
						lv := []float64{-0.15, 0, 0.10, 0.25}
						idx := 0
						for i, v := range lv {
							if math.Abs(p.PricingLever-v) < 0.02 {
								idx = (i + 1) % len(lv)
								break
							}
						}
						p.PricingLever = lv[idx]
						updatePayload(p)
					},
				},
				previewOptAction{
					key: "3", label: kit.PickLang(ru, "[3: Mktg]", "[3: Рекл.]"),
					onPick: func(*Model) {
						lv := []float64{0, 0.10, 0.20, 0.30}
						idx := 0
						for i, v := range lv {
							if math.Abs(p.MarketingLever-v) < 0.02 {
								idx = (i + 1) % len(lv)
								break
							}
						}
						p.MarketingLever = lv[idx]
						updatePayload(p)
					},
				},
				previewOptAction{
					key: "4", label: kit.PickLang(ru, "[4: Reinv]", "[4: Реинв.]"),
					onPick: func(*Model) {
						lv := []float64{0, 0.15, 0.30, 0.50}
						idx := 0
						for i, v := range lv {
							if math.Abs(p.ReinvestLever-v) < 0.02 {
								idx = (i + 1) % len(lv)
								break
							}
						}
						p.ReinvestLever = lv[idx]
						updatePayload(p)
					},
				},
			)
		}

	case sim.CmdOpenForeignSubsidiary:
		var p sim.OpenForeignSubsidiaryPayload
		if json.Unmarshal(m.PendingCmd.Payload, &p) == nil {
			world := m.cachedWorld()
			var cands []sim.CityRow
			for _, ci := range world.Cities {
				if !ci.IsCurrent {
					cands = append(cands, ci)
				}
			}
			banner = fmt.Sprintf("%s: %s", kit.PickLang(ru, "Foreign Market", "Зарубежный рынок"), p.TargetISO3)
			if len(cands) > 1 {
				opts = append(opts, previewOptAction{
					key: "o", label: kit.PickLang(ru, "[O: Next Country]", "[O: Другая страна]"),
					onPick: func(*Model) {
						idx := 0
						for i, ci := range cands {
							if ci.CountryISO3 == p.TargetISO3 {
								idx = (i + 1) % len(cands)
								break
							}
						}
						p.TargetISO3 = cands[idx].CountryISO3
						p.TargetCityID = cands[idx].CityID
						updatePayload(p)
					},
				})
			}
		}

	case sim.CmdLobbyPolicy:
		var p sim.LobbyPolicyPayload
		if json.Unmarshal(m.PendingCmd.Payload, &p) == nil {
			targets := []string{sim.LobbyTargetTaxRelief, sim.LobbyTargetEaseControls, sim.LobbyTargetProMarketTilt}
			tgtLabel := func(t string) string {
				switch t {
				case sim.LobbyTargetEaseControls:
					return kit.PickLang(ru, "Ease Capital Controls", "Смягчить вывоз капитала")
				case sim.LobbyTargetProMarketTilt:
					return kit.PickLang(ru, "Pro-Market Reform", "Рыночные реформы")
				default:
					return kit.PickLang(ru, "Tax Relief", "Налоговые льготы")
				}
			}
			banner = fmt.Sprintf("%s: %s", kit.PickLang(ru, "Lobby Target", "Цель лобби"), tgtLabel(p.Target))
			opts = append(opts, previewOptAction{
				key: "o", label: kit.PickLang(ru, "[O: Switch Policy]", "[O: Сменить цель]"),
				onPick: func(*Model) {
					p.Target = cycleOptionIndex(targets, p.Target, 1)
					updatePayload(p)
				},
			})
		}

	case sim.CmdPublishPaper, sim.CmdFilePatent, sim.CmdSpinoutDeepTech:
		banner = kit.PickLang(ru, "Research & IP Track", "Наука и патенты")
		opts = append(opts,
			previewOptAction{
				key: "1", label: kit.PickLang(ru, "[1: Paper]", "[1: Статья]"),
				onPick: func(*Model) { switchCmd(sim.CmdPublishPaper, sim.PublishPaperPayload{}) },
			},
			previewOptAction{
				key: "2", label: kit.PickLang(ru, "[2: Patent]", "[2: Патент]"),
				onPick: func(*Model) { switchCmd(sim.CmdFilePatent, sim.FilePatentPayload{}) },
			},
			previewOptAction{
				key: "3", label: kit.PickLang(ru, "[3: Spinout]", "[3: Спинаут]"),
				onPick: func(*Model) { switchCmd(sim.CmdSpinoutDeepTech, sim.SpinoutDeepTechPayload{}) },
			},
		)
	}
	return banner, opts
}

func buildScaleTierOpts(base, maxCap kernel.Amount, apply func(kernel.Amount)) []previewOptAction {
	if base < 10_000 {
		base = 10_000
	}
	tiers := []kernel.Amount{base, base * 2, base * 5}
	tenPct := maxCap / 10
	if tenPct > base {
		tiers = append(tiers, tenPct)
	} else {
		tiers = append(tiers, base*10)
	}
	labels := []string{"[1: 1x]", "[2: 2x]", "[3: 5x]", "[4: 10%/10x]"}
	out := make([]previewOptAction, 0, len(tiers))
	for i, amt := range tiers {
		amtCopy := amt
		out = append(out, previewOptAction{
			key:   fmt.Sprintf("%d", i+1),
			label: labels[i],
			onPick: func(*Model) {
				apply(amtCopy)
			},
		})
	}
	return out
}

func petTrainModeLabel(mode string, ru bool) string {
	switch mode {
	case "therapy_cert":
		return kit.PickLang(ru, "Therapy Cert", "Терапия")
	case "enter_show":
		return kit.PickLang(ru, "Show", "Выставка")
	default:
		return kit.PickLang(ru, "Obedience", "Дрессура")
	}
}

func (m *Model) handlePreviewOptionKey(key string) bool {
	_, opts := m.buildPreviewOptions()
	if len(opts) == 0 {
		return false
	}
	if key == "right" {
		opts[0].onPick(m)
		return true
	}
	if key == "left" {
		opts[len(opts)-1].onPick(m)
		return true
	}
	for _, opt := range opts {
		if key == opt.key {
			opt.onPick(m)
			return true
		}
	}
	return false
}

func renderPreviewOptionLines(m *Model, w int) (lines []string, relHits []modalHitSpec) {
	banner, opts := m.buildPreviewOptions()
	if len(opts) == 0 {
		return nil, nil
	}
	if banner != "" {
		lines = append(lines, m.Theme.Badge.Render(TruncateTail(banner, w, m.Theme.ASCII)))
	}
	rowY := len(lines)
	var parts []string
	x := 0
	for _, opt := range opts {
		lbl := opt.label
		bw := ansi.StringWidth(lbl)
		if x > 0 && x+1+bw > w {
			lines = append(lines, ClampLine(strings.Join(parts, " "), w))
			parts = nil
			x = 0
			rowY = len(lines)
		}
		optCopy := opt
		if x < w {
			relHits = append(relHits, modalHitSpec{
				relX: x, relY: rowY, w: min(bw, w-x),
				cb: func(mod *Model) tea.Cmd { optCopy.onPick(mod); return nil },
			})
		}
		parts = append(parts, m.Theme.Positive.Render(lbl))
		x += bw + 1
	}
	if len(parts) > 0 {
		lines = append(lines, ClampLine(strings.Join(parts, " "), w))
	}
	return lines, relHits
}

func offerMinAmount[T any](items []T, fallback kernel.Amount, match func(T) (bool, kernel.Amount)) kernel.Amount {
	for _, it := range items {
		if ok, minAmt := match(it); ok && minAmt > 0 {
			return minAmt
		}
	}
	return fallback
}

func (m *Model) buildOfferScalePreview(
	ru bool,
	labelEN, labelRU string,
	current, minAmt kernel.Amount,
	setAmt func(kernel.Amount),
) (string, []previewOptAction) {
	banner := fmt.Sprintf("%s: %s", kit.PickLang(ru, labelEN, labelRU), m.formatMoney(current, kernel.ReserveCurrency))
	opts := buildScaleTierOpts(minAmt, m.cachedHUD().NetWorthUSD, setAmt)
	return banner, opts
}
