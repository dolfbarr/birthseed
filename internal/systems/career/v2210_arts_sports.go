package career

import (
	"math"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

// tickV2210ArtsAndSports advances v2.21.0 Wave L Performing Arts (Idol & Symphony),
// Regional Pro Team League salaries, Lifetime Olympic/Paralympic Medallist Pensions (100% SFC via TreasuryID),
// and Local Sports Team Fandom loyalty/season-ticket dues.
func (s *System) tickV2210ArtsAndSports(ctx *kernel.TickContext) error {
	ws := ctx.State
	if ws == nil || ws.Entities == nil {
		return nil
	}
	resCcy := ws.ReserveCurrency()
	for _, pid := range ws.Entities.ByKind(kernel.KindPerson) {
		ent := ws.Entities.Get(pid)
		if ent == nil || !ent.Alive {
			continue
		}
		pc, hasPC, err := kernel.GetComponent[modern.PersonComponent](ent, ctx.Components, modern.CompPerson)
		if err != nil || !hasPC || pc.LegalStatus == modern.LegalStatusIncarcerated {
			continue
		}
		if pc.IdolCareer == nil && pc.Symphony == nil && pc.SportsProfile == nil && pc.FavoriteClub == nil {
			continue
		}
		cEnt := ws.Entities.Get(pc.ResidenceCountryID)
		if cEnt == nil {
			continue
		}
		cc, hasCC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry)
		if !hasCC || cc.Currency == "" || cc.HouseholdPoolID == 0 {
			continue
		}
		isActive := pid == ws.ActiveActorID
		changed := false

		// 1. K-Pop / Pop Idol Lifecycle tick (Trainee training/stipend/debt + Group/Solo contract & streaming).
		if ic := pc.IdolCareer; ic != nil && ic.Active {
			changed = true
			switch ic.Stage {
			case modern.IdolStageTrainee:
				ic.TraineeMonths++
				ic.VocalSkill = kernel.Clamp(ic.VocalSkill+1.6, 0, 100)
				ic.DanceSkill = kernel.Clamp(ic.DanceSkill+1.8, 0, 100)
				// Monthly trainee living stipend ($900/mo USD equiv) + agency training debt accrual (capped $35k).
				stipendLocal := modern.ConvertCurrencyFX(ws, 90_000, resCcy, cc.Currency)
				if stipendLocal > 0 {
					_ = ws.Ledger.Transfer(ws.Clock.Tick, cc.HouseholdPoolID, pid, cc.Currency, stipendLocal, "idol:trainee_stipend", true)
				}
				if ic.TraineeDebtUSD < 3_500_000 {
					ic.TraineeDebtUSD += 35_000
				}
			case modern.IdolStageGroupActive, modern.IdolStageSoloActive:
				if ic.ContractMonthsLeft > 0 {
					ic.ContractMonthsLeft--
					if ic.ContractMonthsLeft == 0 && isActive {
						ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.idol_contract_renewal_window", nil), nil)
					}
				}
				ic.VocalSkill = kernel.Clamp(ic.VocalSkill+0.35, 0, 100)
				ic.DanceSkill = kernel.Clamp(ic.DanceSkill+0.30, 0, 100)
				if ic.ScrutinyHeat > 0 {
					ic.ScrutinyHeat = math.Max(0, ic.ScrutinyHeat-1.5)
				}
				// Modest monthly fanclub/streaming payout (capped realistically at $12k/mo).
				streamUSD := kernel.Amount(math.Round(math.Min(1_200_000, float64(ic.FanclubSize)*2.2)))
				if streamUSD >= 2_500 {
					streamLocal := modern.ConvertCurrencyFX(ws, streamUSD, resCcy, cc.Currency)
					if streamLocal > 0 {
						if ws.Ledger.Transfer(ws.Clock.Tick, cc.HouseholdPoolID, pid, cc.Currency, streamLocal, "idol:streaming_royalties", true) == nil {
							ic.TouringRevenueUSD += streamUSD
						}
					}
				}
			}
		}

		// 2. Symphony Orchestra monthly stipend & concert cadence.
		if sym := pc.Symphony; sym != nil && sym.Active {
			changed = true
			sym.ConcertsPlayed++
			if sym.MonthlyStipendUSD > 0 {
				localPay := modern.ConvertCurrencyFX(ws, sym.MonthlyStipendUSD, resCcy, cc.Currency)
				if localPay > 0 {
					if ws.Ledger.Transfer(ws.Clock.Tick, cc.HouseholdPoolID, pid, cc.Currency, localPay, "symphony:monthly_stipend", true) == nil {
						sym.LifetimeEarningsUSD += sym.MonthlyStipendUSD
					}
				}
			}
			if curRep, ok := ent.BaseStats[statReputation]; ok && curRep < 65.0 {
				ent.BaseStats[statReputation] = math.Min(65.0, curRep+0.15)
			}
		}

		// 3. Regional Pro Team League monthly contract salary + Lifetime Olympic/Paralympic Medallist Pension.
		if sp := pc.SportsProfile; sp != nil {
			if sp.Active && !sp.Retired && sp.ContractAnnualUSD > 0 && sp.ContractYearsLeft > 0 {
				changed = true
				monthlyUSD := sp.ContractAnnualUSD / 12
				if monthlyUSD > 4_000_000 { // cap single monthly paycheck at $40k for Pareto stability
					monthlyUSD = 4_000_000
				}
				localPay := modern.ConvertCurrencyFX(ws, monthlyUSD, resCcy, cc.Currency)
				if localPay > 0 {
					if ws.Ledger.Transfer(ws.Clock.Tick, cc.HouseholdPoolID, pid, cc.Currency, localPay, "sports:pro_league_salary", true) == nil {
						sp.LifetimePurseUSD += monthlyUSD
					}
				}
				if ws.Clock.Tick > 0 && ws.Clock.Tick%12 == 0 {
					sp.ContractYearsLeft--
					if sp.ContractYearsLeft == 0 && isActive {
						ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.sports_contract_expired", nil), nil)
					}
				}
			}
			// Lifetime Olympic / Paralympic Medallist Pension (100% SFC via TreasuryID, paid even after retirement!).
			if sp.OlympicPensionMonthlyUSD > 0 {
				payerID := cc.TreasuryID
				if payerID == 0 {
					payerID = cc.HouseholdPoolID
				}
				pensionLocal := modern.ConvertCurrencyFX(ws, sp.OlympicPensionMonthlyUSD, resCcy, cc.Currency)
				if pensionLocal > 0 && payerID != 0 {
					_ = ws.Ledger.Transfer(ws.Clock.Tick, payerID, pid, cc.Currency, pensionLocal, "sports:olympic_medallist_pension", true)
				}
			}
		}

		// 4. Local Sports Team Fandom loyalty tenure & season-ticket monthly dues.
		if fc := pc.FavoriteClub; fc != nil && fc.ClubID != "" {
			changed = true
			fc.LoyaltyMonths++
			if fc.SeasonTicketActive {
				duesUSD := modern.SeasonTicketMonthlyUSD(fc.Sport)
				duesLocal := modern.ConvertCurrencyFX(ws, duesUSD, resCcy, cc.Currency)
				if duesLocal > 0 {
					if ws.Ledger.Balance(pid, cc.Currency) >= duesLocal {
						_ = ws.Ledger.Transfer(ws.Clock.Tick, pid, cc.HouseholdPoolID, cc.Currency, duesLocal, "fandom:season_ticket", false)
					} else {
						fc.SeasonTicketActive = false
					}
				}
			}
		}

		if changed {
			if err := kernel.SetComponent(ent, ctx.Components, modern.CompPerson, pc); err != nil {
				return err
			}
		}
	}
	return nil
}
