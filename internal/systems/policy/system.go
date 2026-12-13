package policy

import (
	"fmt"
	"math"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
)

const (
	statInflation    kernel.StatID = "modern:stat:inflation"
	statPolicyRate   kernel.StatID = "modern:stat:policy_rate"
	statUnemployment kernel.StatID = "modern:stat:unemployment"
)

// System implements Central Bank inertial Taylor-rule policy rate management.
type System struct{}

func New() *System { return &System{} }

func (*System) Name() string        { return "policy" }
func (*System) Phase() kernel.Phase { return kernel.PhasePolicy }

func (*System) Tick(ctx *kernel.TickContext) error {
	ws := ctx.State
	_, mr, _ := modern.FindMacroRegime(ws, ctx.Components)
	for _, cid := range ws.Entities.ByKind(kernel.KindCountry) {
		ent := ws.Entities.Get(cid)
		if ent == nil || !ent.Alive {
			continue
		}
		cc, ok, err := kernel.GetComponent[modern.CountryComponent](ent, ctx.Components, modern.CompCountry)
		if err != nil || !ok {
			continue
		}

		scopes := []kernel.EntityID{cid, 0}
		cpi := ws.Modifiers.EvalValue(scopes, statInflation, ent.BaseStats[statInflation], -0.04, 0.45, true)
		unemp := ws.Modifiers.EvalValue(scopes, statUnemployment, ent.BaseStats[statUnemployment], 0.015, 0.35, true)
		prevRate := ent.BaseStats[statPolicyRate]

		// Inertial Taylor Rule (0.85 inertia + 0.15 target) bounded to [0.00, 0.40],
		// accelerating rate cuts toward 0% during a global Credit Crisis.
		target := cc.NeutralRate + 1.5*(cpi-cc.TargetInflation) - 0.5*(unemp-cc.NaturalUnemp)
		nextRate := 0.85*prevRate + 0.15*target
		if _, hasCredit := modern.HasActiveShock(mr, modern.ShockCreditCrisis, cid); hasCredit {
			crisisTarget := math.Min(target, 0.005)
			nextRate = 0.65*prevRate + 0.35*crisisTarget
		}
		if math.IsNaN(nextRate) || nextRate < 0.0 {
			nextRate = 0.0
		}
		if nextRate > 0.40 {
			nextRate = 0.40
		}
		ent.BaseStats[statPolicyRate] = nextRate

		if math.Abs(nextRate-prevRate) >= 0.015 {
			cause := kernel.NewTextRef("modern.cause.taylor_rule", map[string]kernel.ParamValue{
				"CPI": kernel.StrParam(fmt.Sprintf("%.1f", cpi*100)),
			})
			ctx.RecordWorldChronicle("macro", kernel.NewTextRef("modern.chron.policy_rate", map[string]kernel.ParamValue{
				"Country": kernel.EntityParam(cid),
				"NewRate": kernel.StrParam(fmt.Sprintf("%.2f", nextRate*100)),
			}), &cause)
			ctx.Bus.Emit(kernel.Event{
				Type:     modern.EventPolicyRateChanged,
				Tick:     ws.Clock.Tick,
				Seq:      ws.NextEventSeq(),
				SourceID: cid,
				Payload: modern.PolicyRateChangedPayload{
					CountryID: cid,
					OldRate:   prevRate,
					NewRate:   nextRate,
				},
			})
		}
	}
	return nil
}
