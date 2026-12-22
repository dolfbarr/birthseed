package sim

import (
	"context"
	"maps"
	"slices"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
)

// SimClient defines the strict transport-safe client boundary consumed by UI layers
// (Bubble Tea TUI now; JSON-RPC/WebSocket clients in v2.0.0) without exposing WorldState,
// ComponentRegistry, PackBundle, or internal/domain/modern types.
type SimClient interface {
	// Simulation lifecycle & mutations
	Advance(requestedTicks int64) (AdvanceResult, error)
	StepUntilBoundary(maxTicks int64) (AdvanceResult, error)
	Apply(env kernel.CommandEnvelope) (ActionPlan, error)
	Preview(lang string, env kernel.CommandEnvelope) wire.ActionPreviewDTO
	SpawnCharacter(opts LaunchOptions) (kernel.EntityID, error)
	CommandDurationMonths(env kernel.CommandEnvelope) int
	ConsumeNotice(lang string) string
	ConsumePendingOpenEduModal() bool
	EncodeSnapshot() ([]byte, error)
	LoadSnapshot(raw []byte) (kernel.SnapshotEnvelope, error)
	ResetWorld(seed uint64, cadence kernel.TurnCadence) error
	ReloadWorldWithPacks(cfg PackLoadConfig, seed uint64, cadence kernel.TurnCadence) error
	ActivePackOrder() []string
	SetStorytellerPreset(preset string)
	PruneArchivedPersonalChronicle(keep int)

	// Presentation settings, logging & persistence archive
	AvailableLanguages() []string
	AvailableDisplayCurrencies() []DisplayCurrencyInfo
	SetDisplayCurrency(code string)
	DisplayCurrency() string
	SetDisplayPriceBasis(basis string)
	DisplayPriceBasis() string
	SetMeasurementUnits(units string)
	MeasurementUnits() string
	SetContentFilter(mode string)
	ContentFilter() string
	SetLeaveOutFrightening(v bool)
	LeaveOutFrightening() bool
	SetPauseAndReflect(v bool)
	PauseAndReflect() bool
	SetRunLogger(l *RunLogger)
	AttachTimelineArchive(archive *TimelineArchive, timelineID string)
	CollectMonthlyTelemetry() []TelemetryPoint
	ResumeTimelineFromArchive(ctx context.Context, archive *TimelineArchive, timelineID string) (TimelineMeta, error)

	// Narrow wire-boundary state & helper queries
	StateCacheKey() wire.StateCacheKey
	StateSummary() wire.ClientStateSummary
	StateChronicleSince(seq uint64) []kernel.ChronicleEntry
	FormatTickDate(tick kernel.Tick, lang string) string
	ConvertCurrencyFX(amount kernel.Amount, from, to kernel.ResourceID) kernel.Amount
	ScaleUSD2026ToLocal(usd2026 kernel.Amount, targetCcy kernel.ResourceID) kernel.Amount
	SectorList() []wire.SectorOptionDTO
	SectorName(id, lang string) string
	QueryBusinessSetupDefaults(lang, archID, curSector string) wire.BusinessSetupDefaultsDTO
	QueryPartnerRelocatePreview(lang string, targetCityID kernel.EntityID, globalCityID string) wire.PartnerRelocatePreviewDTO
	QueryJournalWindowChronicle(lang string, centerTick kernel.Tick, radius int) []wire.JournalChronicleEntryDTO
	RenderCatalogKey(lang, key string, params map[string]string) string

	// Core & modal projections
	QueryHUD(lang, timelineName string) HUDView
	QueryCharacter(lang string) CharacterView
	QueryDesk(lang string, chronicleLimit int) DeskView
	QueryBusinesses(lang string) []BusinessRow
	QueryMarkets(lang string, offset, limit int) MarketsView
	QueryItems(lang string) ItemsView
	QueryCashflow(lang string) CashflowBreakdownView
	QuerySocial(lang string) SocialView
	QueryWorld(lang string) WorldView
	QueryLifeBook(lang string) wire.LifeBookDTO
	QueryLifeBookWithOptions(lang, voice, scope string) wire.LifeBookDTO
	QueryActionsHub(lang string, ctx ActionHubContext) ActionsHubView
	QueryChroniclePage(lang, category string, offset, limit int) ChroniclePageView
	QueryIdentityOverview(lang string) IdentityOverviewDTO
	QueryVitalStatus(lang string) VitalStatusBreakdownView
	InspectActorStat(lang string, statID kernel.StatID) StatInspectionDTO
	QueryFamilyTree(lang string) FamilyTreeView
	QueryParentingOverview(lang string) ParentingOverviewView
	QueryElderCareOverview(lang string) ElderCareOverviewView
	QueryFamilyPlanOverview(lang string) FamilyPlanOverviewDTO
	QueryEstateOverview(lang string) EstateOverviewDTO
	QueryHousingSummary(lang string) HousingSummaryView
	QueryRealEstateCities(lang string) []RealEstateCityOption
	EstimatePropertyQuoteForCity(
		lang string,
		cityID kernel.EntityID,
		cityDefID string,
		propClass, propTier, rateType string,
		termMonths int,
		useMode string,
		jointSpouse, distressed bool,
	) *HomeMortgageQuoteView
	QueryLoans(lang string) []LoanRow
	QueryRetirement(lang string) RetirementView
	QueryAssetLiquidationOptions(lang string, marketID kernel.EntityID) AssetLiquidationView
	QueryLifestyleOptions(lang string) []LifestyleOptionRow
	QuerySubscriptions(lang string) SubscriptionsView
	QueryCredentials(lang string, showAll bool) CredentialsView
	QueryEducationCatalog(lang string) EducationCatalogView
	QueryEducationCatalogForCountry(lang, targetISO3 string) EducationCatalogView
	QueryStudyAbroadDestinations(lang string) []StudyAbroadDestRow
	QueryUniOptionsForCountry(lang, targetISO3, degreeTier, majorID, minorID string) []UniOptionRow
	QueryParentTuitionSupport(lang, degreeTier string, totalLocal kernel.Amount) ParentalTuitionSupportView
	QueryMobilityOverview(lang, targetISO3 string) MobilityOverviewDTO
	QueryTravelCatalog(lang string) []TravelDestinationRow
	QueryCivicOffice(lang string) CivicOfficeView
	QueryCrimeLegal(lang string) CrimeLegalView
	QueryCivilLegal(lang string) CivilLegalView
	QueryBucketList(lang string) BucketListView
	QueryEligibleCofounders(lang string, bizID kernel.EntityID) []EligibleCofounderRow
	QueryAcquirableFirms(lang string, buyerBizID kernel.EntityID) []AcquirableFirmRow
	QueryLifeSummary(lang string) LifeSummaryView
	QueryLifeReflection(lang string) LifeReflectionView
	QueryCreativeStudio(lang string) CreativeStudioView
	QueryInventorLab(lang string) InventorLabView
	QuerySportsCareer(lang string) SportsCareerView
	QueryGarage(lang string) GarageView
	QueryGambling(lang string) GamblingView
	QueryBirthRegions() []BirthRegionInfo
	QueryLaunchSandboxCities(lang, query string, limit int) []GlobalCityRow
	WireNamePool(req wire.NamePoolRequestDTO) wire.NamePoolResponseDTO
	WireWildcardRoll(req wire.WildcardRollRequestDTO) wire.WildcardRollResponseDTO
	SearchGlobalCities(lang, query string, limit int) []GlobalCityRow
	QueryTechWaves(lang string) ([]TechWaveRow, float64)
	QuerySimLODSummary() SimLODSummary
	QueryFamilyOffice(lang string) FamilyOfficeView
	QueryRemittances(lang string) RemittanceOverview
	QueryGeopolitics(lang string) GeopoliticsView
	QuerySecrets(lang string) SecretsView

	// Text rendering, interrupts, exports & timeline diffs
	RenderTextRef(lang string, ref kernel.TextRef) string
	RenderTextRefAtTick(lang string, ref kernel.TextRef, atTick kernel.Tick) string
	FormatDisplayMoney(minor kernel.Amount, sourceCcy kernel.ResourceID) string
	DisplayCurrencySpotHint(lang, code string) string
	FormatCommandError(lang string, err error) string
	RenderAutopilotPausedNote(lang, reasonKey string) string
	CanAffordInterruptChoice(storyletID, choiceID string) bool
	IsInterruptChoiceBlocked(storyletID, choiceID string) bool
	FormatInterruptChoiceEffects(lang, storyletID, choiceID string) string
	HasAccompanyingEligibleFamily() bool
	NetWorthUSD(actorID kernel.EntityID) kernel.Amount
	ExportBiography(lang, format string) ([]byte, string, error)
	ExportBiographyWithOptions(lang, format, voice, scope string) ([]byte, string, error)
	ExportDossierMarkdown(lang string) (string, error)
	BuildLifeReviewView(lang string) (LifeReviewView, error)
	CanExportLifeReview() bool
	DiffStoredTimelineArchives(ctx context.Context, archive *TimelineArchive, lang, idA, idB string, latestHeads bool) (TimelineDiffDTO, error)
	DiffTimelineInputs(lang string, all []TimelineBranchInput, idA, idB string, latestHeads bool) (TimelineDiffDTO, error)
	IsIronman() bool
	QueryScenarios(lang string) []ScenarioSummaryView
	QueryActiveScenario(lang string) ScenarioProgressView
	BuildHallOfFameRecord(timelineID, outcome string) HallOfFameRecord
	SpawnNewLifeInEvolvedWorld(opts LaunchOptions) (kernel.EntityID, error)
	EvolveWorldToYear(targetYear int) error
	QueryVisaMatrix(lang string, f VisaMatrixFilter) VisaMatrixView
	QueryCityComparison(lang string, cityDefIDs []string) CityComparisonView
	QueryTaxFIRESimulation(lang string, params TaxFIRESimParams) TaxFIRESimView
	QueryCharacterBenchmarks(lang string) CharacterBenchmarksView
	QueryTypology(lang string) TypologyView
	QueryMyGrain(ctx context.Context, archive *TimelineArchive, lang string, offset, limit int) MyGrainView
	QueryAgencyRhythm(lang string) AgencyRhythmView
	QuerySanctuary(lang string) SanctuaryView
}

