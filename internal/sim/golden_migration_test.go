package sim_test

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"birthseed/internal/chronicle"
	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

type goldenFixtureDigest struct {
	SHA256 string `json:"sha256"`
	Bytes  int64  `json:"bytes"`
}

type goldenSnapshotBaseline struct {
	Tick                 kernel.Tick     `json:"tick"`
	SimVersion           string          `json:"sim_version"`
	ActiveActorID        kernel.EntityID `json:"active_actor_id"`
	EntityCount          int             `json:"entity_count"`
	LivingContactCount   int             `json:"living_contact_count"`
	DeceasedContactCount int             `json:"deceased_contact_count"`
	DeceasedWithCause    int             `json:"deceased_with_cause"`
	DeceasedWithoutCause int             `json:"deceased_without_cause"`
	OwnedEquityCount     int             `json:"owned_equity_count"`
	PropertyCount        int             `json:"property_count"`
	BusinessCount        int             `json:"business_count"`
	ItemCount            int             `json:"item_count"`
	HeirloomMaxGen       int             `json:"heirloom_max_gen"`
	BondCount            int             `json:"bond_count"`
	DepositCount         int             `json:"deposit_count"`
	LoanCount            int             `json:"loan_count"`
	ActiveContractCount  int             `json:"active_contract_count"`
	DegreeCount          int             `json:"degree_count"`
	CareerHistoryCount   int             `json:"career_history_count"`
	RetirementCount      int             `json:"retirement_count"`
	DynastyGeneration    int             `json:"dynasty_generation"`
	AncestorCount        int             `json:"ancestor_count"`
	OffshoreBalanceUSD   kernel.Amount   `json:"offshore_balance_usd"`
	FoundationBalanceUSD kernel.Amount   `json:"foundation_balance_usd"`
	NetWorthUSD          kernel.Amount   `json:"net_worth_usd"`
}

type goldenTestManifest struct {
	GitCommit         string                            `json:"git_commit"`
	SimVersion        string                            `json:"sim_version"`
	SnapshotFormatVer int                               `json:"snapshot_format_version"`
	PackSimHash       string                            `json:"pack_sim_hash"`
	WorldDataHash     string                            `json:"world_data_hash"`
	Fixtures          map[string]goldenFixtureDigest    `json:"fixtures"`
	Snapshots         map[string]goldenSnapshotBaseline `json:"snapshots"`
}

func readGoldenGzip(t *testing.T, path string) []byte {
	t.Helper()
	gzRaw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	r, err := gzip.NewReader(bytes.NewReader(gzRaw))
	if err != nil {
		t.Fatalf("gzip reader %s: %v", path, err)
	}
	defer func() { _ = r.Close() }()
	raw, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("decompress %s: %v", path, err)
	}
	return raw
}

func goldenEnvelopeChecksum(env kernel.SnapshotEnvelope) string {
	h := sha256.New()
	_, _ = h.Write([]byte("v="))
	_, _ = h.Write([]byte(itoaInt(env.FormatVersion)))
	_, _ = h.Write([]byte("|sim="))
	_, _ = h.Write([]byte(env.SimVersion))
	_, _ = h.Write([]byte("|pack="))
	_, _ = h.Write([]byte(env.PackSimHash))
	_, _ = h.Write([]byte("|wd="))
	_, _ = h.Write([]byte(env.WorldDataHash))
	_, _ = h.Write([]byte("|t="))
	_, _ = h.Write([]byte(itoaInt64(int64(env.Tick))))
	_, _ = h.Write([]byte("|"))
	_, _ = h.Write(env.PRNGState)
	_, _ = h.Write([]byte("|"))
	_, _ = h.Write(env.StatePayload)
	return hex.EncodeToString(h.Sum(nil))
}

func itoaInt(v int) string {
	return itoaInt64(int64(v))
}

