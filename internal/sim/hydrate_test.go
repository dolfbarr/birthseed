package sim_test

import "birthseed/internal/sim"

func init() {
	if err := sim.EnsureEmbeddedModernHydrated(); err != nil {
		panic("hydrate embedded modern pack for sim_test: " + err.Error())
	}
}
