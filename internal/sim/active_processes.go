package sim

import (
	"fmt"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
)

// QueryActiveProcesses aggregates all real persisted multi-month WorldState processes
// for the active actor into a canonical slice for WorkstationBundle & query.in_progress (UP-68).
func (e *Engine) QueryActiveProcesses(lang string) []wire.ActiveProcessDTO {
	if e == nil || e.State == nil || e.State.ActiveActorID == 0 {
		return nil
	}
	ws := e.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil {
		return nil
	}
	pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	if !hasPC {
		return nil
	}
	tr := func(key string) string {
		return e.RenderTextRef(lang, kernel.NewTextRef(key, nil))
	}
	now := ws.Clock.Tick
	etaFor := func(rem int) string {
		if rem <= 0 {
			return ""
		}
		return ws.Clock.FormatLang(now+kernel.Tick(rem), lang)
	}
	var out []wire.ActiveProcessDTO

	// 0. Multi-month Planned Transitions (housing moves, property closings, international relocations — PT-29).
	for _, pa := range ws.PlannedActions {
		if pa.LeadMonths < 2 &&
			pa.CommandType != CmdChangeHousing &&
			pa.CommandType != CmdTakeMortgage &&
			pa.CommandType != CmdRelocate &&
			pa.CommandType != CmdPromoteAndRelocate {
			continue
		}
		dto := e.plannedActionToDTO(lang, pa)
		domain := "housing"
		kind := "planned_transition"
		switch pa.CommandType {
		case CmdChangeHousing:
			kind = "housing_move"
		case CmdTakeMortgage:
			kind = "property_closing"
		case CmdRelocate, CmdPromoteAndRelocate:
			kind = "relocation_move"
			domain = "civic"
		}
		out = append(out, wire.ActiveProcessDTO{
			ID:              "planned:" + pa.ID,
			Kind:            kind,
			Domain:          domain,
			Title:           dto.Title,
			Subtitle:        dto.Subtitle,
			MonthsElapsed:   dto.MonthsElapsed,
			MonthsTotal:     dto.LeadMonths,
			MonthsRemaining: dto.MonthsRemaining,
			ETADate:         dto.ETADate,
			Cancellable:     true,
			CancelCmd:       "sim.cancel_queued_action",
			CancelPayload:   map[string]any{"id": pa.ID},
			RouteTab:        dto.RouteTab,
		})
	}

	// 1. ActiveInterview
	if pc.ActiveInterview != nil {
		iv := pc.ActiveInterview
		rem := int(iv.ScheduledTick - now)
		if rem < 1 {
			rem = 1
		}
		stageIdx := 1
		switch iv.Stage {
		case "panel_queued", "panel":
			stageIdx = 2
		case "offer":
			stageIdx = 3
		}
		title := tr("modern.proc.interview")
		if iv.CareerDefID != "" && e.Bundle != nil {
			if cDef, okC := e.Bundle.Careers[iv.CareerDefID]; okC {
				title = e.RenderTextRef(lang, kernel.NewTextRef(cDef.NameKey, nil))
			}
		}
		stageSubtitle := e.lookupLocaleFirst(lang, "modern.proc.interview_stage."+iv.Stage, "modern.proc.interview")
		out = append(out, wire.ActiveProcessDTO{
			ID:              "interview:" + iv.CareerDefID,
			Kind:            "interview",
			Domain:          "career",
			Title:           title,
			Subtitle:        stageSubtitle,
			MonthsElapsed:   stageIdx,
			MonthsTotal:     3,
			MonthsRemaining: rem,
			ETADate:         etaFor(rem),
			RouteTab:        "life:career",
		})
	}

	// 2. EnrolledDegrees (PT-27: localized degree tier, faculty, and country name — zero raw keys/ISO3).
	for _, deg := range pc.EffectiveEnrolledDegrees() {
		if deg.MonthsLeft <= 0 {
			continue
		}
		total := modern.EffectiveDegreeDurationMonths(deg.CountryISO3, deg.Tier, deg.MajorID, pc.EarnedDegrees, pc.Degrees)
		if total < deg.MonthsLeft {
			total = deg.MonthsLeft
		}
		elapsed := total - deg.MonthsLeft
		fullKey, _ := modern.DegreeLocaleKeys(deg.CountryISO3, deg.Tier, deg.MajorID)
		tierTitle := e.lookupLocaleFirst(lang, fullKey, "modern.degree."+deg.Tier)
		if tierTitle == "" {
			tierTitle = deg.Tier
		}
		title := tierTitle
		if deg.MajorID != "" {
			var facKeys []string
			if e.Bundle != nil {
				if fac, okF := e.Bundle.Faculties[deg.MajorID]; okF && fac.NameKey != "" {
					facKeys = append(facKeys, fac.NameKey)
				}
			}
			facKeys = append(facKeys, "modern.faculty."+deg.MajorID)
			if deg.MajorID == "computer_science" {
				facKeys = append(facKeys, "modern.faculty.cs_ict")
			}
			if facLabel := e.lookupLocaleFirst(lang, facKeys...); facLabel != "" {
				title = fmt.Sprintf("%s · %s", tierTitle, facLabel)
			}
		}
		ctySub := e.countryDisplayNameByISO3(lang, deg.CountryISO3)
		if ctySub == "" {
			ctySub = deg.CountryISO3
		}
		out = append(out, wire.ActiveProcessDTO{
			ID:              "degree:" + deg.Tier + ":" + deg.MajorID,
			Kind:            "degree",
			Domain:          "education",
			Title:           title,
			Subtitle:        ctySub,
			MonthsElapsed:   elapsed,
			MonthsTotal:     total,
			MonthsRemaining: deg.MonthsLeft,
			ETADate:         etaFor(deg.MonthsLeft),
			RouteTab:        "life:education",
		})
	}

	// 3. ExamRetakeMonthsLeft
	if pc.ExamRetakeMonthsLeft > 0 {
		total := 12
		if pc.ExamRetakeMonthsLeft > total {
			total = pc.ExamRetakeMonthsLeft
		}
		out = append(out, wire.ActiveProcessDTO{
			ID:              "exam_retake:" + pc.NationalExamID,
			Kind:            "exam_retake",
			Domain:          "education",
			Title:           tr("modern.proc.exam_retake"),
			Subtitle:        pc.NationalExamID,
			MonthsElapsed:   total - pc.ExamRetakeMonthsLeft,
			MonthsTotal:     total,
			MonthsRemaining: pc.ExamRetakeMonthsLeft,
			ETADate:         etaFor(pc.ExamRetakeMonthsLeft),
			RouteTab:        "life:education",
		})
	}

	// 4. SemesterExchange
	if pc.SemesterExchange != nil && pc.SemesterExchange.MonthsLeft > 0 {
		se := pc.SemesterExchange
		total := se.TotalMonths
		if total < se.MonthsLeft {
			total = se.MonthsLeft
		}
		out = append(out, wire.ActiveProcessDTO{
			ID:              "semester_exchange:" + se.HostISO3,
			Kind:            "semester_exchange",
			Domain:          "education",
			Title:           tr("modern.proc.semester_exchange"),
			Subtitle:        e.countryDisplayNameByISO3(lang, se.HostISO3),
			MonthsElapsed:   total - se.MonthsLeft,
			MonthsTotal:     total,
			MonthsRemaining: se.MonthsLeft,
			ETADate:         etaFor(se.MonthsLeft),
			RouteTab:        "life:education",
		})
	}

	// 5. Apprenticeship (SocialProfileComponent)
	sp, hasSP, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, e.Components, modern.CompSocial)
	if hasSP && sp.Apprenticeship != nil && sp.Apprenticeship.MonthsRemaining > 0 {
		ap := sp.Apprenticeship
		total := ap.MonthsCompleted + ap.MonthsRemaining
		out = append(out, wire.ActiveProcessDTO{
			ID:              "apprenticeship:" + ap.TradeSpec,
			Kind:            "apprenticeship",
			Domain:          "career",
			Title:           tr("modern.proc.apprenticeship"),
			Subtitle:        ap.TradeSpec,
			MonthsElapsed:   ap.MonthsCompleted,
			MonthsTotal:     total,
			MonthsRemaining: ap.MonthsRemaining,
			ETADate:         etaFor(ap.MonthsRemaining),
			RouteTab:        "life:career",
		})
	}

	// 6. ClinicalTraining / LegalTraining / LicenseAdaptations
	if pc.ClinicalTraining != nil && !pc.ClinicalTraining.Completed && pc.ClinicalTraining.RequiredMonths > pc.ClinicalTraining.CompletedMonths {
		ct := pc.ClinicalTraining
		rem := ct.RequiredMonths - ct.CompletedMonths
		out = append(out, wire.ActiveProcessDTO{
			ID:              "clinical_training:" + ct.Track,
			Kind:            "clinical_training",
			Domain:          "career",
			Title:           tr("modern.proc.clinical_training"),
			Subtitle:        e.countryDisplayNameByISO3(lang, ct.CountryISO3),
			MonthsElapsed:   ct.CompletedMonths,
			MonthsTotal:     ct.RequiredMonths,
			MonthsRemaining: rem,
			ETADate:         etaFor(rem),
			RouteTab:        "life:education",
		})
	}
	if pc.LegalTraining != nil && !pc.LegalTraining.Completed && pc.LegalTraining.RequiredMonths > pc.LegalTraining.CompletedMonths {
		lt := pc.LegalTraining
		rem := lt.RequiredMonths - lt.CompletedMonths
		out = append(out, wire.ActiveProcessDTO{
			ID:              "legal_training:" + lt.Profile,
			Kind:            "legal_training",
			Domain:          "career",
			Title:           tr("modern.proc.legal_training"),
			Subtitle:        e.countryDisplayNameByISO3(lang, lt.CountryISO3),
			MonthsElapsed:   lt.CompletedMonths,
			MonthsTotal:     lt.RequiredMonths,
			MonthsRemaining: rem,
			ETADate:         etaFor(rem),
			RouteTab:        "life:education",
		})
	}
	for _, la := range pc.LicenseAdaptations {
		if la.MonthsLeft <= 0 {
			continue
		}
		total := la.TotalMonths
		if total < la.MonthsLeft {
			total = la.MonthsLeft
		}
		out = append(out, wire.ActiveProcessDTO{
			ID:              "license_adaptation:" + la.ItemDefID + ":" + la.TargetISO3,
			Kind:            "license_adaptation",
			Domain:          "education",
			Title:           tr("modern.proc.license_adaptation"),
			Subtitle:        e.countryDisplayNameByISO3(lang, la.TargetISO3),
			MonthsElapsed:   total - la.MonthsLeft,
			MonthsTotal:     total,
			MonthsRemaining: la.MonthsLeft,
			ETADate:         etaFor(la.MonthsLeft),
			RouteTab:        "life:education",
		})
	}

	// 7. VisaAsylum / SponsoredRelatives / USPriorityDate
	for _, vis := range pc.ActiveVisas {
		if vis.PendingAdjudication && vis.AdjudicationTick > now {
			rem := int(vis.AdjudicationTick - now)
			total := int(vis.AdjudicationTick - vis.GrantedAtTick)
			if total < rem {
				total = rem
			}
			out = append(out, wire.ActiveProcessDTO{
				ID:              "visa_asylum:" + vis.CountryISO3,
				Kind:            "visa_asylum",
				Domain:          "civic",
				Title:           tr("modern.proc.visa_asylum"),
				Subtitle:        e.countryDisplayNameByISO3(lang, vis.CountryISO3),
				MonthsElapsed:   total - rem,
				MonthsTotal:     total,
				MonthsRemaining: rem,
				ETADate:         etaFor(rem),
				RouteTab:        "world:atlas",
			})
		}
	}
	for _, sr := range pc.SponsoredRelatives {
		if sr.Status != "queued" || sr.ApproveTick <= now {
			continue
		}
		rem := int(sr.ApproveTick - now)
		total := int(sr.ApproveTick - sr.FiledTick)
		if total < rem {
			total = rem
		}
		out = append(out, wire.ActiveProcessDTO{
			ID:              fmt.Sprintf("sponsored_relative:%d:%s", sr.RelativeID, sr.TargetISO3),
			Kind:            "relative_sponsorship",
			Domain:          "civic",
			Title:           tr("modern.proc.relative_sponsorship"),
			Subtitle:        e.countryDisplayNameByISO3(lang, sr.TargetISO3),
			MonthsElapsed:   total - rem,
			MonthsTotal:     total,
			MonthsRemaining: rem,
			ETADate:         etaFor(rem),
			RouteTab:        "world:atlas",
		})
	}
	if pc.USPriorityDateTick > 0 && pc.USImmigrationCategory != "" {
		elapsed := int(now - pc.USPriorityDateTick)
		if elapsed < 0 {
			elapsed = 0
		}
		total := 60
		if elapsed > total {
			total = elapsed + 6
		}
		rem := total - elapsed
		out = append(out, wire.ActiveProcessDTO{
			ID:              "us_priority_queue:" + pc.USImmigrationCategory,
			Kind:            "us_priority_queue",
			Domain:          "civic",
			Title:           tr("modern.proc.us_priority_queue"),
			Subtitle:        pc.USImmigrationCategory,
			MonthsElapsed:   elapsed,
			MonthsTotal:     total,
			MonthsRemaining: rem,
			ETADate:         etaFor(rem),
			RouteTab:        "world:mobility",
		})
	}

	// 8. PropertyRenovation / Development / SelfBuild
	for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelOwns) {
		ent := ws.Entities.Get(edge.To)
		if ent == nil || !ent.Alive {
			continue
		}
		switch ent.Kind {
		case kernel.KindProperty:
			prop, okP, _ := kernel.GetComponent[modern.PropertyComponent](ent, e.Components, modern.CompProperty)
			if !okP {
				continue
			}
			propName := e.RenderTextRef(lang, ent.NameRef)
			if prop.RenovationLockUntil > now {
				rem := int(prop.RenovationLockUntil - now)
				total := max(rem, 6)
				out = append(out, wire.ActiveProcessDTO{
					ID:              fmt.Sprintf("property_renovation:%d", ent.ID),
					Kind:            "property_renovation",
					Domain:          "finance",
					Title:           tr("modern.proc.property_renovation"),
					Subtitle:        propName,
					MonthsElapsed:   total - rem,
					MonthsTotal:     total,
					MonthsRemaining: rem,
					ETADate:         etaFor(rem),
					RouteTab:        "life:housing",
				})
			}
			if prop.Development != nil && prop.Development.PhaseEndTick > now {
				dev := prop.Development
				rem := int(dev.PhaseEndTick - now)
				total := int(dev.PhaseEndTick - dev.StartTick)
				if total < rem {
					total = rem
				}
				out = append(out, wire.ActiveProcessDTO{
					ID:              fmt.Sprintf("land_development:%d", ent.ID),
					Kind:            "land_development",
					Domain:          "finance",
					Title:           tr("modern.proc.land_development"),
					Subtitle:        fmt.Sprintf("%s (%s)", propName, dev.Phase),
					MonthsElapsed:   total - rem,
					MonthsTotal:     total,
					MonthsRemaining: rem,
					ETADate:         etaFor(rem),
					RouteTab:        "life:housing",
				})
			}
		case kernel.KindBusiness, kernel.KindFirm:
			// 9. Firm.RDPrograms
			fc, okF, _ := kernel.GetComponent[modern.FirmComponent](ent, e.Components, modern.CompFirm)
			if !okF {
				continue
			}
			bizName := e.RenderTextRef(lang, ent.NameRef)
			for _, rd := range fc.RDPrograms {
				if rd.Completed || rd.TargetTicks <= rd.ProgressTicks {
					continue
				}
				rem := rd.TargetTicks - rd.ProgressTicks
				out = append(out, wire.ActiveProcessDTO{
					ID:              fmt.Sprintf("firm_rd:%d:%s", ent.ID, rd.ID),
					Kind:            "firm_rd",
					Domain:          "career",
					Title:           tr("modern.proc.firm_rd"),
					Subtitle:        bizName,
					MonthsElapsed:   rd.ProgressTicks,
					MonthsTotal:     rd.TargetTicks,
					MonthsRemaining: rem,
					ETADate:         etaFor(rem),
					RouteTab:        "money:businesses",
				})
			}
		default:
		}
	}
	if pc.SelfBuild != nil && pc.SelfBuild.Stage < 4 {
		sb := pc.SelfBuild
		out = append(out, wire.ActiveProcessDTO{
			ID:              fmt.Sprintf("self_build:%d", sb.CityID),
			Kind:            "self_build",
			Domain:          "finance",
			Title:           tr("modern.proc.self_build"),
			Subtitle:        fmt.Sprintf("%s %d/4", tr("modern.proc.stage"), sb.Stage),
			MonthsElapsed:   sb.Stage,
			MonthsTotal:     4,
			MonthsRemaining: 4 - sb.Stage,
			RouteTab:        "life:housing",
		})
	}

	// 10. Prototypes (Inventor's Lab)
	for _, pr := range pc.Prototypes {
		if pr.Stage != "prototyping" && pr.Stage != "regulatory_testing" {
			continue
		}
		rem := pr.MonthsTotal - pr.MonthsDone
		if rem < 1 {
			rem = 1
		}
		out = append(out, wire.ActiveProcessDTO{
			ID:              "prototype:" + pr.ID,
			Kind:            "prototype",
			Domain:          "career",
			Title:           tr("modern.proc.prototype"),
			Subtitle:        pr.Domain,
			MonthsElapsed:   pr.MonthsDone,
			MonthsTotal:     max(pr.MonthsTotal, pr.MonthsDone+rem),
			MonthsRemaining: rem,
			ETADate:         etaFor(rem),
			RouteTab:        "life:career",
		})
	}

	// 11. CreativeActiveProjects
	if cr, okCr, _ := kernel.GetComponent[modern.CreativeStudioComponent](actor, e.Components, modern.CompCreative); okCr {
		projs := cr.ActiveProjects
		if len(projs) == 0 && cr.ActiveProject != nil {
			projs = []modern.CreativeProject{*cr.ActiveProject}
		}
		for _, cp := range projs {
			rem := cp.MonthsTotal - cp.MonthsDone
			if rem <= 0 {
				continue
			}
			out = append(out, wire.ActiveProcessDTO{
				ID:              "creative_project:" + cp.ID,
				Kind:            "creative_project",
				Domain:          "career",
				Title:           tr("modern.proc.creative_project"),
				Subtitle:        cp.Medium,
				MonthsElapsed:   cp.MonthsDone,
				MonthsTotal:     cp.MonthsTotal,
				MonthsRemaining: rem,
				ETADate:         etaFor(rem),
				RouteTab:        "life:career",
			})
		}
	}

	// 12. PassionProjects
	for _, pp := range pc.PassionProjects {
		if pp.Completed || pp.TargetMonths <= pp.ProgressMonths {
			continue
		}
		rem := pp.TargetMonths - pp.ProgressMonths
		title := pp.Title
		if title == "" {
			title = pp.Kind
		}
		out = append(out, wire.ActiveProcessDTO{
			ID:              "passion_project:" + pp.ID,
			Kind:            "passion_project",
			Domain:          "life",
			Title:           title,
			Subtitle:        pp.Kind,
			MonthsElapsed:   pp.ProgressMonths,
			MonthsTotal:     pp.TargetMonths,
			MonthsRemaining: rem,
			ETADate:         etaFor(rem),
			RouteTab:        "life:lifestyle",
		})
	}

	// 13. CovertActiveOps
	if _, sc, okS := modern.FindSecretsStore(ws, e.Components); okS {
		for _, op := range sc.ActiveOps {
			if op.OperatorID != actor.ID || op.ResolveTick <= now {
				continue
			}
			rem := int(op.ResolveTick - now)
			total := int(op.ResolveTick - op.StartedTick)
			if total < rem {
				total = rem
			}
			out = append(out, wire.ActiveProcessDTO{
				ID:              "covert_op:" + op.ID,
				Kind:            "covert_op",
				Domain:          "legal",
				Title:           tr("modern.proc.covert_op"),
				Subtitle:        op.OpKind,
				MonthsElapsed:   total - rem,
				MonthsTotal:     total,
				MonthsRemaining: rem,
				ETADate:         etaFor(rem),
				RouteTab:        "people:secrets",
			})
		}
	}

	// 14. IVF / Surrogacy / Adoption / Pregnancy
	if hasSP {
		if sp.ActiveIVF != nil && sp.ActiveIVF.MonthsLeft > 0 {
			ivf := sp.ActiveIVF
			total := max(ivf.TotalMonths, ivf.MonthsLeft)
			out = append(out, wire.ActiveProcessDTO{
				ID:              "ivf_cycle",
				Kind:            "ivf",
				Domain:          "family",
				Title:           tr("modern.proc.ivf"),
				Subtitle:        ivf.CountryISO3,
				MonthsElapsed:   total - ivf.MonthsLeft,
				MonthsTotal:     total,
				MonthsRemaining: ivf.MonthsLeft,
				ETADate:         etaFor(ivf.MonthsLeft),
				RouteTab:        "people:kinship",
			})
		}
		if sp.ActiveSurrogacy != nil && sp.ActiveSurrogacy.MonthsLeft > 0 {
			sur := sp.ActiveSurrogacy
			total := max(sur.TotalMonths, sur.MonthsLeft)
			out = append(out, wire.ActiveProcessDTO{
				ID:              "surrogacy_cycle",
				Kind:            "surrogacy",
				Domain:          "family",
				Title:           tr("modern.proc.surrogacy"),
				Subtitle:        sur.CountryISO3,
				MonthsElapsed:   total - sur.MonthsLeft,
				MonthsTotal:     total,
				MonthsRemaining: sur.MonthsLeft,
				ETADate:         etaFor(sur.MonthsLeft),
				RouteTab:        "people:kinship",
			})
		}
		if sp.ActiveAdoption != nil && sp.ActiveAdoption.MonthsLeft > 0 {
			ad := sp.ActiveAdoption
			total := max(ad.TotalMonths, ad.MonthsLeft)
			out = append(out, wire.ActiveProcessDTO{
				ID:              "adoption_process",
				Kind:            "adoption",
				Domain:          "family",
				Title:           tr("modern.proc.adoption"),
				Subtitle:        ad.Bracket,
				MonthsElapsed:   total - ad.MonthsLeft,
				MonthsTotal:     total,
				MonthsRemaining: ad.MonthsLeft,
				ETADate:         etaFor(ad.MonthsLeft),
				RouteTab:        "people:kinship",
			})
		}
	}
	if pc.PregnancyMonthsLeft > 0 {
		total := 9
		if pc.PregnancyMonthsLeft > total {
			total = pc.PregnancyMonthsLeft
		}
		out = append(out, wire.ActiveProcessDTO{
			ID:              "pregnancy",
			Kind:            "pregnancy",
			Domain:          "family",
			Title:           tr("modern.proc.pregnancy"),
			MonthsElapsed:   total - pc.PregnancyMonthsLeft,
			MonthsTotal:     total,
			MonthsRemaining: pc.PregnancyMonthsLeft,
			ETADate:         etaFor(pc.PregnancyMonthsLeft),
			RouteTab:        "people:kinship",
		})
	}

	// 15. Leaves / Conscription / Campaigns / Memoir / Prison / GapYear
	if pc.ParentalLeaveUntilTick > now {
		rem := int(pc.ParentalLeaveUntilTick - now)
		total := max(rem, 3)
		out = append(out, wire.ActiveProcessDTO{
			ID:              "parental_leave",
			Kind:            "parental_leave",
			Domain:          "family",
			Title:           tr("modern.proc.parental_leave"),
			MonthsElapsed:   total - rem,
			MonthsTotal:     total,
			MonthsRemaining: rem,
			ETADate:         etaFor(rem),
			Cancellable:     true,
			CancelCmd:       CmdEndParentalLeaveEarly,
			CancelPayload:   map[string]any{},
			RouteTab:        "people:kinship",
		})
	}
	if hc, okH, _ := kernel.GetComponent[modern.HealthComponent](actor, e.Components, modern.CompHealth); okH {
		if hc.MedicalLeaveUntilTick > now {
			rem := int(hc.MedicalLeaveUntilTick - now)
			total := int(hc.MedicalLeaveUntilTick - hc.MedicalLeaveStartedTick)
			if total < rem {
				total = rem
			}
			out = append(out, wire.ActiveProcessDTO{
				ID:              "medical_leave",
				Kind:            "medical_leave",
				Domain:          "health",
				Title:           tr("modern.proc.medical_leave"),
				MonthsElapsed:   total - rem,
				MonthsTotal:     total,
				MonthsRemaining: rem,
				ETADate:         etaFor(rem),
				RouteTab:        "life:health",
			})
		}
		if hc.SabbaticalUntilTick > now {
			rem := int(hc.SabbaticalUntilTick - now)
			total := int(hc.SabbaticalUntilTick - hc.SabbaticalStartedTick)
			if total < rem {
				total = rem
			}
			out = append(out, wire.ActiveProcessDTO{
				ID:              "sabbatical",
				Kind:            "sabbatical",
				Domain:          "health",
				Title:           tr("modern.proc.sabbatical"),
				MonthsElapsed:   total - rem,
				MonthsTotal:     total,
				MonthsRemaining: rem,
				ETADate:         etaFor(rem),
				RouteTab:        "life:health",
			})
		}
	}
	if (pc.Conscription.Status == modern.ConscriptionStatusActive || pc.Conscription.Status == modern.ConscriptionStatusCivilian) && pc.Conscription.MonthsLeft > 0 {
		total := max(pc.Conscription.MonthsLeft, 12)
		out = append(out, wire.ActiveProcessDTO{
			ID:              "conscription:" + pc.Conscription.CountryISO3,
			Kind:            "conscription",
			Domain:          "civic",
			Title:           tr("modern.proc.conscription"),
			Subtitle:        pc.Conscription.CountryISO3,
			MonthsElapsed:   total - pc.Conscription.MonthsLeft,
			MonthsTotal:     total,
			MonthsRemaining: pc.Conscription.MonthsLeft,
			ETADate:         etaFor(pc.Conscription.MonthsLeft),
			RouteTab:        "life:career",
		})
	}
	if pc.CivicOffice != nil {
		if pc.CivicOffice.CampaignActive && pc.CivicOffice.CampaignResolveTick > now {
			rem := int(pc.CivicOffice.CampaignResolveTick - now)
			total := max(rem, 6)
			out = append(out, wire.ActiveProcessDTO{
				ID:              "civic_campaign:" + pc.CivicOffice.CountryISO3,
				Kind:            "campaign",
				Domain:          "civic",
				Title:           tr("modern.proc.campaign"),
				Subtitle:        pc.CivicOffice.CampaignTargetRole,
				MonthsElapsed:   total - rem,
				MonthsTotal:     total,
				MonthsRemaining: rem,
				ETADate:         etaFor(rem),
				RouteTab:        "people:civic",
			})
		}
		if pc.CivicOffice.PostOffice != nil && pc.CivicOffice.PostOffice.MemoirRemainingMonths > 0 {
			rem := pc.CivicOffice.PostOffice.MemoirRemainingMonths
			total := max(rem, 12)
			out = append(out, wire.ActiveProcessDTO{
				ID:              "post_office_memoir",
				Kind:            "memoir",
				Domain:          "civic",
				Title:           tr("modern.proc.memoir"),
				Subtitle:        pc.CivicOffice.PostOffice.MemoirTitle,
				MonthsElapsed:   total - rem,
				MonthsTotal:     total,
				MonthsRemaining: rem,
				ETADate:         etaFor(rem),
				RouteTab:        "people:civic",
			})
		}
	}
	if pc.PrisonState != nil && pc.IncarceratedUntilTick > now {
		rem := int(pc.IncarceratedUntilTick - now)
		total := max(pc.PrisonState.OrigSentenceMonths, pc.PrisonState.ServedMonths+rem)
		out = append(out, wire.ActiveProcessDTO{
			ID:              "incarceration",
			Kind:            "prison",
			Domain:          "legal",
			Title:           tr("modern.proc.prison"),
			Subtitle:        pc.PrisonState.Routine,
			MonthsElapsed:   pc.PrisonState.ServedMonths,
			MonthsTotal:     total,
			MonthsRemaining: rem,
			ETADate:         etaFor(rem),
			RouteTab:        "people:crime",
		})
	}
	if pc.GapYearActiveUntil > now {
		rem := int(pc.GapYearActiveUntil - now)
		total := max(rem, 12)
		out = append(out, wire.ActiveProcessDTO{
			ID:              "gap_year",
			Kind:            "gap_year",
			Domain:          "education",
			Title:           tr("modern.proc.gap_year"),
			MonthsElapsed:   total - rem,
			MonthsTotal:     total,
			MonthsRemaining: rem,
			ETADate:         etaFor(rem),
			RouteTab:        "life:education",
		})
	}
	return out
}
