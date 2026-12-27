package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/tui/kit"
)

// enrolledStudyLabel formats an active university enrollment with Degree · Faculty · Specialization (and optional Minor).
func enrolledStudyLabel(ch sim.CharacterView) string {
	detail := ch.EnrolledDegreeText
	if ch.EnrolledMajorText != "" {
		detail += " · " + ch.EnrolledMajorText
		if ch.EnrolledSpecText != "" {
			detail += " · " + ch.EnrolledSpecText
		}
		if ch.EnrolledMinorText != "" {
			detail += " + " + ch.EnrolledMinorText
		}
	}
	return detail
}

// TurnDelta tracks changes between the previous step and current state.
type TurnDelta struct {
	HasData      bool
	TicksStepped int64
	NetWorthDiff kernel.Amount
	HealthDiff   float64
	StressDiff   float64
	NewEvents    int
}

// RenderLifeView renders View 1 ([1] Life): Character Profile Frame + Focus on the left,
// and the centerpiece Storytelling Life Feed + clickable Opportunities on the right.
func (m *Model) RenderLifeView(hud sim.HUDView, width, bodyHeight int, compact bool) string {
	ru := m.Lang == "ru"
	ch := m.cachedCharacter()
	desk := m.cachedDesk(40)

	occupationText := func() string {
		if ch.AgeYears < 6 {
			return kit.PickLang(ru, "Growing up at home", "Растёт в семье")
		}
		if ch.AgeYears < 18 {
			if ch.SchoolStatus == "not_enrolled" {
				return kit.PickLang(ru, "Out of school (Night School open)", "Вне школы (доступна вечерняя)")
			}
			if ch.SecondaryTrackText != "" {
				return fmt.Sprintf("%s (%s)", ch.SchoolStatusText, ch.SecondaryTrackText)
			}
			return ch.SchoolStatusText
		}
		if ch.Incarcerated {
			return kit.PickLang(ru, "Incarcerated", "В заключении")
		}
		if ch.EnrolledDegreeText != "" && ch.DegreeMonthsLeft > 0 {
			dur := sim.FormatHumanDuration(ch.DegreeMonthsLeft, m.Lang)
			study := enrolledStudyLabel(ch)
			if ch.Employed {
				return fmt.Sprintf("%s + %s (%s)", ch.RoleName, study, dur)
			}
			return fmt.Sprintf("%s (%s)", study, dur)
		}
		if ch.Employed {
			base := fmt.Sprintf("%s (%s)", ch.RoleName, ch.RemoteTierText)
			if ch.RoleBranchText != "" && ch.RoleBranch != sim.BranchCore {
				base = fmt.Sprintf("%s · %s (%s)", ch.RoleName, ch.RoleBranchText, ch.RemoteTierText)
			}
			if ch.Health.OnSabbatical {
				return base + " · " + m.trParams("ui.health.desk_on_sabbatical", map[string]kernel.ParamValue{
					"Months": kernel.IntParam(int64(ch.Health.SabbaticalMonthsLeft)),
				})
			}
			if ch.Health.OnMedicalLeave {
				return base + " · " + m.trParams("ui.health.desk_on_medical_leave", map[string]kernel.ParamValue{
					"Months": kernel.IntParam(int64(ch.Health.MedicalLeaveMonthsLeft)),
				})
			}
			if ch.Health.OnParentalLeave {
				return base + " · " + m.trParams("ui.family_plan.parental_leave", map[string]kernel.ParamValue{
					"Months": kernel.IntParam(int64(ch.Health.ParentalLeaveMonthsLeft)),
					"PayPct": kernel.IntParam(int64(ch.Health.ParentalLeavePayPct)),
				})
			}
			return base
		}
		if ch.Retired {
			return kit.PickLang(ru, "Retired", "На пенсии")
		}
		if ch.OwnedBusinessCount > 0 {
			return kit.PickLang(ru, "Business Owner", "Владелец бизнеса")
		}
		if ch.JobSearchActive {
			return kit.PickLang(ru, "Actively Looking for Work", "Активный поиск работы")
		}
		if ch.FinancialHardship {
			return kit.PickLang(ru, "Financial Hardship / Struggling", "Финансовые трудности")
		}
		if ch.FinanciallyIndependent {
			return kit.PickLang(ru, "Financially Independent / Savings", "Финансово независим / На сбережениях")
		}
		return kit.PickLang(ru, "Between Jobs / Not Seeking Work", "Без работы / Не ищет работу")
	}

	focusOptions := func() []kernel.FocusMode {
		if ch.AgeYears < 18 {
			return []kernel.FocusMode{
				kernel.FocusRecover,
				kernel.FocusUpskill,
				kernel.FocusNetwork,
			}
		}
		return []kernel.FocusMode{
			kernel.FocusRecover,
			kernel.FocusUpskill,
			kernel.FocusGrindCareer,
			kernel.FocusNetwork,
			kernel.FocusScoutDeals,
		}
	}

	educationLineText := func() string {
		degText := kit.PickLang(ru, "None", "нет")
		if len(ch.DegreesText) > 0 {
			degText = strings.Join(ch.DegreesText, ", ")
		}
		if ch.EnrolledDegreeText != "" && ch.DegreeMonthsLeft > 0 {
			dur := sim.FormatHumanDuration(ch.DegreeMonthsLeft, m.Lang)
			return fmt.Sprintf("%s: %s (%s)", kit.PickLang(ru, "Studying", "Учёба"), enrolledStudyLabel(ch), dur)
		}
		if ch.AgeYears < 18 {
			return fmt.Sprintf("%s: %s", kit.PickLang(ru, "School", "Школа"), ch.SchoolStatusText)
		}
		return fmt.Sprintf("%s · %s: %s",
			ch.SchoolStatusText,
			kit.PickLang(ru, "Degrees", "Дипломы"), degText)
	}

	// Build Character Profile + Monthly Budget + Clickable Focus panel inside ScrollablePane.
	buildCharacterPanel := func(innerW, innerH int) ([]string, []clickRegion, int) {
		titleLine := m.Theme.PanelTitle.Render(TruncateTail(m.tr("ui.life.about"), innerW, m.Theme.ASCII))
		if !m.ShowDrawer && innerW >= 24 {
			drawerBtn := kit.PickLang(ru, "[I: Drawer]", "[I: Детали]")
			titleCap := max(innerW-ansi.StringWidth(drawerBtn)-1, 8)
			titleLine = joinLeftRightOpt(
				m.Theme.PanelTitle.Render(TruncateTail(m.tr("ui.life.about"), titleCap, m.Theme.ASCII)),
				m.Theme.Badge.Render(drawerBtn),
				innerW,
				m.Theme.ASCII,
			)
		}
		bodyH := max(innerH-1, 1)
		buildBody := func(w int) ([]string, []PaneHit) {
			var b []string
			var hits []PaneHit
			b = append(b, WrapStyledLines(ch.FullName, w, m.Theme.CharName)...)
			b = append(b, WrapStyledLines(fmt.Sprintf("%s · %s, %s", ch.Nationality, ch.ResidenceCityName, ch.ResidenceCountryName), w, m.Theme.Value)...)
			if ch.HeritageInline != "" {
				b = append(b, RenderWrappedKV(kit.PickLang(ru, "Heritage", "Наследие"), ch.HeritageInline, w, m.Theme.Label, m.Theme.Muted)...)
			}
			if ch.BeliefSummary != "" {
				b = append(b, RenderWrappedKV(kit.PickLang(ru, "Belief", "Убеждения"), ch.BeliefSummary, w, m.Theme.Label, m.Theme.Muted)...)
			}
			if idSummary := formatActorIdentitySummary(ch); idSummary != "" {
				b = append(b, RenderWrappedKV(kit.PickLang(ru, "Gender", "Пол"), idSummary, w, m.Theme.Label, m.Theme.Value)...)
			}
			if ch.AgeYears >= 6 && ch.AgeYears < 18 && ch.ChildhoodActivityText != "" {
				b = append(b, RenderWrappedKV(m.tr("ui.desk.youth_activity"), ch.ChildhoodActivityText, w, m.Theme.Label, m.Theme.Badge)...)
			}
			if (ch.Retired || ch.AgeYears >= 65) && ch.RetirementPursuitText != "" {
				b = append(b, RenderWrappedKV(m.tr("ui.desk.retirement_focus"), ch.RetirementPursuitText, w, m.Theme.Label, m.Theme.Badge)...)
			}
			if ch.ChurchTaxNotice != "" && ch.ChurchTaxActive {
				b = append(b, WrapStyledLines(ch.ChurchTaxNotice, w, m.Theme.Warning)...)
			}
			if hud.ActiveDisasterKind != "" && hud.ActiveDisasterMonthsLeft > 0 {
				disTxt := fmt.Sprintf("%s (%d%s)",
					m.tr("modern.hazard."+hud.ActiveDisasterKind),
					hud.ActiveDisasterMonthsLeft,
					kit.PickLang(ru, "m", " мес."),
				)
				b = append(b, RenderWrappedKV(kit.PickLang(ru, "Active Disaster", "Бедствие"), disTxt, w, m.Theme.Label, m.Theme.Critical)...)
			}
			if hud.ClimateTPSMonthsLeft > 0 {
				tpsTxt := m.trParams("ui.mob.climate_tps_active", map[string]kernel.ParamValue{
					"Country": kernel.StrParam(hud.ClimateTPSOriginISO3),
					"Months":  kernel.IntParam(int64(hud.ClimateTPSMonthsLeft)),
				})
				b = append(b, RenderWrappedKV(kit.PickLang(ru, "Asylum", "Убежище"), tpsTxt, w, m.Theme.Label, m.Theme.Positive)...)
			}
			birthOrigin := fmt.Sprintf("%s %s", kit.PickLang(ru, "Born in", "Родом из"), ch.BirthCityName)
			if ch.BirthOriginText != "" {
				birthOrigin = ch.BirthOriginText
			}
			b = append(b, WrapStyledLines(fmt.Sprintf("%s · %s", ch.BackgroundText, birthOrigin), w, m.Theme.Muted)...)
			b = append(b, WrapStyledLines(occupationText(), w, m.Theme.Positive)...)

			if ch.EnrolledDegreeText != "" && ch.DegreeMonthsLeft > 0 && ch.EnrolledMajorText != "" {
				dur := sim.FormatHumanDuration(ch.DegreeMonthsLeft, m.Lang)
				b = append(b, RenderWrappedKV(kit.PickLang(ru, "Studying", "Учёба"), fmt.Sprintf("%s (%s)", ch.EnrolledDegreeText, dur), w, m.Theme.Label, m.Theme.Value)...)
				facLine := ch.EnrolledMajorText
				if ch.EnrolledSpecText != "" {
					facLine += " · " + ch.EnrolledSpecText
				}
				if ch.EnrolledMinorText != "" {
					facLine += " + " + ch.EnrolledMinorText
				}
				b = append(b, WrapStyledLines("  "+facLine, w, m.Theme.Badge)...)
			} else {
				b = append(b, WrapStyledLines(educationLineText(), w, m.Theme.Value)...)
			}
			if ch.ConscriptionStatusText != "" {
				svcStyle := m.Theme.Muted
				switch ch.ConscriptionStatus {
				case "active", "evaded":
					svcStyle = m.Theme.Warning
				case "deferred", "civilian":
					svcStyle = m.Theme.Badge
				}
				b = append(b, RenderWrappedKV(kit.PickLang(ru, "Service", "Служба"), ch.ConscriptionStatusText, w, m.Theme.Label, svcStyle)...)
			}
			if ch.VeteranBadge != "" {
				b = append(b, WrapStyledLines(ch.VeteranBadge, w, m.Theme.Positive)...)
			}

			if ch.ActiveSideHustleText != "" {
				if ch.AgeYears < 18 {
					b = append(b, WrapStyledLines(fmt.Sprintf("%s %s", kit.PickLang(ru, "[Youth Work]", "[Подработка]"), ch.ActiveSideHustleText), w, m.Theme.Badge)...)
				} else {
					shVal := ch.ActiveSideHustleText
					if ch.SideHustleMonths > 0 {
						shVal += kit.PickLang(ru, fmt.Sprintf(" (%dm)", ch.SideHustleMonths), fmt.Sprintf(" (%d мес.)", ch.SideHustleMonths))
					}
					b = append(b, RenderWrappedKV(kit.PickLang(ru, "Side Hustle", "Подработка"), shVal, w, m.Theme.Label, m.Theme.Value)...)
				}
			}
			if ch.TrustFundRevealed && ch.TrustFundLockedUSD > 0 {
				trustVal := fmt.Sprintf("%s (%d)", m.formatMoney(ch.TrustFundLockedUSD, kernel.ReserveCurrency), ch.TrustFundUnlockAge)
				if ru {
					trustVal = fmt.Sprintf("%s (%d л.)", m.formatMoney(ch.TrustFundLockedUSD, kernel.ReserveCurrency), ch.TrustFundUnlockAge)
				}
				b = append(b, RenderWrappedKV(kit.PickLang(ru, "Trust Fund", "Траст-фонд"), trustVal, w, m.Theme.Label, m.Theme.Positive)...)
			}
			if len(ch.TraitsText) > 0 {
				b = append(b, RenderWrappedKV(kit.PickLang(ru, "Traits", "Черты"), strings.Join(ch.TraitsText, ", "), w, m.Theme.Label, m.Theme.Value)...)
			}
			if len(ch.EarnedTraitsText) > 0 {
				b = append(b, RenderWrappedKV(kit.PickLang(ru, "Qualities", "Качества"), strings.Join(ch.EarnedTraitsText, ", "), w, m.Theme.Label, m.Theme.Badge)...)
			}
			if len(ch.RevealedCongenitalText) > 0 {
				b = append(b, RenderWrappedKV(kit.PickLang(ru, "Natural", "Природа"), strings.Join(ch.RevealedCongenitalText, ", "), w, m.Theme.Label, m.Theme.Badge)...)
			}
			durUnit := kit.PickLang(ru, "m", " мес.")
			var hpAlerts []string
			if ch.Health.HasAcute {
				hpAlerts = append(hpAlerts, fmt.Sprintf("%s (%d%s)", ch.Health.AcuteText, ch.Health.AcuteMonthsLeft, durUnit))
			}
			if ch.Health.HasInjury {
				hpAlerts = append(hpAlerts, fmt.Sprintf("%s (%d%s)", ch.Health.InjuryText, ch.Health.InjuryMonthsLeft, durUnit))
			}
			if len(ch.Health.ChronicsText) > 0 {
				hpAlerts = append(hpAlerts, strings.Join(ch.Health.ChronicsText, ", "))
			}
			if ch.Health.AcquiredMobilityLimit {
				hpAlerts = append(hpAlerts, m.tr("ui.health.mob_acquired"))
			}
			hpStyle := m.Theme.Value
			if len(hpAlerts) > 0 {
				hpStyle = m.Theme.Warning
			} else {
				hpAlerts = append(hpAlerts, m.tr("ui.health.desk_status_healthy"))
			}
			if ch.Health.EffectiveBioAge > 0 {
				hpAlerts = append(hpAlerts, fmt.Sprintf("%s %.0f", kit.PickLang(ru, "Bio", "Био"), ch.Health.EffectiveBioAge))
			}
			hpRowStart := len(b)
			b = append(b, RenderWrappedKV(m.tr("hud.hp"), strings.Join(hpAlerts, " · "), w, m.Theme.Label, hpStyle)...)
			for ly := hpRowStart; ly < len(b); ly++ {
				hits = append(hits, PaneHit{
					LineIdx: ly, X1: 0, X2: w - 1,
					Target: func(mod *Model) tea.Cmd { mod.OpenStatusModal(1); return nil },
				})
			}

			var careParts []string
			if ch.Health.OnSabbatical {
				careParts = append(careParts, m.trParams("ui.health.desk_on_sabbatical", map[string]kernel.ParamValue{
					"Months": kernel.IntParam(int64(ch.Health.SabbaticalMonthsLeft)),
				}))
			}
			if ch.Health.OnMedicalLeave {
				careParts = append(careParts, m.trParams("ui.health.desk_on_medical_leave", map[string]kernel.ParamValue{
					"Months": kernel.IntParam(int64(ch.Health.MedicalLeaveMonthsLeft)),
				}))
			}
			if ch.Health.OnParentalLeave {
				careParts = append(careParts, m.trParams("ui.family_plan.parental_leave", map[string]kernel.ParamValue{
					"Months": kernel.IntParam(int64(ch.Health.ParentalLeaveMonthsLeft)),
					"PayPct": kernel.IntParam(int64(ch.Health.ParentalLeavePayPct)),
				}))
			}
			if ch.Health.TherapyActive {
				careParts = append(careParts, fmt.Sprintf("%s %d%s", m.tr("ui.health.therapy"), ch.Health.TherapyStreakMonths, durUnit))
			}
			if ch.Health.PsychMedActive {
				careParts = append(careParts, fmt.Sprintf("%s %d%s", kit.PickLang(ru, "Rx", "Курс"), ch.Health.PsychMedStreakMonths, durUnit))
			}
			if ch.Health.ScreeningDamperMonths > 0 {
				careParts = append(careParts, fmt.Sprintf("%s %d%s", kit.PickLang(ru, "Shield", "Чек-ап"), ch.Health.ScreeningDamperMonths, durUnit))
			}
			if len(careParts) > 0 {
				careStart := len(b)
				b = append(b, RenderWrappedKV(kit.PickLang(ru, "Care", "Уход"), strings.Join(careParts, " · "), w, m.Theme.Label, m.Theme.Badge)...)
				for ly := careStart; ly < len(b); ly++ {
					hits = append(hits, PaneHit{
						LineIdx: ly, X1: 0, X2: w - 1,
						Target: func(mod *Model) tea.Cmd { mod.OpenStatusModal(4); return nil },
					})
				}
			}
			if ch.ParentCareMode != "" && ch.ParentCareMode != sim.ParentCareNone && ch.ParentCareText != "" {
				b = append(b, RenderWrappedKV(kit.PickLang(ru, "Parent Care", "Уход за род."), ch.ParentCareText, w, m.Theme.Label, m.Theme.Badge)...)
			}
			fpOv := m.client().QueryFamilyPlanOverview(m.Lang)
			if fpOv.IsPregnant || fpOv.TryingToConceive || fpOv.QueueSummaryText != "" {
				b = append(b, RenderWrappedKV(kit.PickLang(ru, "Family Plan", "Семья"), fpOv.StatusSummaryText, w, m.Theme.Label, m.Theme.Positive)...)
			}
			if len(ch.Health.Pets) > 0 {
				petParts := make([]string, 0, len(ch.Health.Pets))
				for _, p := range ch.Health.Pets {
					entry := fmt.Sprintf("%s (%s, %.0f%%", p.Name, p.SpeciesText, p.Health)
					if p.TherapyCertified {
						entry += " · " + kit.PickLang(ru, "Therapy", "Терапия")
					}
					if p.ShowAwards > 0 {
						entry += fmt.Sprintf(" · %s:%d", kit.PickLang(ru, "Awards", "Награды"), p.ShowAwards)
					}
					entry += ")"
					petParts = append(petParts, entry)
				}
				b = append(b, RenderWrappedKV(kit.PickLang(ru, "Pets", "Питомцы"), strings.Join(petParts, ", "), w, m.Theme.Label, m.Theme.Badge)...)
			} else if ch.AgeYears >= 16 {
				b = append(b, RenderWrappedKV(kit.PickLang(ru, "Pets", "Питомцы"), kit.PickLang(ru, "None · [/] Adopt Dog/Cat", "Нет · [/] Завести питомца"), w, m.Theme.Label, m.Theme.Muted)...)
			}
			if len(ch.Health.Habits) > 0 {
				var habitParts []string
				for _, hb := range ch.Health.Habits {
					detail := hb.StageText
					if hb.Stage == sim.HabitStageRemission {
						detail = fmt.Sprintf("%s %d%s", hb.StageText, hb.MonthsSober, durUnit)
					}
					habitParts = append(habitParts, fmt.Sprintf("%s: %s", hb.KindText, detail))
				}
				habitStart := len(b)
				b = append(b, RenderWrappedKV(m.tr("ui.habits.title"), strings.Join(habitParts, " · "), w, m.Theme.Label, m.Theme.Warning)...)
				for ly := habitStart; ly < len(b); ly++ {
					hits = append(hits, PaneHit{
						LineIdx: ly, X1: 0, X2: w - 1,
						Target: func(mod *Model) tea.Cmd { mod.OpenStatusModal(2); return nil },
					})
				}
			}
			if ch.AgeYears < 18 && (ch.Health.YouthConduct.TruancyScore >= 20 || ch.Health.YouthConduct.BadCompanyLevel > 0) {
				condVal := fmt.Sprintf("%s %.0f%% · %s %d",
					m.tr("ui.habits.truancy"), ch.Health.YouthConduct.TruancyScore,
					m.tr("ui.habits.bad_company"), ch.Health.YouthConduct.BadCompanyLevel)
				b = append(b, RenderWrappedKV(m.tr("ui.habits.youth_conduct"), condVal, w, m.Theme.Label, m.Theme.Warning)...)
			}
			if len(ch.Hobbies.Active) > 0 || ch.Hobbies.ScholarshipPct > 0 || ch.Hobbies.ProAthletePeakRung > 0 {
				bwUnit := m.tr("ui.hobbies.bw_unit")
				var hobParts []string
				for _, hb := range ch.Hobbies.Active {
					item := fmt.Sprintf("%s (%s, %.0f, %d %s)", hb.DisciplineText, hb.TierText, hb.Skill, hb.BandwidthCost, bwUnit)
					if hb.InjuryPaused {
						item = fmt.Sprintf("%s (%s)", hb.DisciplineText, m.tr("ui.hobbies.paused_injury"))
					}
					hobParts = append(hobParts, item)
				}
				if ch.Hobbies.ScholarshipPct > 0 {
					hobParts = append(hobParts, m.trParams("ui.hobbies.scholarship", map[string]kernel.ParamValue{
						"Pct": kernel.IntParam(int64(ch.Hobbies.ScholarshipPct)),
					}))
				}
				if ch.Hobbies.ProAthletePeakRung > 0 {
					hobParts = append(hobParts, m.trParams("ui.hobbies.pro_peak", map[string]kernel.ParamValue{
						"Rung": kernel.IntParam(int64(ch.Hobbies.ProAthletePeakRung)),
					}))
				}
				hobStart := len(b)
				b = append(b, RenderWrappedKV(m.tr("ui.hobbies.title"), strings.Join(hobParts, " · "), w, m.Theme.Label, m.Theme.Badge)...)
				for ly := hobStart; ly < len(b); ly++ {
					hits = append(hits, PaneHit{
						LineIdx: ly, X1: 0, X2: w - 1,
						Target: func(mod *Model) tea.Cmd {
							mod.OpenActionsHubCategory(sim.ActionCatWellness)
							return nil
						},
					})
				}
			}
			if ch.TripsTaken > 0 || len(ch.VisitedISO3s) > 0 {
				stamps := "—"
				if len(ch.VisitedISO3s) > 0 {
					stamps = strings.Join(ch.VisitedISO3s, ", ")
				}
				b = append(b, RenderWrappedKV(kit.PickLang(ru, "Travel Stamps", "Штампы в паспорте"), fmt.Sprintf("%d · %s", ch.TripsTaken, stamps), w, m.Theme.Label, m.Theme.Positive)...)
			}
			if ch.DynastyGeneration > 1 || ch.HeirloomCount > 0 {
				dynVal := fmt.Sprintf("%s %d", kit.PickLang(ru, "Gen", "Пок."), max(ch.DynastyGeneration, 1))
				if ch.DynastySurname != "" {
					dynVal += " · " + ch.DynastySurname
				}
				if ch.HeirloomCount > 0 {
					dynVal += fmt.Sprintf(" · %s: %d", kit.PickLang(ru, "Heirlooms", "Реликвии"), ch.HeirloomCount)
				}
				b = append(b, RenderWrappedKV(kit.PickLang(ru, "Dynasty", "Династия"), dynVal, w, m.Theme.Label, m.Theme.Badge)...)
			}

			b = append(b, m.Theme.RuleLine(w))
			if ch.AgeYears >= 18 {
				b = append(b, m.Theme.SectionHeader.Render(TruncateTail(m.tr("ui.life.budget"), w, m.Theme.ASCII)))
				perMo := kit.PickLang(ru, "/mo", "/мес.")
				cf := m.cachedCashflow()
				inc := cf.TotalGrossInflow
				var tax kernel.Amount
				for _, ln := range cf.TaxAndStatutory {
					tax += ln.AmountLocal
				}
				var living kernel.Amount
				for _, ln := range cf.HousingAndLiving {
					living += ln.AmountLocal
				}
				net := cf.NetMonthlySurplus
				incTxt := fmt.Sprintf("%s%s (%s: -%s)", m.formatMoney(inc, hud.CashCurrency), perMo, kit.PickLang(ru, "Tax", "Налог"), m.formatMoney(tax, hud.CashCurrency))
				liveTxt := fmt.Sprintf("-%s%s (%s: %s)", m.formatMoney(living, hud.CashCurrency), perMo, kit.PickLang(ru, "Rent", "Жильё"), m.formatMoney(ch.MonthlyRentLocal, hud.CashCurrency))
				b = append(b, RenderWrappedKV(kit.PickLang(ru, "Income", "Доход"), incTxt, w, m.Theme.Label, m.Theme.Value)...)
				if cf.TotalPassiveInflow > 0 {
					b = append(b, RenderWrappedKV(kit.PickLang(ru, "Passive", "Пассив."), m.formatMoney(cf.TotalPassiveInflow, hud.CashCurrency)+perMo, w, m.Theme.Label, m.Theme.Positive)...)
				}
				if ch.WelfareProgramText != "" && ch.WelfareMonthsLeft > 0 {
					wVal := fmt.Sprintf("%s · %s (%d %s)", ch.WelfareProgramText, ch.WelfareMonthlyText, ch.WelfareMonthsLeft, kit.PickLang(ru, "mo", "мес."))
					b = append(b, RenderWrappedKV(m.tr("ui.career.welfare"), wVal, w, m.Theme.Label, m.Theme.Positive)...)
				}
				if ch.HasRetirementInfo {
					if ch.StatePensionText != "" {
						b = append(b, RenderWrappedKV(m.tr("ui.desk.pension"), ch.StatePensionText+perMo, w, m.Theme.Label, m.Theme.Positive)...)
					}
					if ch.RetirementBalanceText != "" {
						b = append(b, RenderWrappedKV(m.tr("ui.desk.retirement"), ch.RetirementBalanceText, w, m.Theme.Label, m.Theme.Value)...)
					}
				}
				if ch.HousingModeText != "" {
					hVal := ch.HousingModeText
					hStyle := m.Theme.Badge
					if ch.HousingMode == sim.HousingEmergency {
						hVal = fmt.Sprintf("%s (%d %s)", ch.HousingModeText, ch.EmergencyHousingMonths, kit.PickLang(ru, "mo", "мес."))
						hStyle = m.Theme.Critical
					} else if ch.HousingTierText != "" && ch.HousingMode != sim.HousingParents && ch.HousingMode != sim.HousingRoommates {
						hVal += " · " + ch.HousingTierText
					}
					b = append(b, RenderWrappedKV(kit.PickLang(ru, "Housing", "Жильё"), hVal, w, m.Theme.Label, hStyle)...)
				}
				if ch.WelfareTierText != "" && (ch.HousingMode == sim.HousingEmergency || ch.BankruptMonthsLeft > 0 || ch.WelfareMonthsLeft > 0) {
					b = append(b, RenderWrappedKV(kit.PickLang(ru, "Safety Net", "Тип защиты"), ch.WelfareTierText, w, m.Theme.Label, m.Theme.Badge)...)
				}
				b = append(b, RenderWrappedKV(kit.PickLang(ru, "Rent & Food", "Жильё/быт"), liveTxt, w, m.Theme.Label, m.Theme.Value)...)
				netStyle := m.Theme.Positive
				netSign := "+"
				if net < 0 {
					netStyle = m.Theme.Negative
					netSign = ""
				}
				b = append(b, RenderWrappedKV(kit.PickLang(ru, "Monthly Net", "Итог/мес."), netSign+m.formatMoney(net, hud.CashCurrency), w, m.Theme.Label, netStyle)...)
				lifeIdx := len(b)
				lifeLine := ClampLine(
					m.Theme.Label.Render(kit.PickLang(ru, "Lifestyle: ", "Уровень жизни: "))+m.Theme.Badge.Render(fmt.Sprintf("[%s]", ch.LifestyleText)),
					w,
				)
				hits = append(hits, PaneHit{
					LineIdx: lifeIdx, X1: 0, X2: w - 1,
					Target: func(mod *Model) tea.Cmd {
						mod.OpenLifestyleModal()
						return nil
					},
				})
				b = append(b, lifeLine)
				if ch.LegalStatus != sim.LegalStatusClean || ch.IllicitHeat > 0 || ch.DirtyProceedsUSD > 0 || ch.ActiveConvictions > 0 {
					legLine := m.trParams("ui.desk.legal_summary", map[string]kernel.ParamValue{
						"Heat":    kernel.IntParam(int64(ch.IllicitHeat + 0.5)),
						"Dirty":   kernel.StrParam(m.formatMoney(ch.DirtyProceedsUSD, kernel.ReserveCurrency)),
						"Records": kernel.IntParam(int64(ch.ActiveConvictions)),
					})
					b = append(b, RenderWrappedKV(kit.PickLang(ru, "Justice", "Право"), legLine, w, m.Theme.Label, m.Theme.Warning)...)
				}
				if ch.InWitnessProtection {
					b = append(b, RenderWrappedKV(kit.PickLang(ru, "WITSEC", "Защита"), kit.PickLang(ru, "Protected Alias Active", "Новое имя под защитой"), w, m.Theme.Label, m.Theme.Positive)...)
				} else if ch.SyndicateRank > 0 {
					synText := fmt.Sprintf("%s · %s %d%%", ch.SyndicateRankText, kit.PickLang(ru, "Wire", "Прослушка"), ch.WiretapPct)
					b = append(b, RenderWrappedKV(kit.PickLang(ru, "Syndicate", "Синдикат"), synText, w, m.Theme.Label, m.Theme.Warning)...)
				}
				if ch.CivicRung > 0 && ch.CivicTitleText != "" {
					civText := fmt.Sprintf("%s (%.0f%%)", ch.CivicTitleText, ch.CivicApproval)
					b = append(b, RenderWrappedKV(kit.PickLang(ru, "Office", "Госслужба"), civText, w, m.Theme.Label, m.Theme.Positive)...)
				} else if ch.CivicCampaignActive {
					b = append(b, RenderWrappedKV(kit.PickLang(ru, "Campaign", "Кампания"), kit.PickLang(ru, "Active race", "Участие в гонке"), w, m.Theme.Label, m.Theme.Badge)...)
				}
			} else {
				b = append(b, WrapStyledLines(kit.PickLang(ru, "Supported by family until age 18.", "На обеспечении семьи до 18 лет."), w, m.Theme.Muted)...)
				if ch.AgeYears >= 6 {
					polTxt := ch.YouthAllowancePolicyText
					if polTxt == "" {
						polTxt = kit.PickLang(ru, "Balanced", "Баланс")
					}
					polStart := len(b)
					b = append(b, RenderWrappedKV(kit.PickLang(ru, "Pocket Money", "Карманные"), polTxt+" · [A]", w, m.Theme.Label, m.Theme.Badge)...)
					for ly := polStart; ly < len(b); ly++ {
						hits = append(hits, PaneHit{
							LineIdx: ly, X1: 0, X2: w - 1,
							Target: func(mod *Model) tea.Cmd {
								mod.cycleYouthAllowancePolicy()
								return nil
							},
						})
					}
				}
			}

			b = append(b, m.Theme.RuleLine(w), m.Theme.SectionHeader.Render(TruncateTail(m.tr("ui.life.focus"), w, m.Theme.ASCII)))
			for _, f := range focusOptions() {
				lbl := m.tr("core.focus." + string(f))
				mark := "  "
				style := m.Theme.Muted
				if m.stateSummary().Focus == f {
					mark = m.Icons.Bullet
					style = m.Theme.Selected
					if hint := focusEffectHint(f, ru); hint != "" {
						lbl += " " + hint
					}
				}
				focusVal := f
				hits = append(hits, PaneHit{
					LineIdx: len(b), X1: 0, X2: w - 1,
					Target: func(mod *Model) tea.Cmd {
						mod.setFocusDirect(focusVal)
						return nil
					},
				})
				b = append(b, style.Render(FitWidth(mark+lbl, w)))
			}
			// v2.23.0 Wave N: Interactive 40-Block Life Rhythm, Moodlets, Wishes/Fear, Vows & Rituals summary (UP-65).
			ar := m.client().QueryAgencyRhythm(m.Lang)
			if ar.CustomRhythmActive {
				rb := ar.RoutineBlocks
				rhyVal := fmt.Sprintf("%d/%d/%d/%d/%d/%d (%d BW) [Y]", rb[0], rb[1], rb[2], rb[3], rb[4], rb[5], ar.RhythmBW)
				rStart := len(b)
				b = append(b, RenderWrappedKV(m.tr("ui.v2230.desk.rhythm"), rhyVal, w, m.Theme.Label, m.Theme.Badge)...)
				for ly := rStart; ly < len(b); ly++ {
					hits = append(hits, PaneHit{
						LineIdx: ly, X1: 0, X2: w - 1,
						Target: func(mod *Model) tea.Cmd { mod.OpenAgencyRhythmModal(2); return nil },
					})
				}
			}
			if len(ar.Moodlets) > 0 {
				var mChips []string
				for _, mc := range ar.Moodlets {
					if len(mChips) >= 3 {
						break
					}
					mChips = append(mChips, fmt.Sprintf("%s(%dm)", mc.Label, mc.MonthsLeft))
				}
				b = append(b, RenderWrappedKV(m.tr("ui.v2230.desk.mood"), strings.Join(mChips, " · "), w, m.Theme.Label, m.Theme.Positive)...)
			}
			if len(ar.Whims) > 0 {
				wStart := len(b)
				b = append(b, RenderWrappedKV(m.tr("ui.v2230.desk.wishes"), ar.Whims[0].Label+" [Y]", w, m.Theme.Label, m.Theme.Value)...)
				for ly := wStart; ly < len(b); ly++ {
					hits = append(hits, PaneHit{
						LineIdx: ly, X1: 0, X2: w - 1,
						Target: func(mod *Model) tea.Cmd { mod.OpenAgencyRhythmModal(0); return nil },
					})
				}
			}
			var activeRituals []string
			for _, r := range ar.Rituals {
				if r.Active {
					activeRituals = append(activeRituals, r.Name)
				}
			}
			if len(activeRituals) > 0 {
				rtStart := len(b)
				b = append(b, RenderWrappedKV(m.tr("ui.v2230.desk.rituals"), strings.Join(activeRituals, ", "), w, m.Theme.Label, m.Theme.Badge)...)
				for ly := rtStart; ly < len(b); ly++ {
					hits = append(hits, PaneHit{
						LineIdx: ly, X1: 0, X2: w - 1,
						Target: func(mod *Model) tea.Cmd { mod.OpenAgencyRhythmModal(3); return nil },
					})
				}
			}
			var activeVows []string
			for _, v := range ar.LifeVows {
				if v.Active {
					activeVows = append(activeVows, fmt.Sprintf("%s (%dm)", v.Name, v.SustainedMonths))
				}
			}
			if len(activeVows) > 0 {
				vStart := len(b)
				b = append(b, RenderWrappedKV(m.tr("ui.v2230.desk.vows"), strings.Join(activeVows, ", "), w, m.Theme.Label, m.Theme.Positive)...)
				for ly := vStart; ly < len(b); ly++ {
					hits = append(hits, PaneHit{
						LineIdx: ly, X1: 0, X2: w - 1,
						Target: func(mod *Model) tea.Cmd { mod.OpenAgencyRhythmModal(1); return nil },
					})
				}
			}
			if ch.AgeYears >= 18 {
				b = append(b, "")
				legIdx := len(b)
				legBtn := ClampLine(m.Theme.Badge.Render("["+m.tr("ui.desk.legal_btn")+"]"), w)
				hits = append(hits, PaneHit{
					LineIdx: legIdx, X1: 0, X2: w - 1,
					Target: func(mod *Model) tea.Cmd { mod.OpenCrimeModal(); return nil },
				})
				b = append(b, legBtn)
			}
			if ch.BucketTotalCount > 0 {
				blIdx := len(b)
				hits = append(hits, PaneHit{
					LineIdx: blIdx, X1: 0, X2: w - 1,
					Target: func(mod *Model) tea.Cmd { mod.OpenBucketListModal(false); return nil },
				})
				b = append(b, RenderWrappedKV(kit.PickLang(ru, "Bucket List", "Цели жизни"),
					fmt.Sprintf("%d/%d · [G]", ch.BucketCompletedCount, ch.BucketTotalCount),
					w, m.Theme.Label, m.Theme.Positive)...)
			}
			if ch.ActiveCivilCasesCount > 0 {
				civIdx := len(b)
				hits = append(hits, PaneHit{
					LineIdx: civIdx, X1: 0, X2: w - 1,
					Target: func(mod *Model) tea.Cmd { mod.OpenCivilCourtModal(); return nil },
				})
				b = append(b, RenderWrappedKV(kit.PickLang(ru, "Civil Docket", "Гражд. суды"),
					fmt.Sprintf("%d/%d · [K]", ch.ActiveCivilCasesCount, sim.MaxActiveCivilCases),
					w, m.Theme.Label, m.Theme.Warning)...)
			}
			if stageKey := onboardingStageKey(ch.LifeStage); stageKey != "" && m.DismissedOnboardingStage != stageKey {
				tipIdx := len(b)
				tipTxt := m.tr("ui.onboarding.stage." + stageKey)
				b = append(b, "", m.Theme.Badge.Render(TruncateTail(tipTxt+" [x]", w, m.Theme.ASCII)))
				sk := stageKey
				hits = append(hits, PaneHit{
					LineIdx: tipIdx + 1, X1: 0, X2: w - 1,
					Target: func(mod *Model) tea.Cmd {
						mod.DismissedOnboardingStage = sk
						return nil
					},
				})
			}
			return b, hits
		}

		body, hits := buildBody(innerW)
		if len(body) > bodyH && innerW >= 8 {
			body, hits = buildBody(innerW - 1)
		}
		rendered, relHits, maxOff, actOff := RenderScrollablePane(ScrollablePane{
			ID:       "desk_char",
			Width:    innerW,
			Height:   bodyH,
			Lines:    body,
			Hits:     hits,
			Offset:   m.paneOffset("desk_char"),
			ShowRail: true,
		}, m.Theme)
		m.setPaneOffset("desk_char", actOff)
		out := append([]string{titleLine}, strings.Split(rendered, "\n")...)
		return out, relHits, maxOff
	}

	// Build separate World News panel inside ScrollablePane.
	buildWorldNewsPanel := func(innerW, innerH int) ([]string, int) {
		titleLine := m.Theme.PanelTitle.Render(TruncateTail(m.Icons.News+m.tr("ui.life.world_news"), innerW, m.Theme.ASCII))
		bodyH := max(innerH-1, 1)
		buildBody := func(w int) []string {
			if len(desk.WorldNews) == 0 {
				return WrapStyledLines(kit.PickLang(ru, "No news for your country or holdings yet (all news on [3] World).", "Новостей по вашей стране и активам пока нет (все — во вкладке [3] Мир)."), w, m.Theme.Muted)
			}
			var b []string
			bul := "• "
			if m.Theme.ASCII {
				bul = "* "
			}
			for _, n := range desk.WorldNews {
				dateShort := n.Date
				if idx := strings.Index(dateShort, " "); idx > 0 {
					dateShort = dateShort[:idx]
				}
				b = append(b, RenderWrappedBullet(bul, dateShort+" · "+n.Text, w, m.Theme.Badge, m.Theme.Muted)...)
			}
			return b
		}
		body := buildBody(innerW)
		if len(body) > bodyH && innerW >= 8 {
			body = buildBody(innerW - 1)
		}
		rendered, _, maxOff, actOff := RenderScrollablePane(ScrollablePane{
			ID:       "desk_news",
			Width:    innerW,
			Height:   bodyH,
			Lines:    body,
			Offset:   m.paneOffset("desk_news"),
			ShowRail: true,
		}, m.Theme)
		m.setPaneOffset("desk_news", actOff)
		return append([]string{titleLine}, strings.Split(rendered, "\n")...), maxOff
	}

	// Build Centerpiece Storytelling Life Feed + Clickable Multi-Choice Opportunities panel.
	type rightHitRect struct {
		relY   int
		xStart int
		xEnd   int
		action func(*Model) tea.Cmd
	}
	var rightHits []rightHitRect
	type storyPaneMeta struct {
		relY, height, maxOff int
	}
	var storyMeta storyPaneMeta
	buildStoryAndOpps := func(innerW, innerH int) []string {
		graphHint := "[" + m.tr("ui.hud.graph_btn") + " · J]"
		if innerW < 56 {
			graphHint = kit.PickLang(ru, "[Graph · J]", "[График · J]")
		}
		var hdr string
		if compact {
			storyTitle := m.tr("ui.life.journal")
			newsBtn := "[N: " + m.tr("ui.life.world_news") + "]"
			bookBtn := m.tr("ui.life.book_compact_hint")
			if m.ShowBookMode && !m.CompactShowNews {
				storyTitle = m.tr("ui.life.book")
			}
			if m.CompactShowNews {
				storyTitle = m.tr("ui.life.world_news")
				newsBtn = "[N: " + m.tr("ui.life.journal") + "]"
			}
			rightTools := m.Theme.Badge.Render(bookBtn) + " " + m.Theme.Badge.Render(newsBtn) + " " + m.Theme.Badge.Render(graphHint)
			hdr = m.Theme.JoinLeftRight(m.Theme.PanelTitle.Render(storyTitle), rightTools, innerW)
			gw := ansi.StringWidth(graphHint)
			nw := ansi.StringWidth(newsBtn)
			bw := ansi.StringWidth(bookBtn)
			rightHits = append(rightHits,
				rightHitRect{
					relY:   0,
					xStart: max(innerW-gw-1-nw-1-bw, 0),
					xEnd:   max(innerW-gw-1-nw-2, 0),
					action: func(mod *Model) tea.Cmd {
						mod.CompactShowNews = false
						mod.ToggleBookMode()
						return nil
					},
				},
				rightHitRect{
					relY:   0,
					xStart: max(innerW-gw-nw-1, 0),
					xEnd:   max(innerW-gw-2, 0),
					action: func(mod *Model) tea.Cmd {
						mod.CompactShowNews = !mod.CompactShowNews
						mod.JournalScroll = 0
						mod.setPaneOffset("desk_story", 0)
						return nil
					},
				},
				rightHitRect{
					relY:   0,
					xStart: max(innerW-gw, 0),
					xEnd:   innerW - 1,
					action: func(mod *Model) tea.Cmd {
						mod.OpenJournalGraph()
						return nil
					},
				},
			)
		} else {
			storyTitle := m.tr("ui.life.journal")
			if m.ShowBookMode {
				storyTitle = m.tr("ui.life.book")
			}
			bookBtn := m.tr("ui.life.book_hint")
			if innerW < 56 {
				bookBtn = m.tr("ui.life.book_compact_hint")
			}
			rightTools := m.Theme.Badge.Render(bookBtn) + " " + m.Theme.Badge.Render(graphHint)
			hdr = joinLeftRightOpt(
				m.Theme.PanelTitle.Render(storyTitle),
				rightTools,
				innerW,
				m.Theme.ASCII,
			)
			gw := ansi.StringWidth(graphHint)
			bw := ansi.StringWidth(bookBtn)
			bookStart := max(innerW-gw-1-bw, 0)
			bookEnd := max(innerW-gw-2, bookStart)
			rightHits = append(rightHits,
				rightHitRect{
					relY:   0,
					xStart: bookStart,
					xEnd:   bookEnd,
					action: func(mod *Model) tea.Cmd {
						mod.ToggleBookMode()
						return nil
					},
				},
				rightHitRect{
					relY:   0,
					xStart: max(innerW-gw, 0),
					xEnd:   innerW - 1,
					action: func(mod *Model) tea.Cmd {
						mod.OpenJournalGraph()
						return nil
					},
				},
			)
		}

		// Build unified Opportunities Dock: Minimized Modals first, then non-duplicate active Opportunities.
		minOppIDs := make(map[string]bool, len(m.MinimizedModals))
		for _, mm := range m.MinimizedModals {
			if mm.Kind == MinimizedOpportunity && mm.RefID != "" {
				minOppIDs[mm.RefID] = true
			}
		}
		var dockOpps []sim.OpportunityRow
		for _, o := range desk.Opportunities {
			if !minOppIDs[o.ID] {
				dockOpps = append(dockOpps, o)
			}
		}
		totalDock := len(m.MinimizedModals) + len(dockOpps)

		// Reserve space at bottom for real persisted ActiveProcesses (UP-68) + Opportunities Dock (auto-hidden when 0 items!).
		activeProcs := m.queryActiveProcesses()
		queueReserve := 0
		if len(activeProcs) > 0 {
			queueReserve = min(len(activeProcs), 3) + 2
		}
		oppReserve := 0
		if totalDock > 0 {
			oppReserve = min(totalDock+2, 7)
			if compact {
				oppReserve = min(totalDock+2, 5)
			}
		}
		if compact && len(activeProcs) > 0 {
			queueReserve = min(len(activeProcs), 2) + 1
		}

		lines := []string{ClampLine(hdr, innerW)}
		if desk.LockedByIntr {
			lines = append(lines, m.Theme.Critical.Render(FitWidth(m.tr("ui.interrupt.locked_banner"), max(innerW-2, 16))))
		}
		if bannerTxt, isCrit := m.activeRegimeBannerText(hud, ch); bannerTxt != "" {
			bSt := m.Theme.Warning
			if isCrit {
				bSt = m.Theme.Critical
			}
			lines = append(lines, WrapStyledLines(bannerTxt, innerW, bSt)...)
		}

		feedItems := desk.Chronicle
		var pageView sim.ChroniclePageView
		const chronPageSize = 25
		hasPager := false
		showFilterStrip := !m.ShowBookMode && (!compact || !m.CompactShowNews) && m.client() != nil
		if showFilterStrip {
			catBarRelY := len(lines)
			type catChip struct {
				id    string
				label string
			}
			cats := []catChip{
				{"", kit.PickLang(ru, "All", "Все")},
				{"career", kit.PickLang(ru, "Career", "Карьера")},
				{"finance", kit.PickLang(ru, "Money", "Деньги")},
				{"family", kit.PickLang(ru, "Family", "Семья")},
				{"health", kit.PickLang(ru, "Health", "Здоровье")},
				{"world", kit.PickLang(ru, "World", "Мир")},
			}
			if innerW < 54 {
				cats = []catChip{
					{"", kit.PickLang(ru, "All", "Все")},
					{"career", kit.PickLang(ru, "Job", "Дело")},
					{"finance", kit.PickLang(ru, "Cash", "Финансы")},
					{"family", kit.PickLang(ru, "Fam", "Семья")},
					{"health", kit.PickLang(ru, "Vit", "Здор.")},
					{"world", kit.PickLang(ru, "Wld", "Мир")},
				}
			}
			var barParts []string
			prefixChip := "[H] "
			cx := ansi.StringWidth(prefixChip)
			barParts = append(barParts, m.Theme.Muted.Render(prefixChip))
			for i, cc := range cats {
				if i > 0 {
					barParts = append(barParts, m.Theme.Muted.Render(" "))
					cx++
				}
				lbl := cc.label
				st := m.Theme.Muted
				if m.ChronicleCategory == cc.id {
					lbl = "[" + cc.label + "]"
					st = m.Theme.Badge
				}
				cw := ansi.StringWidth(lbl)
				catID := cc.id
				if cx < innerW {
					rightHits = append(rightHits, rightHitRect{
						relY:   catBarRelY,
						xStart: cx,
						xEnd:   min(cx+cw-1, innerW-1),
						action: func(mod *Model) tea.Cmd {
							mod.ChronicleCategory = catID
							mod.ChroniclePageOffset = 0
							mod.ChronicleCursor = 0
							mod.JournalScroll = 0
							mod.setPaneOffset("desk_story", 0)
							return nil
						},
					})
				}
				barParts = append(barParts, st.Render(lbl))
				cx += cw
			}
			starChip := m.tr("ui.v2232.star_chip")
			noteChip := m.tr("ui.v2232.note_chip")
			if cx+1+ansi.StringWidth(starChip) <= innerW {
				barParts = append(barParts, m.Theme.Muted.Render(" "))
				cx++
				sw := ansi.StringWidth(starChip)
				rightHits = append(rightHits, rightHitRect{
					relY:   catBarRelY,
					xStart: cx,
					xEnd:   min(cx+sw-1, innerW-1),
					action: func(mod *Model) tea.Cmd {
						mod.ToggleStarSelectedChronicle()
						return nil
					},
				})
				barParts = append(barParts, m.Theme.Badge.Render(starChip))
				cx += sw
			}
			if cx+1+ansi.StringWidth(noteChip) <= innerW {
				barParts = append(barParts, m.Theme.Muted.Render(" "))
				cx++
				nw := ansi.StringWidth(noteChip)
				rightHits = append(rightHits, rightHitRect{
					relY:   catBarRelY,
					xStart: cx,
					xEnd:   min(cx+nw-1, innerW-1),
					action: func(mod *Model) tea.Cmd {
						mod.OpenNotePrompt()
						return nil
					},
				})
				barParts = append(barParts, m.Theme.Badge.Render(noteChip))
			}
			lines = append(lines, ClampLine(strings.Join(barParts, ""), innerW))
			if m.NotePromptActive {
				noteBar := fmt.Sprintf("%s %s_ [Enter/Esc]",
					m.tr("ui.v2232.note_prefix"),
					m.NotePromptInput)
				lines = append(lines, m.Theme.Selected.Render(FitWidth(TruncateTail(noteBar, innerW, m.Theme.ASCII), innerW)))
			}

			pageView = m.client().QueryChroniclePage(m.Lang, m.ChronicleCategory, m.ChroniclePageOffset, chronPageSize)
			if pageView.TotalCount > 0 && m.ChroniclePageOffset >= pageView.TotalCount {
				lastOff := ((pageView.TotalCount - 1) / chronPageSize) * chronPageSize
				m.ChroniclePageOffset = lastOff
				pageView = m.client().QueryChroniclePage(m.Lang, m.ChronicleCategory, lastOff, chronPageSize)
			}
			feedItems = pageView.Rows
			hasPager = pageView.TotalCount > chronPageSize
		}
		emptyMsg := kit.PickLang(ru, "Your story begins now — press [Space] to let time flow.", "Ваша история начинается — нажмите [Space], чтобы запустить время.")
		if showFilterStrip && m.ChronicleCategory != "" {
			emptyMsg = kit.PickLang(ru, "No entries in this category yet.", "В этой категории пока нет записей.")
		}
		if compact && m.CompactShowNews {
			feedItems = desk.WorldNews
			emptyMsg = kit.PickLang(ru, "No news for your country or holdings yet (all news on [3] World).", "Новостей по вашей стране и активам пока нет (все — во вкладке [3] Мир).")
		}

		pagerReserve := 0
		if hasPager {
			pagerReserve = 1
		}
		feedBudget := max(innerH-len(lines)-oppReserve-queueReserve-pagerReserve, 3)
		buildFeed := func(w int) []string {
			if m.ShowBookMode && (!compact || !m.CompactShowNews) {
				book := m.cachedLifeBook()
				if len(book.Chapters) == 0 {
					return WrapStyledLines(m.tr("ui.book.empty"), w, m.Theme.Muted)
				}
				m.BookChapterIdx = kit.ClampInt(m.BookChapterIdx, 0, len(book.Chapters)-1)
				ch := book.Chapters[m.BookChapterIdx]
				var bLines []string
				chHdr := fmt.Sprintf("%s %d/%d · %s (%d–%d)", kit.PickLang(ru, "Chapter", "Глава"), ch.Number, len(book.Chapters), ch.Title, ch.StartYear, ch.EndYear)
				bLines = append(bLines, WrapStyledLines(chHdr, w, m.Theme.SectionHeader)...)
				bLines = append(bLines, "")
				for _, p := range ch.Paragraphs {
					toneMark := ""
					style := m.Theme.Value
					switch {
					case p.IsBridge:
						style = m.Theme.Muted
					case p.Tone == "good":
						toneMark = m.Icons.Good
						style = m.Theme.Positive
					case p.Tone == "bad":
						toneMark = m.Icons.Bad
						style = m.Theme.Negative
					}
					if toneMark != "" {
						bLines = append(bLines, RenderWrappedBullet(toneMark, p.Text, w, style, style)...)
					} else {
						bLines = append(bLines, WrapStyledLines(p.Text, w, style)...)
					}
					bLines = append(bLines, "")
				}
				if m.BookChapterIdx == len(book.Chapters)-1 && book.Epilogue != "" {
					bLines = append(bLines, WrapStyledLines(book.Epilogue, w, m.Theme.Muted)...)
					bLines = append(bLines, "")
				}
				bLines = append(bLines, WrapStyledLines(m.tr("ui.book.desk_footer"), w, m.Theme.Footer)...)
				return bLines
			}
			if len(feedItems) == 0 {
				return WrapStyledLines(emptyMsg, w, m.Theme.Muted)
			}
			var fLines []string
			innerFeedW := max(w-2, 10)
			var pageSeqs []uint64
			starredSet := make(map[uint64]bool)
			if showFilterStrip {
				pageSeqs = m.chroniclePageSeqs(m.ChronicleCategory, m.ChroniclePageOffset, chronPageSize)
				for _, sq := range m.starredChronicleSeqs() {
					starredSet[sq] = true
				}
				if len(feedItems) > 0 {
					m.ChronicleCursor = kit.ClampInt(m.ChronicleCursor, 0, len(feedItems)-1)
				}
			}
			for rowIdx, c := range feedItems {
				tag := canonicalDomainLabel(c.Domain, c.Category, ru)
				rail, railStyle, style, toneMark := chronicleCellStyle(c, m.Theme, m.Icons)
				starMark := ""
				if rowIdx < len(pageSeqs) && starredSet[pageSeqs[rowIdx]] {
					starMark = "★ "
					if m.Theme.ASCII {
						starMark = "* "
					}
				}
				curMark := ""
				if showFilterStrip && rowIdx == m.ChronicleCursor && len(feedItems) > 0 {
					curMark = "▸ "
					if m.Theme.ASCII {
						curMark = "> "
					}
				}
				prefix := fmt.Sprintf("%s%s%s%s · %s — ", curMark, starMark, toneMark, c.Date, tag)
				for _, line := range RenderWrappedBullet(prefix, c.Text, innerFeedW, style, style) {
					fLines = append(fLines, ClampLine(railStyle.Render(rail)+line, w))
				}
				if c.Cause != "" {
					for _, line := range RenderWrappedBullet(" ", c.Cause, innerFeedW, m.Theme.Muted, m.Theme.Muted) {
						fLines = append(fLines, ClampLine(railStyle.Render(rail)+line, w))
					}
				}
			}
			return fLines
		}

		feedLines := buildFeed(innerW)
		if len(feedLines) > feedBudget && innerW >= 8 {
			feedLines = buildFeed(innerW - 1)
		}
		// Keep m.JournalScroll aligned with ScrollablePane("desk_story").
		reqOff := m.JournalScroll
		if off, ok := m.PaneScroll["desk_story"]; ok && off != reqOff && m.ActiveTab == TabDesk {
			// Preserve whichever was updated most recently (scrollPane updates PaneScroll & JournalScroll).
			_ = off
		}
		feedRendered, _, feedMaxOff, feedActOff := RenderScrollablePane(ScrollablePane{
			ID:       "desk_story",
			Width:    innerW,
			Height:   feedBudget,
			Lines:    feedLines,
			Offset:   reqOff,
			ShowRail: true,
		}, m.Theme)
		m.JournalScroll = feedActOff
		m.setPaneOffset("desk_story", feedActOff)
		storyMeta = storyPaneMeta{relY: len(lines), height: feedBudget, maxOff: feedMaxOff}
		lines = append(lines, strings.Split(feedRendered, "\n")...)
		if hasPager {
			curPage := (m.ChroniclePageOffset / chronPageSize) + 1
			totalPages := (pageView.TotalCount + chronPageSize - 1) / chronPageSize
			prevBtn := "[<]"
			nextBtn := "[>]"
			pageInfo := fmt.Sprintf(kit.PickLang(ru, "Page %d/%d (%d)", "Стр. %d/%d (%d)"), curPage, totalPages, pageView.TotalCount)
			pRelY := len(lines)
			prevSt := m.Theme.Badge
			if m.ChroniclePageOffset <= 0 {
				prevSt = m.Theme.Locked
			} else {
				rightHits = append(rightHits, rightHitRect{
					relY: pRelY, xStart: 0, xEnd: ansi.StringWidth(prevBtn) - 1,
					action: func(mod *Model) tea.Cmd {
						mod.ChroniclePageOffset = max(mod.ChroniclePageOffset-chronPageSize, 0)
						mod.JournalScroll = 0
						mod.setPaneOffset("desk_story", 0)
						return nil
					},
				})
			}
			infoX := ansi.StringWidth(prevBtn) + 1
			nextX := infoX + ansi.StringWidth(pageInfo) + 1
			nextSt := m.Theme.Badge
			if m.ChroniclePageOffset+chronPageSize >= pageView.TotalCount {
				nextSt = m.Theme.Locked
			} else if nextX < innerW {
				rightHits = append(rightHits, rightHitRect{
					relY: pRelY, xStart: nextX, xEnd: min(nextX+ansi.StringWidth(nextBtn)-1, innerW-1),
					action: func(mod *Model) tea.Cmd {
						if mod.ChroniclePageOffset+chronPageSize < pageView.TotalCount {
							mod.ChroniclePageOffset += chronPageSize
							mod.JournalScroll = 0
							mod.setPaneOffset("desk_story", 0)
						}
						return nil
					},
				})
			}
			lines = append(lines, ClampLine(prevSt.Render(prevBtn)+" "+m.Theme.Muted.Render(pageInfo)+" "+nextSt.Render(nextBtn), innerW))
		}

		// Pad down to queue/opportunities cleanly so they stay anchored at bottom.
		for len(lines) < innerH-oppReserve-queueReserve {
			lines = append(lines, "")
		}

		// Real Persisted In-Progress Processes Strip (UP-68: click or press [O] to inspect/cancel).
		if len(activeProcs) > 0 && len(lines) < innerH-oppReserve {
			if !compact {
				lines = append(lines, m.Theme.RuleLine(innerW))
			}
			qTitle := fmt.Sprintf("%s%s (%d) — %s",
				m.Icons.Queue,
				kit.PickLang(ru, "In Progress", "В процессе"),
				len(activeProcs),
				kit.PickLang(ru, "[O] / click to view", "[O] / клик — открыть"))
			if len(lines) < innerH-oppReserve {
				lines = append(lines, m.Theme.PanelTitle.Render(FitWidth(qTitle, innerW)))
			}
			maxShow := 3
			if compact {
				maxShow = 2
			}
			for pi := 0; pi < len(activeProcs) && pi < maxShow && len(lines) < innerH-oppReserve; pi++ {
				pr := activeProcs[pi]
				progTxt := fmt.Sprintf("%d/%d%s", pr.MonthsElapsed, max(pr.MonthsTotal, 1), kit.PickLang(ru, "m", "м"))
				if pr.ETADate != "" && !compact {
					progTxt += " · " + pr.ETADate
				}
				row := FitWidth(fmt.Sprintf("  %d. %s (%s)", pi+1, pr.Title, progTxt), innerW)
				idxCopy := pi
				rightHits = append(rightHits, rightHitRect{
					relY:   len(lines),
					xStart: 0,
					xEnd:   innerW - 1,
					action: func(mod *Model) tea.Cmd {
						mod.ActiveProcCursor = idxCopy
						mod.OpenActiveProcessesModal()
						return nil
					},
				})
				lines = append(lines, m.Theme.Badge.Render(row))
			}
		}

		// Opportunities & Minimized Decisions Dock (strictly auto-hidden when 0 minimized modals AND 0 active opportunities!).
		if totalDock > 0 {
			if len(lines) < innerH {
				lines = append(lines, m.Theme.RuleLine(innerW))
			}
			if len(lines) < innerH {
				oppTitle := fmt.Sprintf("%s%s (%d)", m.Icons.Opp, m.tr("ui.life.opps"), totalDock)
				if len(m.MinimizedModals) > 0 {
					oppTitle += fmt.Sprintf(" · [%s: %d]", m.tr("ui.dock.paused_badge"), len(m.MinimizedModals))
				}
				lines = append(lines, m.Theme.PanelTitle.Render(FitWidth(oppTitle, innerW)))
			}
			m.DeskCursor = kit.ClampInt(m.DeskCursor, 0, totalDock-1)
			resumeTag := m.tr("ui.dock.resume_hint")
			pausedTag := m.tr("ui.dock.paused_badge")
			for mi, mm := range m.MinimizedModals {
				if len(lines) >= innerH {
					break
				}
				prefix := "  "
				if mi == m.DeskCursor {
					prefix = "> "
				}
				mTitle := mm.TitleEN
				if ru && mm.TitleRU != "" {
					mTitle = mm.TitleRU
				}
				leftPart := fmt.Sprintf("%s[%s] %s", prefix, pausedTag, mTitle)
				row := FitWidth(joinLeftRightOpt(leftPart, resumeTag, innerW, m.Theme.ASCII), innerW)
				idxCopy := mi
				rightHits = append(rightHits, rightHitRect{
					relY:   len(lines),
					xStart: 0,
					xEnd:   innerW - 1,
					action: func(mod *Model) tea.Cmd {
						mod.DeskCursor = idxCopy
						mod.ReopenMinimizedModal(idxCopy)
						return nil
					},
				})
				if mi == m.DeskCursor {
					lines = append(lines, m.Theme.Selected.Render(row))
				} else {
					lines = append(lines, m.Theme.Warning.Render(row))
				}
			}
			for oi, o := range dockOpps {
				if len(lines) >= innerH {
					break
				}
				dockIdx := len(m.MinimizedModals) + oi
				prefix := "  "
				if dockIdx == m.DeskCursor && !desk.LockedByIntr {
					prefix = "> "
				}
				pin := ""
				if o.Pinned {
					pin = m.Icons.Pin
				}
				tag := o.KindLabel
				if o.CategoryLabel != "" && o.TierLabel != "" {
					tag = o.CategoryLabel + " · " + o.TierLabel
				}
				leftPart := fmt.Sprintf("%s%s[%s] %s", prefix, pin, tag, o.Title)
				rightPart := fmt.Sprintf("%s · %s", o.PriceText, sim.FormatHumanDuration(int(o.ExpiresIn), m.Lang))
				row := FitWidth(joinLeftRightOpt(leftPart, rightPart, innerW, m.Theme.ASCII), innerW)

				oppID := o.ID
				idxCopy := dockIdx
				rightHits = append(rightHits, rightHitRect{
					relY:   len(lines),
					xStart: 0,
					xEnd:   innerW - 1,
					action: func(mod *Model) tea.Cmd {
						mod.DeskCursor = idxCopy
						if len(mod.stateSummary().PendingInterrupts) > 0 {
							mod.Playing = false
							mod.openModal("interrupt")
							return nil
						}
						mod.OpenOpportunityModal(oppID)
						return nil
					},
				})
				switch {
				case desk.LockedByIntr:
					lines = append(lines, m.Theme.Locked.Render(row))
				case dockIdx == m.DeskCursor:
					lines = append(lines, m.Theme.Selected.Render(row))
				default:
					lines = append(lines, m.Theme.Value.Render(row))
				}
			}
		}
		if len(lines) > innerH {
			lines = lines[:innerH]
		}
		return lines
	}

	const bodyTopY = 3
	if compact {
		// Compact 80x24: concise 2-line Character Summary strip + Story & Opportunities box!
		summary1 := fmt.Sprintf("%s · %s · %s, %s · %s", ch.FullName, ch.Nationality, ch.ResidenceCityName, ch.ResidenceCountryName, occupationText())
		focusPill := fmt.Sprintf("[%s: %s]", kit.PickLang(ru, "Focus", "Фокус"), hud.FocusText)
		m.addHit(width-ansi.StringWidth(focusPill)-1, bodyTopY+1, width-1, bodyTopY+1, func(mod *Model) tea.Cmd {
			mod.cycleFocus()
			return nil
		})
		budgetTxt := kit.PickLang(ru, "Family support (under 18)", "На обеспечении семьи (до 18)")
		if ch.AgeYears >= 18 {
			cf := m.cachedCashflow()
			budgetTxt = fmt.Sprintf("%s %s · %s -%s · %s %s",
				kit.PickLang(ru, "Income", "Доход"), m.formatMoney(cf.TotalGrossInflow, hud.CashCurrency),
				kit.PickLang(ru, "Outflow", "Расход"), m.formatMoney(cf.TotalOutflow, hud.CashCurrency),
				kit.PickLang(ru, "Net", "Итог"), m.formatMoney(cf.NetMonthlySurplus, hud.CashCurrency))
		}
		topStrip := m.Theme.PaintChromeLine(ClampLine(m.Theme.CharName.Render(TruncateTail(summary1, width, m.Theme.ASCII)), width), width) + "\n" +
			m.Theme.PaintChromeLine(joinLeftRightOpt(m.Theme.Muted.Render(budgetTxt), m.Theme.Badge.Render(focusPill), width, m.Theme.ASCII), width)

		boxH := max(bodyHeight-4, 6)
		innerW := max(width-4, 24)
		storyLines := buildStoryAndOpps(innerW, boxH)
		m.registerPaneRect("desk_story", 2, bodyTopY+3+storyMeta.relY, min(2+innerW-1, width-3), bodyTopY+3+storyMeta.relY+storyMeta.height-1, storyMeta.maxOff)
		for _, rh := range rightHits {
			y := bodyTopY + 3 + rh.relY // 2 strip lines + 1 box top border
			m.addHit(2+rh.xStart, y, min(2+rh.xEnd, width-3), y, rh.action)
		}
		storyBox := m.Theme.RenderPanel(width-2, boxH, strings.Join(storyLines, "\n"))
		return topStrip + "\n" + storyBox
	}

	leftW := width * 37 / 100
	if leftW < 36 {
		leftW = 36
	}
	rightW := width - leftW - 1
	if rightW < 42 {
		rightW = 42
		leftW = width - rightW - 1
	}
	innerH := max(bodyHeight-2, 6)

	// Split left column into Character Profile + Focus (top box) and separate World News (bottom box).
	charInnerH := 25
	if ch.AgeYears < 18 {
		charInnerH = 18
	}
	if charInnerH > innerH-5 {
		charInnerH = max(innerH-5, 10)
	}
	newsInnerH := max(bodyHeight-4-charInnerH, 3)

	charLines, charHits, charMaxOff := buildCharacterPanel(leftW-4, charInnerH)
	newsLines, newsMaxOff := buildWorldNewsPanel(leftW-4, newsInnerH)
	rightLines := buildStoryAndOpps(rightW-4, innerH)

	// Register pane hits (origin Y = bodyTopY+2 since title row is at bodyTopY+1).
	if !m.ShowDrawer && leftW-4 >= 24 {
		drawerBtnW := ansi.StringWidth(kit.PickLang(ru, "[I: Drawer]", "[I: Детали]"))
		btnX1 := max(2+(leftW-4)-drawerBtnW, 2)
		btnX2 := min(leftW-3, 2+(leftW-4)-1)
		m.addHit(btnX1, bodyTopY+1, btnX2, bodyTopY+1, func(mod *Model) tea.Cmd {
			mod.ShowDrawer = !mod.ShowDrawer
			return nil
		})
	}
	m.registerPaneHits(2, bodyTopY+2, charHits)
	m.registerPaneRect("desk_char", 2, bodyTopY+2, leftW-3, bodyTopY+1+charInnerH, charMaxOff)
	newsBodyStartY := bodyTopY + charInnerH + 4
	m.registerPaneRect("desk_news", 2, newsBodyStartY, leftW-3, newsBodyStartY+max(newsInnerH-2, 0), newsMaxOff)
	m.registerPaneRect("desk_story", leftW+3, bodyTopY+1+storyMeta.relY, width-3, bodyTopY+storyMeta.relY+storyMeta.height, storyMeta.maxOff)

	for _, rh := range rightHits {
		y := bodyTopY + 1 + rh.relY
		m.addHit(leftW+3+rh.xStart, y, min(leftW+3+rh.xEnd, width-3), y, rh.action)
	}

	charBox := m.Theme.RenderPanel(leftW-2, charInnerH, strings.Join(charLines, "\n"))
	newsBox := m.Theme.RenderPanel(leftW-2, newsInnerH, strings.Join(newsLines, "\n"))
	leftCol := lipgloss.JoinVertical(lipgloss.Left, charBox, newsBox)
	rightBox := m.Theme.RenderPanel(rightW-2, innerH, strings.Join(rightLines, "\n"))
	return lipgloss.JoinHorizontal(lipgloss.Top, leftCol, " ", rightBox)
}