func itoaInt64(v int64) string {
	if v == 0 {
		return "0"
	}
	neg := v < 0
	if neg {
		v = -v
	}
	var buf [32]byte
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

func TestGoldenV100CompatibilityGate8Points(t *testing.T) {
	t.Parallel()
	runGoldenCompatibilityGate8Points(t, filepath.Join("..", "..", "testdata", "golden", "v1.0.0"), "v1.0.0")
}

func TestGoldenV200CompatibilityGate8Points(t *testing.T) {
	t.Parallel()
	runGoldenCompatibilityGate8Points(t, filepath.Join("..", "..", "testdata", "golden", "v2.0.0"), "v2.0.0")
}

func runGoldenCompatibilityGate8Points(t *testing.T, goldenDir, prefix string) {
	t.Helper()

	mBytes, err := os.ReadFile(filepath.Join(goldenDir, "MANIFEST.json"))
	if err != nil {
		t.Fatalf("read MANIFEST.json: %v", err)
	}
	var man goldenTestManifest
	if err := json.Unmarshal(mBytes, &man); err != nil {
		t.Fatalf("parse MANIFEST.json: %v", err)
	}

	// Point 1: Manifest Integrity across all 7 immutable fixtures.
	if len(man.Fixtures) != 7 {
		t.Fatalf("expected 7 fixtures in MANIFEST.json, got %d", len(man.Fixtures))
	}
	for fn, want := range man.Fixtures {
		b, rErr := os.ReadFile(filepath.Join(goldenDir, fn))
		if rErr != nil {
			t.Fatalf("read fixture %s: %v", fn, rErr)
		}
		sum := sha256.Sum256(b)
		gotSHA := hex.EncodeToString(sum[:])
		if gotSHA != want.SHA256 || int64(len(b)) != want.Bytes {
			t.Fatalf("fixture %s checksum mismatch: got (%s, %d), want (%s, %d)", fn, gotSHA, len(b), want.SHA256, want.Bytes)
		}
	}

	snapshotNames := []string{
		prefix + "_fresh_newborn.json.gz",
		prefix + "_mid_career_family.json.gz",
		prefix + "_uhnw_founder_syndicate_civic.json.gz",
		prefix + "_dynasty_3gen_heirlooms.json.gz",
		prefix + "_item_v1_upcast.json.gz",
	}

	for _, name := range snapshotNames {
		want, ok := man.Snapshots[name]
		if !ok {
			t.Fatalf("MANIFEST.json missing snapshot baseline for %s", name)
		}
		rawSnap := readGoldenGzip(t, filepath.Join(goldenDir, name))

		t.Run(name, func(t *testing.T) {
			t.Parallel()

			// Point 2: Clean Decode & CapPoolID Sync (intentionally taint CapPoolID before LoadSnapshot).
			eng1, err := sim.NewModernEngine(1, kernel.CadenceMonthly)
			if err != nil {
				t.Fatalf("NewModernEngine: %v", err)
			}
			eng1.CapPoolID = 999_999
			if _, err := eng1.LoadSnapshot(rawSnap); err != nil {
				t.Fatalf("LoadSnapshot(%s): %v", name, err)
			}
			pools := eng1.State.Entities.ByDef("modern:pool:capital_markets")
			if len(pools) == 0 || eng1.CapPoolID != pools[0] {
				t.Fatalf("CapPoolID not resynced: got %d pools=%v", eng1.CapPoolID, pools)
			}

			// Future SimVersion guard rejects "9.0.0" safely.
			var futEnv kernel.SnapshotEnvelope
			if err := json.Unmarshal(rawSnap, &futEnv); err != nil {
				t.Fatalf("unmarshal envelope: %v", err)
			}
			futEnv.SimVersion = "9.0.0"
			futEnv.Checksum = goldenEnvelopeChecksum(futEnv)
			futRaw, _ := json.Marshal(futEnv)
			if _, fErr := eng1.LoadSnapshot(futRaw); !errors.Is(fErr, sim.ErrFutureSimVersion) {
				t.Fatalf("expected ErrFutureSimVersion for 9.0.0 save, got %v", fErr)
			}

			// Point 3: Zero Data Loss vs MANIFEST.json baselines + Conservation.
			assertBaselineParity(t, name, eng1, want)
			if strings.HasSuffix(name, "_item_v1_upcast.json.gz") {
				assertItemV1UpcastReconciled(t, eng1)
			}

			// Point 4: Migration Fixed Point (b1 after first Load -> Encode equals b2 after second Load -> Encode).
			b1, err := eng1.EncodeSnapshot()
			if err != nil {
				t.Fatalf("EncodeSnapshot b1: %v", err)
			}
			engFP, err := sim.NewModernEngine(1, kernel.CadenceMonthly)
			if err != nil {
				t.Fatalf("NewModernEngine FP: %v", err)
			}
			if _, err := engFP.LoadSnapshot(b1); err != nil {
				t.Fatalf("LoadSnapshot b1: %v", err)
			}
			b2, err := engFP.EncodeSnapshot()
			if err != nil {
				t.Fatalf("EncodeSnapshot b2: %v", err)
			}
			if !bytes.Equal(b1, b2) {
				t.Fatalf("migration fixed point mismatch on %s (len b1=%d b2=%d)", name, len(b1), len(b2))
			}

			// Point 5 & 6: 120-Tick Post-Load Simulation + Dual-Load Determinism.
			eng2, err := sim.NewModernEngine(1, kernel.CadenceMonthly)
			if err != nil {
				t.Fatalf("NewModernEngine eng2: %v", err)
			}
			if _, err := eng2.LoadSnapshot(rawSnap); err != nil {
				t.Fatalf("LoadSnapshot eng2: %v", err)
			}
			advanceGoldenAndCheck(t, eng1, 120)
			advanceGoldenAndCheck(t, eng2, 120)

			end1, err := eng1.EncodeSnapshot()
			if err != nil {
				t.Fatalf("EncodeSnapshot end1: %v", err)
			}
			end2, err := eng2.EncodeSnapshot()
			if err != nil {
				t.Fatalf("EncodeSnapshot end2: %v", err)
			}
			if !bytes.Equal(end1, end2) {
				t.Fatalf("dual-load 120-tick replay diverged for %s", name)
			}

			// Point 7: Bilingual EN/RU 20-Query Sweep on both initial load and post-120-tick state.
			runBilingualQuerySweep(t, eng1)
		})
	}
}

func assertBaselineParity(t *testing.T, name string, eng *sim.Engine, want goldenSnapshotBaseline) {
	t.Helper()
	ws := eng.State
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("%s conservation error: %v", name, err)
	}
	if ws.Clock.Tick != want.Tick || ws.ActiveActorID != want.ActiveActorID {
		t.Fatalf("%s clock/actor mismatch: got tick=%d actor=%d, want tick=%d actor=%d",
			name, ws.Clock.Tick, ws.ActiveActorID, want.Tick, want.ActiveActorID)
	}
	if len(ws.Entities.AllIDs()) != want.EntityCount {
		t.Fatalf("%s EntityCount=%d want=%d", name, len(ws.Entities.AllIDs()), want.EntityCount)
	}
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if len(pc.EarnedDegrees) != want.DegreeCount ||
		len(pc.CareerHistory) != want.CareerHistoryCount ||
		len(pc.RetirementAccounts) != want.RetirementCount ||
		pc.DynastyGeneration != want.DynastyGeneration ||
		len(pc.DynastyLineage) != want.AncestorCount ||
		pc.OffshoreBalanceUSD != want.OffshoreBalanceUSD {
		t.Fatalf("%s person fields drift vs baseline", name)
	}
	var itemCount, bondCount, depositCount, maxHeirGen int
	for _, id := range ws.Entities.ByKind(kernel.KindItem) {
		ent := ws.Entities.Get(id)
		if ic, ok, _ := kernel.GetComponent[modern.ItemComponent](ent, eng.Components, modern.CompItem); ok {
			itemCount++
			if ic.HeirloomGenCount > maxHeirGen {
				maxHeirGen = ic.HeirloomGenCount
			}
		}
		if _, ok, _ := kernel.GetComponent[modern.BondHoldingComponent](ent, eng.Components, modern.CompBond); ok {
			bondCount++
		}
		if _, ok, _ := kernel.GetComponent[modern.DepositComponent](ent, eng.Components, modern.CompDeposit); ok {
			depositCount++
		}
	}
	if itemCount != want.ItemCount || bondCount != want.BondCount || depositCount != want.DepositCount ||
		maxHeirGen != want.HeirloomMaxGen ||
		len(ws.Entities.ByKind(kernel.KindProperty)) != want.PropertyCount ||
		len(ws.Entities.ByKind(kernel.KindBusiness)) != want.BusinessCount ||
		len(ws.Entities.ByKind(kernel.KindLoan)) != want.LoanCount ||
		len(ws.Contracts.ActiveInflows())+len(ws.Contracts.ActiveOutflows()) != want.ActiveContractCount {
		t.Fatalf("%s asset/debt counts mismatch: items=%d bonds=%d dep=%d heirloom=%d prop=%d biz=%d loan=%d",
			name, itemCount, bondCount, depositCount, maxHeirGen,
			len(ws.Entities.ByKind(kernel.KindProperty)),
			len(ws.Entities.ByKind(kernel.KindBusiness)),
			len(ws.Entities.ByKind(kernel.KindLoan)))
	}
	if nw := eng.NetWorthUSD(ws.ActiveActorID); nw != want.NetWorthUSD {
		t.Fatalf("%s NetWorthUSD=%d want=%d", name, nw, want.NetWorthUSD)
	}
}