// InProcessClient wraps a live *Engine to satisfy SimClient in-process while allowing
// world resets (rerolls / new-life restarts) without leaking Engine construction into TUI.
type InProcessClient struct {
	*Engine
}

var _ SimClient = (*InProcessClient)(nil)

// NewInProcessClient adapts eng into a SimClient. Returns nil when eng is nil.
func NewInProcessClient(eng *Engine) *InProcessClient {
	if eng == nil {
		return nil
	}
	return &InProcessClient{Engine: eng}
}

// UnderlyingEngine returns the wrapped *Engine for in-process test harnesses.
func (c *InProcessClient) UnderlyingEngine() *Engine {
	if c == nil {
		return nil
	}
	return c.Engine
}

// ResetWorld creates a fresh Engine for seed and cadence while preserving loaded pack bundle, presentation settings, and run logger.
func (c *InProcessClient) ResetWorld(seed uint64, cadence kernel.TurnCadence) error {
	var (
		nextEng *Engine
		err     error
	)
	if prev := c.Engine; prev != nil && prev.Bundle != nil {
		nextEng, err = NewEngineFromBundle(prev.Bundle, seed, cadence)
	} else {
		nextEng, err = NewModernEngine(seed, cadence)
	}
	if err != nil {
		return err
	}
	if prev := c.Engine; prev != nil {
		if prev.DisplayCurrency() != "" {
			nextEng.SetDisplayCurrency(prev.DisplayCurrency())
		}
		nextEng.SetDisplayPriceBasis(prev.DisplayPriceBasis())
		if prev.MeasurementUnits() != "" {
			nextEng.SetMeasurementUnits(prev.MeasurementUnits())
		}
		nextEng.SetContentFilter(prev.ContentFilter())
		nextEng.SetLeaveOutFrightening(prev.LeaveOutFrightening())
		nextEng.SetPauseAndReflect(prev.PauseAndReflect())
		nextEng.SetBlockedNames(prev.BlockedNames())
		if prev.runLog != nil {
			nextEng.SetRunLogger(prev.runLog)
		}
	}
	c.Engine = nextEng
	return nil
}