func focusEffectHint(f kernel.FocusMode, ru bool) string {
	switch f {
	case kernel.FocusRecover:
		return kit.PickLang(ru, "(-stress, +health)", "(-стресс, +здоровье)")
	case kernel.FocusUpskill:
		return kit.PickLang(ru, "(+edu, +stress)", "(+обр., +стресс)")
	case kernel.FocusGrindCareer:
		return kit.PickLang(ru, "(+career, +stress)", "(+карьера, +стресс)")
	case kernel.FocusNetwork:
		return kit.PickLang(ru, "(+rep, +friends)", "(+реп., +друзья)")
	case kernel.FocusScoutDeals:
		return kit.PickLang(ru, "(+offers, +stress)", "(+офферы, +стресс)")
	default:
		return ""
	}
}

func humanCategoryLabel(cat string, ru bool) string {
	return canonicalDomainLabel("", cat, ru)
}

func formatActorIdentitySummary(ch sim.CharacterView) string {
	var parts []string
	if ch.GenderLabel != "" {
		parts = append(parts, ch.GenderLabel)
	} else if ch.BioSexLabel != "" {
		parts = append(parts, ch.BioSexLabel)
	}
	if ch.OrientationLabel != "" {
		parts = append(parts, ch.OrientationLabel)
	}
	return strings.Join(parts, " · ")
}

func onboardingStageKey(lifeStage string) string {
	switch strings.ToLower(strings.TrimSpace(lifeStage)) {
	case "early_childhood", "infancy":
		return "early_childhood"
	case "childhood", "school_age", "adolescence", "teen":
		return "school_age"
	case "young_adult":
		return "young_adult"
	case "adult", "adulthood", "midlife":
		return "adulthood"
	case "senior", "elder", "retirement":
		return "retirement"
	default:
		return ""
	}
}