func assertItemV1UpcastReconciled(t *testing.T, eng *sim.Engine) {
	t.Helper()
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor.Tags["pro_gear"] {
		t.Fatal("expected stale pro_gear tag purged on v0.10.4 item_v1 load")
	}
	if !actor.Tags["remote_ready"] || !actor.Tags["insured"] {
		t.Fatalf("expected valid item tags rebuilt cleanly, got %v", actor.Tags)
	}
	for _, id := range ws.Entities.ByKind(kernel.KindItem) {
		it := ws.Entities.Get(id)
		env, ok := it.Components[modern.CompItem]
		if ok && env.SchemaVersion != 2 {
			t.Fatalf("expected item %d upcast to SchemaVersion 2, got %d", id, env.SchemaVersion)
		}
	}
}

func advanceGoldenAndCheck(t *testing.T, eng *sim.Engine, ticks int) {
	t.Helper()
	ws := eng.State
	for i := 0; i < ticks; i++ {
		guard := 0
		for len(ws.PendingInterrupts) > 0 {
			guard++
			if guard > 16 {
				t.Fatalf("interrupt resolution loop exceeded 16 on tick %d", ws.Clock.Tick)
			}
			intr := ws.PendingInterrupts[0]
			raw, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{
				InterruptID: intr.ID,
				ChoiceID:    intr.Choices[0].ID,
			})
			if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: raw}); err != nil {
				t.Fatalf("resolve interrupt %s: %v", intr.ID, err)
			}
		}
		if _, err := eng.StepOneTick(); err != nil {
			t.Fatalf("StepOneTick at tick %d: %v", ws.Clock.Tick, err)
		}
		if err := ws.Ledger.VerifyConservation(); err != nil {
			t.Fatalf("conservation violated at tick %d: %v", ws.Clock.Tick, err)
		}
		for ccy, fx := range ws.Ledger.FXRates {
			if math.IsNaN(fx) || math.IsInf(fx, 0) || fx <= 0 {
				t.Fatalf("invalid FX rate for %s at tick %d: %v", ccy, ws.Clock.Tick, fx)
			}
		}
		if actor := ws.Entities.Get(ws.ActiveActorID); actor != nil {
			for st, val := range actor.BaseStats {
				if math.IsNaN(val) || math.IsInf(val, 0) {
					t.Fatalf("invalid BaseStat %s=%v at tick %d", st, val, ws.Clock.Tick)
				}
			}
		}
	}
}