// ActivePackOrder returns the ordered active pack IDs loaded in the current bundle.
func (c *InProcessClient) ActivePackOrder() []string {
	if c == nil || c.Engine == nil || c.Bundle == nil {
		return nil
	}
	out := make([]string, len(c.Bundle.Order))
	copy(out, c.Bundle.Order)
	return out
}

// ReloadWorldWithPacks reloads the active bundle from cfg and resets the simulation world cleanly (v2.4.0 F5).
func (c *InProcessClient) ReloadWorldWithPacks(cfg PackLoadConfig, seed uint64, cadence kernel.TurnCadence) error {
	if c == nil {
		return ErrTimelineArchiveNil
	}
	nextEng, err := NewEngineFromPackConfig(cfg, seed, cadence)
	if err != nil {
		return err
	}
	if prev := c.Engine; prev != nil {
		nextEng.SetDisplayCurrency(prev.DisplayCurrency())
		nextEng.SetDisplayPriceBasis(prev.DisplayPriceBasis())
		nextEng.SetMeasurementUnits(prev.MeasurementUnits())
		nextEng.SetContentFilter(prev.ContentFilter())
		nextEng.SetLeaveOutFrightening(prev.LeaveOutFrightening())
		nextEng.SetPauseAndReflect(prev.PauseAndReflect())
		nextEng.SetBlockedNames(prev.BlockedNames())
		if prev.runLog != nil {
			nextEng.SetRunLogger(prev.runLog)
		}
	}
	c.Engine = nextEng
	return nil
}

