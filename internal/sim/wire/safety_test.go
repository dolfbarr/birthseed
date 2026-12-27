package wire_test

import (
	"reflect"
	"strings"
	"testing"

	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
)

var (
	amountType     = reflect.TypeOf(kernel.Amount(0))
	entityIDType   = reflect.TypeOf(kernel.EntityID(0))
	contractIDType = reflect.TypeOf(kernel.ContractID(0))
)

// TestV200WireRPCDTOSafetyReflection recursively verifies that every JSON-RPC wire DTO
// carries zero raw kernel.Amount, kernel.EntityID, or kernel.ContractID fields (preventing
// JavaScript >2^53 float truncation) and has explicit json tags on exported fields.
func TestV200WireRPCDTOSafetyReflection(t *testing.T) {
	t.Parallel()

	rpcDTOs := []any{
		wire.MoneyDTO{},
		wire.LocalizedText{},
		wire.DeltaLineDTO{},
		wire.OddsFactorDTO{},
		wire.OddsBreakdownDTO{},
		wire.ActionPreviewDTO{},
		wire.TickDeltaDTO{},
		wire.LocaleEntryDTO{},
		wire.LocaleCatalogDTO{},
		wire.LifeBookDTO{},
		wire.RPCRequest{},
		wire.RPCError{},
		wire.RPCResponse{},
		wire.RPCNotification{},
		wire.SessionHelloDTO{},
		wire.SessionPrefsDTO{},
		wire.CommandEnvelopeDTO{},
		wire.CommandReceiptDTO{},
		wire.AdvanceRequestDTO{},
		wire.ResyncBundleDTO{},
		wire.CommandCatalogDTO{},
		wire.TimelineMetaDTO{},
		wire.LaunchOptionsDTO{},
		wire.NamePoolRequestDTO{},
		wire.NamePoolEntryDTO{},
		wire.NamePoolResponseDTO{},
		wire.WildcardRollRequestDTO{},
		wire.WildcardRollResponseDTO{},
		wire.CharacterPresetDTO{},
		wire.PresetsListDTO{},
		wire.TimelineCreateRequestDTO{},
		wire.TimelineForkRequestDTO{},
		wire.TimelineDiffWireDTO{},
		wire.ExportBiographyRequestDTO{},
		wire.ExportBiographyResultDTO{},
		wire.InterruptDTO{},
		wire.OpportunityDTO{},
		wire.VitalStatusDTO{},
		wire.OverviewDTO{},
		wire.ChroniclePageDTO{},
		wire.MarketRowDTO{},
		wire.PortfolioDTO{},
		wire.WorldCountryRowDTO{},
		wire.SocialContactDTO{},
		wire.LedgerRowDTO{},
		wire.ScenarioRowDTO{},
		wire.WorkstationBundle{},
		wire.GenericViewDTO{},
		wire.SectorOptionDTO{},
		wire.PartnerRelocatePreviewDTO{},
		wire.JournalChronicleEntryDTO{},
	}

	seen := make(map[reflect.Type]bool)
	var walk func(path string, typ reflect.Type)
	walk = func(path string, typ reflect.Type) {
		for typ.Kind() == reflect.Pointer || typ.Kind() == reflect.Slice || typ.Kind() == reflect.Array {
			typ = typ.Elem()
		}
		if typ == amountType {
			t.Errorf("wire RPC field %s exposes raw kernel.Amount (must use MoneyDTO or string minor_units)", path)
			return
		}
		if typ == entityIDType {
			t.Errorf("wire RPC field %s exposes raw kernel.EntityID (must use EntityIDStr)", path)
			return
		}
		if typ == contractIDType {
			t.Errorf("wire RPC field %s exposes raw kernel.ContractID (must use ContractIDStr)", path)
			return
		}
		if typ.Kind() == reflect.Map {
			walk(path+"[key]", typ.Key())
			walk(path+"[val]", typ.Elem())
			return
		}
		if typ.Kind() != reflect.Struct {
			return
		}
		if seen[typ] {
			return
		}
		seen[typ] = true
		for i := 0; i < typ.NumField(); i++ {
			f := typ.Field(i)
			if !f.IsExported() {
				continue
			}
			tag := f.Tag.Get("json")
			if tag == "" {
				t.Errorf("wire RPC field %s.%s missing json struct tag", path, f.Name)
			}
			name := strings.Split(tag, ",")[0]
			if name != "-" && name != strings.ToLower(name) {
				t.Errorf("wire RPC field %s.%s json tag %q must be snake_case", path, f.Name, name)
			}
			walk(path+"."+f.Name, f.Type)
		}
	}

	for _, dto := range rpcDTOs {
		rt := reflect.TypeOf(dto)
		walk(rt.Name(), rt)
	}
}