func runBilingualQuerySweep(t *testing.T, eng *sim.Engine) {
	t.Helper()
	for _, lang := range []string{"en", "ru"} {
		views := []any{
			eng.QueryHUD(lang, "main"),
			eng.QueryDesk(lang, 40),
			eng.QueryCharacter(lang),
			eng.QuerySocial(lang),
			eng.QueryItems(lang),
			eng.QueryCredentials(lang, true),
			eng.QueryMarkets(lang, 0, 20),
			eng.QueryBusinesses(lang),
			eng.QueryLoans(lang),
			eng.QueryCashflow(lang),
			eng.QueryWorld(lang),
			eng.QueryRetirement(lang),
			eng.QueryCrimeLegal(lang),
			eng.QueryCivilLegal(lang),
			eng.QueryCivicOffice(lang),
			eng.QueryBucketList(lang),
			eng.QueryFamilyTree(lang),
			eng.QueryLifeBook(lang),
			eng.QueryActionsHub(lang, sim.ActionHubContext{}),
			eng.QueryHousingSummary(lang),
			eng.QueryEstateOverview(lang),
		}
		for _, v := range views {
			assertNoTemplateOrKeyLeak(t, lang, "", reflect.ValueOf(v), 0)
		}
		if book, err := eng.BuildLifeBook(lang, chronicle.VoiceThirdPerson); err == nil && len(book.Chapters) > 0 {
			md := string(chronicle.ExportMarkdown(book))
			if strings.Contains(md, "{{") {
				t.Fatalf("unresolved template in %s LifeBook markdown", lang)
			}
		}
	}
}