// AvailableLanguages returns the sorted list of available locale language tags in the loaded pack bundle.
func (e *Engine) AvailableLanguages() []string {
	if e != nil && e.Bundle != nil {
		if langs := e.Bundle.Languages(); len(langs) > 0 {
			return langs
		}
	}
	return []string{"en", "ru"}
}

// ResumeTimelineFromArchive replays timelineID from archive into a fresh Engine and swaps it into c.
func (c *InProcessClient) ResumeTimelineFromArchive(ctx context.Context, archive *TimelineArchive, timelineID string) (TimelineMeta, error) {
	if c == nil || c.Engine == nil {
		return TimelineMeta{}, ErrTimelineArchiveNil
	}
	cadence := kernel.CadenceQuarterly
	if c.State != nil {
		cadence = c.State.Clock.Cadence
	}
	fresh, meta, err := ReplayTimelineFromArchive(ctx, archive, c.Engine, timelineID, cadence)
	if err != nil {
		return TimelineMeta{}, err
	}
	if prev := c.Engine; prev != nil {
		if prev.DisplayCurrency() != "" {
			fresh.SetDisplayCurrency(prev.DisplayCurrency())
		}
		if prev.MeasurementUnits() != "" {
			fresh.SetMeasurementUnits(prev.MeasurementUnits())
		}
		if prev.runLog != nil {
			fresh.SetRunLogger(prev.runLog)
		}
	}
	fresh.AttachTimelineArchive(archive, timelineID)
	c.Engine = fresh
	return meta, nil
}

// IsIronman reports whether the active world is locked under Ironman rules.
func (e *Engine) IsIronman() bool {
	return e != nil && e.State != nil && e.State.IronmanMode
}

// ResetWorldToYear creates a fresh ModernEngine and optionally pre-evolves it headlessly to targetYear.
func (c *InProcessClient) ResetWorldToYear(seed uint64, cadence kernel.TurnCadence, targetYear int) error {
	if err := c.ResetWorld(seed, cadence); err != nil {
		return err
	}
	if targetYear > 2026 {
		return c.EvolveWorldToYear(targetYear)
	}
	return nil
}

