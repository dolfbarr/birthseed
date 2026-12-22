package sim

import (
	"fmt"
	"strings"

	"birthseed/internal/kernel"
)

func formatItemCategoryLabel(cat string, ru bool) string {
	switch cat {
	case "gear":
		if ru {
			return "Техника"
		}
		return "Gear"
	case "transport":
		if ru {
			return "Транспорт"
		}
		return "Transport"
	case "health":
		if ru {
			return "Здоровье"
		}
		return "Health"
	case "legal":
		if ru {
			return "Право"
		}
		return "Legal"
	case "credential":
		if ru {
			return "Лицензия"
		}
		return "Credential"
	case "luxury":
		if ru {
			return "Статус"
		}
		return "Luxury"
	case "utility":
		if ru {
			return "Дом"
		}
		return "Home"
	default:
		if ru {
			return "Вещь"
		}
		return "Item"
	}
}

func formatItemBonusesText(def kernel.ItemDef, ru bool) string {
	var parts []string
	ef := def.Effects
	addPct := func(val float64, enFmt, ruFmt string) {
		if val == 0 {
			return
		}
		if ru {
			parts = append(parts, fmt.Sprintf(ruFmt, val*100))
		} else {
			parts = append(parts, fmt.Sprintf(enFmt, val*100))
		}
	}
	if ef.StudyRateBonus > 0 {
		addPct(ef.StudyRateBonus, "+%.0f%% Study", "+%.0f%% Учёба")
	}
	if ef.WorkPerfMonthly > 0 {
		if ru {
			parts = append(parts, fmt.Sprintf("+%.1f/мес. эфф.", ef.WorkPerfMonthly))
		} else {
			parts = append(parts, fmt.Sprintf("+%.1f Perf/mo", ef.WorkPerfMonthly))
		}
	}
	if ef.FreelanceYieldBonus > 0 {
		addPct(ef.FreelanceYieldBonus, "+%.0f%% Freelance", "+%.0f%% Фриланс")
	}
	if ef.RemoteInterviewAdd > 0 {
		addPct(ef.RemoteInterviewAdd, "+%.0f%% Remote Odds", "+%.0f%% Удал. оффер")
	}
	if ef.CommuteBWSave > 0 {
		if ru {
			parts = append(parts, fmt.Sprintf("-%d нагр. путь", ef.CommuteBWSave))
		} else {
			parts = append(parts, fmt.Sprintf("-%d Load Commute", ef.CommuteBWSave))
		}
	}
	if ef.RemoteBWSave > 0 {
		if ru {
			parts = append(parts, fmt.Sprintf("-%d нагр. дом", ef.RemoteBWSave))
		} else {
			parts = append(parts, fmt.Sprintf("-%d Load Work/Study", ef.RemoteBWSave))
		}
	}
	if ef.AmbientStressOffset < 0 {
		if ru {
			parts = append(parts, fmt.Sprintf("%.1f Стресс", ef.AmbientStressOffset))
		} else {
			parts = append(parts, fmt.Sprintf("%.1f Stress", ef.AmbientStressOffset))
		}
	}
	if ef.FoodLivingDiscount > 0 {
		addPct(ef.FoodLivingDiscount, "-%.0f%% Food", "-%.0f%% Еда")
	}
	if ef.UtilLivingDiscount > 0 {
		addPct(ef.UtilLivingDiscount, "-%.0f%% Utilities", "-%.0f%% ЖКУ")
	}
	if ef.MedicalCostDiscount > 0 {
		addPct(ef.MedicalCostDiscount, "-%.0f%% Med Costs", "-%.0f%% Мед. расходы")
	}
	if ef.HealthRegenMonthly > 0 {
		if ru {
			parts = append(parts, fmt.Sprintf("+%.2f Здор./мес.", ef.HealthRegenMonthly))
		} else {
			parts = append(parts, fmt.Sprintf("+%.2f Health/mo", ef.HealthRegenMonthly))
		}
	}
	if ef.FriendDecayDiscount > 0 {
		addPct(ef.FriendDecayDiscount, "-%.0f%% Social Decay", "-%.0f%% Спад связей")
	}
	if ef.HobbySpeedBonus > 0 {
		addPct(ef.HobbySpeedBonus, "+%.0f%% Hobby Skill", "+%.0f%% Навык хобби")
	}
	if ef.ResearchOddsBonus > 0 {
		addPct(ef.ResearchOddsBonus, "+%.0f%% Research", "+%.0f%% Наука")
	}
	if ef.ExamPassOneShotEdu > 0 {
		if ru {
			parts = append(parts, fmt.Sprintf("+%.1f Обр. (разово)", ef.ExamPassOneShotEdu))
		} else {
			parts = append(parts, fmt.Sprintf("+%.1f Base Edu", ef.ExamPassOneShotEdu))
		}
	}
	if ef.NetworkingBonus > 0 {
		addPct(ef.NetworkingBonus, "+%.0f%% Network", "+%.0f%% Нетворк")
	}
	if ef.StartupCostDiscount > 0 {
		addPct(ef.StartupCostDiscount, "-%.0f%% Startup", "-%.0f%% Стартап")
	}
	if ef.AuditPenaltyDiscount > 0 {
		addPct(ef.AuditPenaltyDiscount, "-%.0f%% Audit Fee", "-%.0f%% Штраф ФНС")
	}
	if ef.DomesticBWSave > 0 {
		if ru {
			parts = append(parts, fmt.Sprintf("-%d нагр. быт", ef.DomesticBWSave))
		} else {
			parts = append(parts, fmt.Sprintf("-%d Load Home", ef.DomesticBWSave))
		}
	}
	if ef.CrimeHazardDiscount > 0 {
		addPct(ef.CrimeHazardDiscount, "-%.0f%% Crime Risk", "-%.0f%% Риск угроз")
	}
	if ef.TravelLDRStressExempt {
		if ru {
			parts = append(parts, "Без стресса от перелётов")
		} else {
			parts = append(parts, "No Travel/LDR Stress")
		}
	}
	if ef.WealthYieldBonusBps > 0 {
		pct := float64(ef.WealthYieldBonusBps) / 100.0
		if ru {
			parts = append(parts, fmt.Sprintf("+%.2f%% Дох. капитала", pct))
		} else {
			parts = append(parts, fmt.Sprintf("+%.2f%% Wealth Yield", pct))
		}
	}
	if def.AppreciationPerMonth > 0 {
		pct := def.AppreciationPerMonth * 100.0
		if ru {
			parts = append(parts, fmt.Sprintf("+%.1f%%/мес. Рост цены", pct))
		} else {
			parts = append(parts, fmt.Sprintf("+%.1f%%/mo Value", pct))
		}
	}
	for _, m := range def.GrantedModifiers {
		lbl := string(m.Stat)
		switch m.Stat {
		case "core:stat:education":
			lbl = "Education"
			if ru {
				lbl = "Образование"
			}
		case "core:stat:reputation":
			lbl = "Reputation"
			if ru {
				lbl = "Репутация"
			}
		case "core:stat:health":
			lbl = "Health"
			if ru {
				lbl = "Здоровье"
			}
		case "core:stat:stress":
			lbl = "Stress"
			if ru {
				lbl = "Стресс"
			}
		case "core:stat:credit_score":
			lbl = "Credit"
			if ru {
				lbl = "Кредит"
			}
		}
		parts = append(parts, fmt.Sprintf("%s %+.0f", lbl, m.Value))
	}
	if len(parts) == 0 && len(def.GrantedTags) > 0 {
		for _, tag := range def.GrantedTags {
			parts = append(parts, formatItemTagLabel(tag, ru))
		}
	}
	return strings.Join(parts, " · ")
}