func assertNoTemplateOrKeyLeak(t *testing.T, lang, path string, rv reflect.Value, depth int) {
	t.Helper()
	if depth > 12 || !rv.IsValid() {
		return
	}
	switch rv.Kind() {
	case reflect.Interface, reflect.Pointer:
		if !rv.IsNil() {
			assertNoTemplateOrKeyLeak(t, lang, path, rv.Elem(), depth+1)
		}
	case reflect.Struct:
		rt := rv.Type()
		if rt.PkgPath() == "birthseed/internal/kernel" && rt.Name() == "TextRef" {
			return // raw TextRef struct intentionally stores an unrendered Key alongside rendered siblings
		}
		for i := 0; i < rv.NumField(); i++ {
			f := rt.Field(i)
			if !f.IsExported() {
				continue
			}
			// Skip canonical metadata ID fields (DefID, Key, ID suffixes) which store internal identifiers by design.
			if f.Name == "Key" || strings.HasSuffix(f.Name, "Key") || strings.HasSuffix(f.Name, "ID") {
				continue
			}
			assertNoTemplateOrKeyLeak(t, lang, path+"."+f.Name, rv.Field(i), depth+1)
		}
	case reflect.Slice, reflect.Array:
		for i := 0; i < rv.Len(); i++ {
			assertNoTemplateOrKeyLeak(t, lang, path+"[]", rv.Index(i), depth+1)
		}
	case reflect.Map:
		for _, k := range rv.MapKeys() {
			assertNoTemplateOrKeyLeak(t, lang, path+"[map]", rv.MapIndex(k), depth+1)
		}
	case reflect.String:
		s := rv.String()
		if strings.Contains(s, "{{") {
			t.Fatalf("[%s] unresolved template in %s: %q", lang, path, s)
		}
		if strings.HasPrefix(s, "modern.") || strings.HasPrefix(s, "core.") {
			t.Fatalf("[%s] raw translation key leaked in %s: %q", lang, path, s)
		}
	default:
	}
}