// SetStorytellerPreset updates the active world storyteller preset safely via the Engine boundary.
func (e *Engine) SetStorytellerPreset(preset string) {
	if e == nil || e.State == nil {
		return
	}
	e.State.StorytellerPreset = preset
	e.mutSeq++
}

// SetCadence updates the active world turn cadence safely via the Engine boundary.
func (e *Engine) SetCadence(cadence kernel.TurnCadence) {
	if e == nil || e.State == nil || cadence <= 0 {
		return
	}
	e.State.Clock.Cadence = cadence
	e.mutSeq++
}

// SetPronounPolicy updates the active protagonist's pronoun policy ("current" | "historical") safely via the Engine boundary.
func (e *Engine) SetPronounPolicy(policy string) {
	if e == nil || e.State == nil {
		return
	}
	norm, ok := normalizePronounPolicyValue(policy)
	if !ok {
		return
	}
	actor := e.State.Entities.Get(e.State.ActiveActorID)
	if actor == nil {
		return
	}
	if pc, okPC, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); okPC {
		pc.PronounPolicy = norm
		_ = kernel.SetComponent(actor, e.Components, modern.CompPerson, pc)
		e.mutSeq++
	}
}

// PruneArchivedPersonalChronicle trims archived personal chronicle rows beyond keep when MaxChronicle == 0.
func (e *Engine) PruneArchivedPersonalChronicle(keep int) {
	if e == nil || e.State == nil || e.State.MaxChronicle != 0 {
		return
	}
	e.State.PruneArchivedPersonalChronicle(keep)
}

// StateCacheKey returns a comparable cache invalidation key covering all observable simulation state.
func (e *Engine) StateCacheKey() wire.StateCacheKey {
	if e == nil {
		return wire.StateCacheKey{}
	}
	k := wire.StateCacheKey{
		Epoch:       e.StateMutationSeq(),
		DisplayCurr: e.DisplayCurrency(),
		Units:       e.MeasurementUnits(),
	}
	if e.Components != nil {
		k.CompSeq = e.Components.WriteSeq()
	}
	ws := e.State
	if ws == nil {
		return k
	}
	if ws.Graph != nil {
		k.GraphRev = ws.Graph.Revision()
	}
	k.Tick = ws.Clock.Tick
	k.Cadence = ws.Clock.Cadence
	k.ActorID = ws.ActiveActorID
	if actor := ws.Entities.Get(ws.ActiveActorID); actor != nil {
		k.ActorAlive = actor.Alive
		if pc, ok, _ := kernel.BorrowComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); ok {
			k.PronounPolicy = pc.PronounPolicy
		}
	}
	k.Focus = ws.Focus
	k.ChronLen = len(ws.Chronicle)
	k.ChronSeq = ws.ChronSeqCounter
	k.IntrCount = len(ws.PendingInterrupts)
	k.OppCount = len(ws.Opportunities)
	k.Storyteller = ws.StorytellerPreset
	k.IronmanMode = ws.IronmanMode
	k.WorldOriginEpoch = ws.WorldOriginEpoch
	if _, scRT, okSc := modern.FindScenarioState(ws, e.Components); okSc && scRT.ScenarioID != "" {
		k.ScenarioID = scRT.ScenarioID
		k.ScenarioStatus = scRT.Status
		k.ScenarioMedal = scRT.BestMedal
	}
	return k
}

