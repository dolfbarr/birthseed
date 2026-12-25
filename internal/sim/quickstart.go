package sim

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/statsdb"
)

// applyQuickStartPreset deterministically synthesizes age-appropriate education, career, savings,
// and family history for Adult Quick-Start presets (v1.6.0) while maintaining strict SFC conservation.
// Draws strictly from an isolated SplitRNG stream ("quickstart_v160") so classic birth runs remain bit-identical.
func (e *Engine) applyQuickStartPreset(
	person *kernel.Entity,
	cc modern.CountryComponent,
	city modern.CityComponent,
	preset string,
	overrideCash bool,
) error {
	norm := modern.NormalizeQuickStartPreset(preset)
	if norm == modern.QuickStartNone || person == nil || e.State == nil {
		return nil
	}
	ws := e.State
	pc, okP, _ := kernel.GetComponent[modern.PersonComponent](person, e.Components, modern.CompPerson)
	if !okP {
		return nil
	}
	rng := kernel.SplitRNG(ws.Seed, "quickstart_v160", person.ID, ws.Clock.Tick)
	scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
	if scaledWage < 10_000 {
		scaledWage = 10_000
	}

	// Select a canonical faculty for degree presets using deterministic RNG.
	facs := e.Bundle.FacultyList()
	facID := "cs_ict"
	if len(facs) > 0 {
		facID = facs[rng.IntN(len(facs))].ID
	}

	// Helper to ensure target liquid cash via SFC transfer against Country.HouseholdPoolID (never mints).
	adjustCashTo := func(target kernel.Amount, reason string) {
		if overrideCash || cc.HouseholdPoolID == 0 {
			return
		}
		cur := ws.Ledger.Balance(person.ID, cc.Currency)
		if target > cur {
			_ = ws.Ledger.Transfer(ws.Clock.Tick, cc.HouseholdPoolID, person.ID, cc.Currency, target-cur, reason, true)
		} else if cur > target {
			_ = ws.Ledger.Transfer(ws.Clock.Tick, person.ID, cc.HouseholdPoolID, cc.Currency, cur-target, reason, false)
		}
	}

	// Helper to hire protagonist into an eligible career at targetRung in their home city.
	assignCareerAtRung := func(targetRung int, tenureMonths int, salaryMult float64) {
		var bestDef modern.CareerDef
		var found bool
		for _, cdef := range e.Bundle.CareerList() {
			if cdef.Rung != targetRung {
				continue
			}
			if cdef.RequiredCredTag != "" || cdef.RequiredDegree != "" {
				continue
			}
			if !found {
				bestDef = cdef
				found = true
			}
			if cdef.SectorID == "tech" || cdef.SectorID == "finance" || cdef.SectorID == "services" {
				bestDef = cdef
				break
			}
		}
		if !found {
			return
		}
		var empID kernel.EntityID
		for _, fid := range ws.Entities.ByKind(kernel.KindFirm) {
			fEnt := ws.Entities.Get(fid)
			if fEnt == nil || !fEnt.Alive {
				continue
			}
			fc, okF, _ := kernel.GetComponent[modern.FirmComponent](fEnt, e.Components, modern.CompFirm)
			if !okF || fc.CityID != pc.ResidenceCityID {
				continue
			}
			if fc.SectorID == bestDef.SectorID {
				empID = fid
				break
			}
			if empID == 0 {
				empID = fid
			}
		}
		if empID == 0 {
			empID = cc.HouseholdPoolID
		}
		sal, _ := kernel.MulDiv(scaledWage, int64(math.Round(salaryMult*10_000)), 10_000)
		if sal < 10_000 {
			sal = 10_000
		}
		_ = kernel.SetComponent(person, e.Components, modern.CompCareer, modern.CareerComponent{
			EmployerID:        empID,
			EmployerCityID:    pc.ResidenceCityID,
			EmployerCountryID: pc.ResidenceCountryID,
			CareerDefID:       bestDef.ID,
			SectorID:          bestDef.SectorID,
			TrackID:           bestDef.TrackID,
			Branch:            bestDef.Branch,
			GradeKey:          bestDef.GradeKey,
			Rung:              bestDef.Rung,
			RemoteTier:        bestDef.RemoteTier,
			Currency:          cc.Currency,
			MonthlySalary:     sal,
			BaseMonthlySalary: sal,
			BandwidthCost:     bestDef.BandwidthCost,
			Performance:       68,
			TenureMonths:      tenureMonths,
		})
		if empID != 0 {
			ws.Graph.Add(kernel.Relation{From: person.ID, To: empID, Kind: kernel.RelEmployedBy, CreatedAt: ws.Clock.Tick})
		}
		pc.CareerHistory = append(pc.CareerHistory, modern.TrackExperience{
			TrackID:       bestDef.TrackID,
			SectorID:      bestDef.SectorID,
			TotalMonths:   tenureMonths,
			PeakRung:      bestDef.Rung,
			PeakBranch:    bestDef.Branch,
			PeakRoleDefID: bestDef.ID,
		})
	}

	// Helper to synthesize a living spouse + optional child for mid/late career presets.
	spawnQuickStartFamily := func(spouseAge int, childAge int) {
		sex := modern.BioSexFemale
		if pc.BiologicalSex == modern.BioSexFemale {
			sex = modern.BioSexMale
		}
		gender := modern.GenderWoman
		if sex == modern.BioSexMale {
			gender = modern.GenderMan
		}
		ident := statsdb.GenerateIdentityForPool(rng, cc.ISO3, pc.CulturePoolID, sex, "")
		spEnt := ws.Entities.Add(kernel.Entity{
			Kind:  kernel.KindPerson,
			DefID: "modern:person:qs_spouse",
			NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
				"en": kernel.StrParam(ident.FullNameEN),
				"ru": kernel.StrParam(ident.FullNameRU),
			}),
			Alive:     true,
			CreatedAt: ws.Clock.Tick,
			BaseStats: map[kernel.StatID]float64{
				"core:stat:health":     84,
				"core:stat:stress":     18,
				"core:stat:education":  62,
				"core:stat:reputation": 22,
			},
		})
		tpy := max(ws.Clock.Calendar.TicksPerYear, 12)
		spPC := modern.PersonComponent{
			FullNameEN:            ident.FullNameEN,
			FullNameRU:            ident.FullNameRU,
			BiologicalSex:         sex,
			GenderIdentity:        gender,
			RomanticOrientation:   modern.OrientHetero,
			CulturePoolID:         pc.CulturePoolID,
			ReligionID:            pc.ReligionID,
			Religiosity:           pc.Religiosity,
			BirthCityID:           pc.ResidenceCityID,
			BirthTick:             ws.Clock.Tick - kernel.Tick(spouseAge*int(tpy)),
			AgeYears:              spouseAge,
			CitizenshipCountryID:  pc.CitizenshipCountryID,
			CitizenshipISO3s:      slices.Clone(pc.CitizenshipISO3s),
			ResidenceCountryID:    pc.ResidenceCountryID,
			ResidenceCityID:       pc.ResidenceCityID,
			TaxResidencyCountryID: pc.TaxResidencyCountryID,
			LifestyleTier:         pc.LifestyleTier,
			BandwidthCap:          100,
		}
		_ = kernel.SetComponent(spEnt, e.Components, modern.CompPerson, spPC)
		ws.Graph.Add(kernel.Relation{From: person.ID, To: spEnt.ID, Kind: kernel.RelSpouse, Strength: 74, CreatedAt: ws.Clock.Tick})
		ws.Graph.Add(kernel.Relation{From: spEnt.ID, To: person.ID, Kind: kernel.RelSpouse, Strength: 74, CreatedAt: ws.Clock.Tick})

		if childAge > 0 {
			cSex := modern.BioSexMale
			cGen := modern.GenderMan
			if rng.Float64() < 0.5 {
				cSex = modern.BioSexFemale
				cGen = modern.GenderWoman
			}
			cIdent := statsdb.GenerateIdentityForPool(rng, cc.ISO3, pc.CulturePoolID, cSex, "")
			surEN := statsdb.ExtractSurname(pc.FullNameEN)
			surRU := statsdb.ExtractSurname(pc.FullNameRU)
			chNameEN := strings.TrimSpace(cIdent.FirstNameEN + " " + surEN)
			chNameRU := strings.TrimSpace(cIdent.FirstNameRU + " " + surRU)
			chEnt := ws.Entities.Add(kernel.Entity{
				Kind:  kernel.KindPerson,
				DefID: "modern:person:qs_child",
				NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
					"en": kernel.StrParam(chNameEN),
					"ru": kernel.StrParam(chNameRU),
				}),
				Alive:     true,
				CreatedAt: ws.Clock.Tick,
				BaseStats: map[kernel.StatID]float64{
					"core:stat:health":     92,
					"core:stat:stress":     8,
					"core:stat:education":  math.Min(float64(childAge)*4.0, 50.0),
					"core:stat:reputation": 10,
				},
			})
			chPC := modern.PersonComponent{
				FullNameEN:            chNameEN,
				FullNameRU:            chNameRU,
				BiologicalSex:         cSex,
				GenderIdentity:        cGen,
				RomanticOrientation:   modern.OrientHetero,
				CulturePoolID:         pc.CulturePoolID,
				ReligionID:            pc.ReligionID,
				Religiosity:           pc.Religiosity,
				BirthCityID:           pc.ResidenceCityID,
				BirthTick:             ws.Clock.Tick - kernel.Tick(childAge*int(tpy)),
				AgeYears:              childAge,
				CitizenshipCountryID:  pc.CitizenshipCountryID,
				CitizenshipISO3s:      slices.Clone(pc.CitizenshipISO3s),
				ResidenceCountryID:    pc.ResidenceCountryID,
				ResidenceCityID:       pc.ResidenceCityID,
				TaxResidencyCountryID: pc.TaxResidencyCountryID,
				LifestyleTier:         pc.LifestyleTier,
				BandwidthCap:          100,
				DynastyGeneration:     pc.DynastyGeneration + 1,
				DynastyFounderID:      pc.DynastyFounderID,
				DynastySurnameEN:      pc.DynastySurnameEN,
				DynastySurnameRU:      pc.DynastySurnameRU,
			}
			_ = kernel.SetComponent(chEnt, e.Components, modern.CompPerson, chPC)
			ws.Graph.Add(kernel.Relation{From: person.ID, To: chEnt.ID, Kind: kernel.RelChild, Strength: 78, CreatedAt: ws.Clock.Tick})
			ws.Graph.Add(kernel.Relation{From: chEnt.ID, To: person.ID, Kind: kernel.RelParent, Strength: 78, CreatedAt: ws.Clock.Tick})
			ws.Graph.Add(kernel.Relation{From: spEnt.ID, To: chEnt.ID, Kind: kernel.RelChild, Strength: 78, CreatedAt: ws.Clock.Tick})
			ws.Graph.Add(kernel.Relation{From: chEnt.ID, To: spEnt.ID, Kind: kernel.RelParent, Strength: 78, CreatedAt: ws.Clock.Tick})
		}
	}

	switch norm {
	case modern.QuickStartAge18:
		pc.AgeYears = 18
		pc.PrimaryCompleted = true
		pc.SecondaryCompleted = true
		pc.SchoolStatus = modern.SchoolStatusCompleted
		person.BaseStats["core:stat:education"] = math.Max(person.BaseStats["core:stat:education"], 48)
		person.BaseStats["core:stat:health"] = 92
		person.BaseStats["core:stat:stress"] = 10
		adjustCashTo(scaledWage*2, "quickstart:age18_seed")

	case modern.QuickStartAge25:
		pc.AgeYears = 25
		pc.PrimaryCompleted = true
		pc.SecondaryCompleted = true
		pc.SchoolStatus = modern.SchoolStatusCompleted
		pc.Degrees = append(pc.Degrees, modern.DegreeBachelors)
		pc.EarnedDegrees = append(pc.EarnedDegrees, modern.EarnedDegree{Tier: modern.DegreeBachelors, MajorID: facID, CountryISO3: cc.ISO3})
		person.BaseStats["core:stat:education"] = math.Max(person.BaseStats["core:stat:education"], 64)
		person.BaseStats["core:stat:health"] = 88
		person.BaseStats["core:stat:stress"] = 16
		person.BaseStats["core:stat:reputation"] = math.Max(person.BaseStats["core:stat:reputation"], 18)
		pc.HousingMode = modern.HousingRent
		pc.HousingTier = modern.Tier1BR
		adjustCashTo(scaledWage*5, "quickstart:age25_seed")
		assignCareerAtRung(1, 24, 1.15)

	case modern.QuickStartAge35:
		pc.AgeYears = 35
		pc.PrimaryCompleted = true
		pc.SecondaryCompleted = true
		pc.SchoolStatus = modern.SchoolStatusCompleted
		pc.Degrees = append(pc.Degrees, modern.DegreeBachelors)
		pc.EarnedDegrees = append(pc.EarnedDegrees, modern.EarnedDegree{Tier: modern.DegreeBachelors, MajorID: facID, CountryISO3: cc.ISO3})
		person.BaseStats["core:stat:education"] = math.Max(person.BaseStats["core:stat:education"], 72)
		person.BaseStats["core:stat:health"] = 82
		person.BaseStats["core:stat:stress"] = 24
		person.BaseStats["core:stat:reputation"] = math.Max(person.BaseStats["core:stat:reputation"], 34)
		pc.HousingMode = modern.HousingRent
		pc.HousingTier = modern.TierFamily
		pc.LifestyleTier = modern.LifestyleComfortable
		adjustCashTo(scaledWage*18, "quickstart:age35_seed")
		assignCareerAtRung(3, 84, 1.85)
		spawnQuickStartFamily(34, 6)

	case modern.QuickStartAge50:
		pc.AgeYears = 50
		pc.PrimaryCompleted = true
		pc.SecondaryCompleted = true
		pc.SchoolStatus = modern.SchoolStatusCompleted
		pc.Degrees = append(pc.Degrees, modern.DegreeBachelors, modern.DegreeMasters)
		pc.EarnedDegrees = append(pc.EarnedDegrees,
			modern.EarnedDegree{Tier: modern.DegreeBachelors, MajorID: facID, CountryISO3: cc.ISO3},
			modern.EarnedDegree{Tier: modern.DegreeMasters, MajorID: facID, CountryISO3: cc.ISO3},
		)
		person.BaseStats["core:stat:education"] = math.Max(person.BaseStats["core:stat:education"], 78)
		person.BaseStats["core:stat:health"] = 74
		person.BaseStats["core:stat:stress"] = 26
		person.BaseStats["core:stat:reputation"] = math.Max(person.BaseStats["core:stat:reputation"], 52)
		pc.HousingMode = modern.HousingRent
		pc.HousingTier = modern.TierFamily
		pc.LifestyleTier = modern.LifestyleComfortable
		adjustCashTo(scaledWage*36, "quickstart:age50_seed")
		assignCareerAtRung(4, 180, 2.40)
		spawnQuickStartFamily(49, 17)
	}

	pc.QuickStartPreset = norm
	pc.LastMilestoneAge = pc.AgeYears
	pc.LastBirthdayMilestoneAge = pc.AgeYears
	tpy := max(ws.Clock.Calendar.TicksPerYear, 12)
	pc.BirthTick = ws.Clock.Tick - kernel.Tick(pc.AgeYears*int(tpy))
	if err := kernel.SetComponent(person, e.Components, modern.CompPerson, pc); err != nil {
		return fmt.Errorf("apply quickstart %s: %w", norm, err)
	}
	return nil
}