func formatItemTagLabel(tag string, ru bool) string {
	switch tag {
	case "drivers_license":
		if ru {
			return "Водительские права"
		}
		return "Legal motor driving permit"
	case "property_insured":
		if ru {
			return "Страхование жилья"
		}
		return "Homeowners insurance active"
	case "term_life_insured":
		if ru {
			return "Страхование жизни"
		}
		return "Term life protection"
	case "basic_insured":
		if ru {
			return "Базовая медстраховка"
		}
		return "Basic catastrophic medical cover"
	case "insured":
		if ru {
			return "Частная медстраховка"
		}
		return "Private medical insurance"
	case "retained_counsel":
		if ru {
			return "Налоговый и юр. советник"
		}
		return "Retained tax & legal counsel"
	case "home_cooking":
		if ru {
			return "Домашняя кухня (-траты на еду)"
		}
		return "Home-cooking equipment"
	case "grid_resilient":
		if ru {
			return "Резервное питание"
		}
		return "Grid-resilient backup power"
	case "climate_controlled":
		if ru {
			return "Климат-контроль"
		}
		return "Climate-controlled home"
	case "ergonomic_setup":
		if ru {
			return "Эргономичное место"
		}
		return "Ergonomic workspace"
	case "connected_mobile":
		if ru {
			return "Мобильная связь"
		}
		return "Mobile connectivity"
	case "active_commute":
		if ru {
			return "Активная мобильность"
		}
		return "Active commute gear"
	case "remote_ready":
		if ru {
			return "Готов к удалёнке"
		}
		return "Remote-ready setup"
	case "pro_gear":
		if ru {
			return "Проф. оборудование"
		}
		return "Pro-grade workstation"
	case "vehicle":
		if ru {
			return "Личный транспорт"
		}
		return "Personal vehicle"
	case "ev_drivetrain":
		if ru {
			return "Электропривод"
		}
		return "Electric drivetrain"
	case "executive_polish":
		if ru {
			return "Деловой имидж"
		}
		return "Executive presence"
	case "status":
		if ru {
			return "Статус"
		}
		return "Status badge"
	case "leadership":
		if ru {
			return "Лидерство"
		}
		return "Executive leadership"
	case "fitness_gear":
		if ru {
			return "Спортивный инвентарь"
		}
		return "Fitness & training gear"
	case "arts_gear":
		if ru {
			return "Творческое оборудование"
		}
		return "Creative & studio gear"
	case "maker_gear":
		if ru {
			return "Мастерская и робототехника"
		}
		return "Electronics & maker lab"
	case "transit_pass":
		if ru {
			return "Месячный проездной"
		}
		return "Monthly transit pass"
	case "chauffeur_driven":
		if ru {
			return "Личный водитель"
		}
		return "Chauffeur service"
	case "health_wellness":
		if ru {
			return "Укрепление здоровья"
		}
		return "Health & longevity"
	case "home_security":
		if ru {
			return "Охрана дома"
		}
		return "Home security"
	case "biometric_sleep":
		if ru {
			return "Глубокое восстановление сна"
		}
		return "Sleep recovery"
	case "home_medical":
		if ru {
			return "Домашняя диагностика"
		}
		return "Home diagnostics"
	case "ev_charging":
		if ru {
			return "Зарядка и накопитель"
		}
		return "Home charging & battery"
	case "appreciating_collectible":
		if ru {
			return "Инвестиционный актив"
		}
		return "Appreciating collectible"
	case "fine_watches":
		if ru {
			return "Высокое часовое искусство"
		}
		return "Haute horlogerie"
	case "wine_cellar":
		if ru {
			return "Винный погреб"
		}
		return "Investment cellar"
	case "blue_chip_art":
		if ru {
			return "Мировое искусство"
		}
		return "Blue-chip art"
	case "classic_car":
		if ru {
			return "Классическое авто"
		}
		return "Collector car"
	case "marine_vessel":
		if ru {
			return "Морское судно"
		}
		return "Marine vessel"
	case "private_aviation":
		if ru {
			return "Частная авиация"
		}
		return "Private aviation"
	case "gym_club":
		if ru {
			return "Клуб здоровья"
		}
		return "Athletic & recovery club"
	case "personal_trainer":
		if ru {
			return "Персональный тренинг"
		}
		return "Personal coaching"
	case "domestic_staff":
		if ru {
			return "Персонал по дому"
		}
		return "Household staff"
	case "concierge_medicine":
		if ru {
			return "Личный врач"
		}
		return "Concierge medicine"
	case "private_security":
		if ru {
			return "Личная охрана"
		}
		return "Executive protection"
	case "wealth_manager":
		if ru {
			return "Управляющий капиталом"
		}
		return "Wealth advisory"
	default:
		return strings.ReplaceAll(tag, "_", " ")
	}
}

func storeAisleOrder(aisle string) int {
	switch aisle {
	case "tech_office":
		return 0
	case "mobility":
		return 1
	case "home_appliances":
		return 2
	case "personal_luxury":
		return 3
	case "hobby_fitness":
		return 4
	case "ultra_luxury":
		return 5
	default:
		return 6
	}
}

// QueryItems projects Surface 1 (Consumer Store durable goods, owned gear, and Real Estate) plus Plans summary.