// StateSummary projects read-only scalar metadata, active interrupts, opportunities, and FX rates.
func (e *Engine) StateSummary() wire.ClientStateSummary {
	if e == nil || e.State == nil {
		return wire.ClientStateSummary{}
	}
	ws := e.State
	out := wire.ClientStateSummary{
		HasState:          true,
		Tick:              ws.Clock.Tick,
		Cadence:           ws.Clock.Cadence,
		Seed:              ws.Seed,
		ActiveActorID:     ws.ActiveActorID,
		Focus:             ws.Focus,
		StorytellerPreset: ws.StorytellerPreset,
		ChronSeqCounter:   ws.ChronSeqCounter,
		MaxChronicle:      ws.MaxChronicle,
		PendingInterrupts: slices.Clone(ws.PendingInterrupts),
		Opportunities:     slices.Clone(ws.Opportunities),
		USCPIIndex:        modern.USCPIIndex(ws, e.Components),
	}
	if out.USCPIIndex <= 0 {
		out.USCPIIndex = 1.0
	}
	if ws.Ledger != nil && len(ws.Ledger.FXRates) > 0 {
		out.FXRates = maps.Clone(ws.Ledger.FXRates)
	}
	if e.Bundle != nil {
		out.PackOrder = slices.Clone(e.Bundle.Order)
		out.PackSimHash = e.Bundle.SimPackHash()
	}
	if actor := ws.Entities.Get(ws.ActiveActorID); actor != nil {
		out.ActorAlive = actor.Alive
		out.ActiveHealth = actor.BaseStats["core:stat:health"]
		out.ActiveStress = actor.BaseStats["core:stat:stress"]
		if pc, ok, _ := kernel.BorrowComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); ok {
			out.IsSandboxMode = pc.Mode == modern.LaunchModeCustomBirth && !ws.IronmanMode
			out.PronounPolicy = pc.PronounPolicy
			out.ActiveAgeYears = pc.AgeYears
		}
	}
	out.IronmanMode = ws.IronmanMode
	out.WorldOriginEpoch = ws.WorldOriginEpoch
	if _, scRT, okSc := modern.FindScenarioState(ws, e.Components); okSc && scRT.ScenarioID != "" {
		out.ScenarioID = scRT.ScenarioID
		out.ScenarioStatus = scRT.Status
		out.ScenarioMedal = scRT.BestMedal
	}
	return out
}

// StateChronicleSince returns chronicle entries with Seq > prevSeq in chronological order in O(k) time.
func (e *Engine) StateChronicleSince(prevSeq uint64) []kernel.ChronicleEntry {
	if e == nil || e.State == nil {
		return nil
	}
	entries := e.State.Chronicle
	if len(entries) == 0 || entries[len(entries)-1].Seq <= prevSeq {
		return nil
	}
	start := len(entries) - 1
	for start > 0 && entries[start-1].Seq > prevSeq {
		start--
	}
	return slices.Clone(entries[start:])
}

// FormatTickDate formats tick using the active simulation calendar and language.
func (e *Engine) FormatTickDate(tick kernel.Tick, lang string) string {
	if e == nil || e.State == nil {
		return ""
	}
	return e.State.Clock.FormatLang(tick, lang)
}

// ConvertCurrencyFX converts amount from one currency to another using live simulation FX rates.
func (e *Engine) ConvertCurrencyFX(amount kernel.Amount, from, to kernel.ResourceID) kernel.Amount {
	if e == nil || e.State == nil {
		return amount
	}
	return modern.ConvertCurrencyFX(e.State, amount, from, to)
}

// ScaleUSD2026ToLocal scales a 2026 real USD minor amount into targetCcy using current US CPI and FX.
func (e *Engine) ScaleUSD2026ToLocal(usd2026 kernel.Amount, targetCcy kernel.ResourceID) kernel.Amount {
	if usd2026 <= 0 {
		return 0
	}
	if e == nil || e.State == nil {
		return usd2026
	}
	fx := 1.0
	if e.State.Ledger != nil && e.State.Ledger.FXRates[targetCcy] > 0 {
		fx = e.State.Ledger.FXRates[targetCcy]
	}
	usCPI := modern.USCPIIndex(e.State, e.Components)
	if usCPI <= 0 {
		usCPI = 1.0
	}
	v := modern.ScaleUSDReal2026ToLocal(usd2026, usCPI, fx)
	if v < 100 {
		return 100
	}
	return v
}

// SectorList returns the canonical sorted list of economy sectors from the loaded pack bundle.
func (e *Engine) SectorList() []wire.SectorOptionDTO {
	if e == nil || e.Bundle == nil {
		return nil
	}
	sectors := e.Bundle.SectorList()
	out := make([]wire.SectorOptionDTO, len(sectors))
	for i, s := range sectors {
		out[i] = wire.SectorOptionDTO{
			ID:         s.ID,
			NameKey:    s.NameKey,
			Volatility: s.Volatility,
		}
	}
	return out
}

// SectorName returns the localized name of sector id, falling back to id if unknown.
func (e *Engine) SectorName(id, lang string) string {
	if e == nil || e.Bundle == nil {
		return id
	}
	s, ok := e.Bundle.Sectors[id]
	if !ok {
		return id
	}
	if s.NameKey != "" {
		return e.RenderTextRef(lang, kernel.NewTextRef(s.NameKey, nil))
	}
	return id
}

// QueryBusinessSetupDefaults resolves the snapped sector, active private-practice license tag,
// and scaled default seed capital for starting a venture of archID in curSector.
func (e *Engine) QueryBusinessSetupDefaults(_ string, archID, curSector string) wire.BusinessSetupDefaultsDTO {
	out := wire.BusinessSetupDefaultsDTO{
		SnappedSectorID:    curSector,
		DefaultSeedCapital: kernel.Amount(1_000_000),
	}
	if e == nil || e.State == nil || e.Bundle == nil {
		return out
	}
	ws := e.State
	actor := ws.Entities.Get(ws.ActiveActorID)

	var iso3 string
	if actor != nil {
		if pc, okP, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); okP {
			if cEnt := ws.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
				if cc, okC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, e.Components, modern.CompCountry); okC {
					iso3 = cc.ISO3
				}
			}
			if cityEnt := ws.Entities.Get(pc.ResidenceCityID); cityEnt != nil {
				if ci, hasCi, _ := kernel.GetComponent[modern.CityComponent](cityEnt, e.Components, modern.CompCity); hasCi && ci.MedianFormalWage > 0 {
					cpi, redenom := 1.0, 1.0
					if cEnt := ws.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
						if cc, hasCC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, e.Components, modern.CompCountry); hasCC {
							cpi = cc.CPIIndex
							redenom = ws.RedenomFactor[cc.Currency]
						}
					}
					scaledWage := modern.ScaledNominalAmount(ci.MedianFormalWage, cpi, redenom)
					multBps := int64(20_000)
					if spec, okArch := modern.LookupBusinessArchetype(archID); okArch && spec.MinSeedMult > 0 {
						multBps = int64(spec.MinSeedMult*10_000 + 0.5)
					}
					if v, err := kernel.MulDiv(scaledWage, multBps, 10_000); err == nil && v > 0 {
						out.DefaultSeedCapital = v
					}
				}
			}
		}
	}

	var activeTags []string
	if actor != nil {
		activeTags = modern.ActiveCredTags(ws, e.Components, e.Bundle, actor, iso3)
	}
	if lic, ok := modern.MatchActivePrivatePracticeLicense(activeTags, "", curSector); ok {
		out.ActivePracticeLicenseTag = lic.Tag
	}

	targetSector := curSector
	if archID == modern.BizArchetypePrivatePractice {
		if curSector == "" || out.ActivePracticeLicenseTag == "" {
			if lic, ok := modern.FirstActivePrivatePracticeLicense(activeTags); ok {
				targetSector = lic.SectorID
			} else if !modern.ArchetypeSupportsSector(archID, curSector) {
				targetSector = modern.DefaultSectorForArchetype(archID)
			}
		}
	} else if !modern.ArchetypeSupportsSector(archID, curSector) {
		targetSector = modern.DefaultSectorForArchetype(archID)
	}
	out.SnappedSectorID = targetSector
	if targetSector != curSector {
		if lic, ok := modern.MatchActivePrivatePracticeLicense(activeTags, "", targetSector); ok {
			out.ActivePracticeLicenseTag = lic.Tag
		} else {
			out.ActivePracticeLicenseTag = ""
		}
	}
	return out
}

// QueryPartnerRelocatePreview reports whether the active actor has a living spouse/partner and their
// estimated relocation acceptance odds for targetCityID or globalCityID.
func (e *Engine) QueryPartnerRelocatePreview(lang string, targetCityID kernel.EntityID, globalCityID string) wire.PartnerRelocatePreviewDTO {
	if e == nil || e.State == nil || e.State.ActiveActorID == 0 {
		return wire.PartnerRelocatePreviewDTO{}
	}
	ws := e.State
	var pRel *kernel.Relation
	var partnerEnt *kernel.Entity
	for _, rel := range ws.Graph.Outgoing(ws.ActiveActorID, "") {
		if rel == nil || (rel.Kind != kernel.RelSpouse && rel.Kind != kernel.RelPartner) {
			continue
		}
		if target := ws.Entities.Get(rel.To); target != nil && target.Alive {
			pRel = rel
			partnerEnt = target
			break
		}
	}
	if pRel == nil || partnerEnt == nil {
		return wire.PartnerRelocatePreviewDTO{}
	}
	pPC, _, _ := kernel.GetComponent[modern.PersonComponent](partnerEnt, e.Components, modern.CompPerson)
	pRung := 0
	if car, okC, _ := kernel.GetComponent[modern.CareerComponent](partnerEnt, e.Components, modern.CompCareer); okC && car.EmployerID != 0 && e.Bundle != nil {
		if cDef, okCD := e.Bundle.Careers[car.CareerDefID]; okCD {
			pRung = cDef.Rung
		}
	}
	wageRatio := 1.0
	var curMedian, tgtMedian float64
	for _, c := range e.QueryWorld(lang).Cities {
		if c.IsCurrent && c.MedianWage > 0 {
			curMedian = float64(c.MedianWage)
		}
		if targetCityID != 0 && c.CityID == targetCityID && c.MedianWage > 0 {
			tgtMedian = float64(c.MedianWage)
		}
	}
	if tgtMedian == 0 && globalCityID != "" {
		for _, gc := range e.SearchGlobalCities(lang, "", 2000) {
			if gc.CityID == globalCityID && gc.MedianFormalWage > 0 {
				tgtMedian = float64(gc.MedianFormalWage)
				break
			}
		}
	}
	if curMedian > 0 && tgtMedian > 0 {
		wageRatio = kernel.Clamp(tgtMedian/curMedian, 0.25, 3.0)
	}
	res := modern.ComputePartnerRelocateOdds(modern.RelationStage(pRel), pRel.Strength, wageRatio, pRung, pPC.Traits)
	return wire.PartnerRelocatePreviewDTO{
		HasLivingPartner: true,
		RelocateOdds:     res.FinalOdds,
	}
}

// QueryJournalWindowChronicle returns localized personal chronicle entries within [centerTick-radius, centerTick+radius].
func (e *Engine) QueryJournalWindowChronicle(lang string, centerTick kernel.Tick, radius int) []wire.JournalChronicleEntryDTO {
	if e == nil || e.State == nil {
		return nil
	}
	ws := e.State
	winStart := centerTick - kernel.Tick(radius)
	if winStart < 0 {
		winStart = 0
	}
	winEnd := centerTick + kernel.Tick(radius)
	var out []wire.JournalChronicleEntryDTO
	for i := len(ws.Chronicle) - 1; i >= 0; i-- {
		entry := ws.Chronicle[i]
		if kernel.IsWorldNewsEntry(entry) {
			continue
		}
		if entry.Tick >= winStart && entry.Tick <= winEnd {
			out = append(out, wire.JournalChronicleEntryDTO{
				Tick:     entry.Tick,
				Date:     ws.Clock.FormatLang(entry.Tick, lang),
				Category: entry.Category,
				Text:     e.RenderTextRefAtTick(lang, entry.Text, entry.Tick),
			})
		}
	}
	return out
}

// RenderCatalogKey renders a locale catalog key with raw string parameters without exposing Engine.Bundle.
func (e *Engine) RenderCatalogKey(lang, key string, params map[string]string) string {
	if e != nil && e.Bundle != nil && e.Bundle.Catalog != nil {
		return e.Bundle.Catalog.Render(lang, key, params, nil)
	}
	return key
}
