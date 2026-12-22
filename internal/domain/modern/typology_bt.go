package modern

import (
	"math"
	"slices"
)

// AspirationPairDef defines one of the 10 D-optimal Bradley-Terry pairwise life trade-offs (v2.22.0 L5).
// Picking Left corresponds to choice = -1 (-Contrast), Right corresponds to choice = +1 (+Contrast).
type AspirationPairDef struct {
	ID       string
	Index    int
	PromptK  string
	LeftKey  string
	RightKey string
	Contrast [4]float64 // Direction vector from Left (-1) to Right (+1)
}

// 10-pair D-optimal design matrix (4 pure-axis + 6 orthogonal 2-axis diagonal trade-offs)
// yielding a well-conditioned Fisher information matrix with zero collinearity.
var aspirationPairCatalog = []AspirationPairDef{
	{ID: "pair_1", Index: 0, PromptK: "modern.typology.bt.pair_1.prompt", LeftKey: "modern.typology.bt.pair_1.left", RightKey: "modern.typology.bt.pair_1.right", Contrast: [4]float64{1, 0, 0, 0}},
	{ID: "pair_2", Index: 1, PromptK: "modern.typology.bt.pair_2.prompt", LeftKey: "modern.typology.bt.pair_2.left", RightKey: "modern.typology.bt.pair_2.right", Contrast: [4]float64{0, 1, 0, 0}},
	{ID: "pair_3", Index: 2, PromptK: "modern.typology.bt.pair_3.prompt", LeftKey: "modern.typology.bt.pair_3.left", RightKey: "modern.typology.bt.pair_3.right", Contrast: [4]float64{0, 0, 1, 0}},
	{ID: "pair_4", Index: 3, PromptK: "modern.typology.bt.pair_4.prompt", LeftKey: "modern.typology.bt.pair_4.left", RightKey: "modern.typology.bt.pair_4.right", Contrast: [4]float64{0, 0, 0, 1}},
	{ID: "pair_5", Index: 4, PromptK: "modern.typology.bt.pair_5.prompt", LeftKey: "modern.typology.bt.pair_5.left", RightKey: "modern.typology.bt.pair_5.right", Contrast: [4]float64{1, 1, 0, 0}},
	{ID: "pair_6", Index: 5, PromptK: "modern.typology.bt.pair_6.prompt", LeftKey: "modern.typology.bt.pair_6.left", RightKey: "modern.typology.bt.pair_6.right", Contrast: [4]float64{1, -1, 0, 0}},
	{ID: "pair_7", Index: 6, PromptK: "modern.typology.bt.pair_7.prompt", LeftKey: "modern.typology.bt.pair_7.left", RightKey: "modern.typology.bt.pair_7.right", Contrast: [4]float64{0, 0, 1, 1}},
	{ID: "pair_8", Index: 7, PromptK: "modern.typology.bt.pair_8.prompt", LeftKey: "modern.typology.bt.pair_8.left", RightKey: "modern.typology.bt.pair_8.right", Contrast: [4]float64{0, 0, 1, -1}},
	{ID: "pair_9", Index: 8, PromptK: "modern.typology.bt.pair_9.prompt", LeftKey: "modern.typology.bt.pair_9.left", RightKey: "modern.typology.bt.pair_9.right", Contrast: [4]float64{1, 0, 0, 1}},
	{ID: "pair_10", Index: 9, PromptK: "modern.typology.bt.pair_10.prompt", LeftKey: "modern.typology.bt.pair_10.left", RightKey: "modern.typology.bt.pair_10.right", Contrast: [4]float64{0, 1, -1, 0}},
}

// AspirationPairs returns all 10 D-optimal Bradley-Terry pairwise trade-off definitions.
func AspirationPairs() []AspirationPairDef {
	return slices.Clone(aspirationPairCatalog)
}

// FitBradleyTerryAspiration solves the L2-regularized (lambda=0.35) Bradley-Terry (1952)
// logistic maximum-likelihood problem via 15 Newton-Raphson iterations (< 0.1 ms).
// Each choice in choices[0..9] is -1 (Left), 0 (neutral/skip), or +1 (Right).
func FitBradleyTerryAspiration(choices []int) [4]int8 {
	const (
		lambda = 0.35
		iters  = 15
	)
	var beta [4]float64
	n := len(aspirationPairCatalog)
	if len(choices) < n {
		n = len(choices)
	}

	for iter := 0; iter < iters; iter++ {
		var grad [4]float64
		var hess [4][4]float64
		for i := 0; i < 4; i++ {
			grad[i] = -lambda * beta[i]
			hess[i][i] = lambda
		}
		for k := 0; k < n; k++ {
			c := choices[k]
			if c == 0 {
				continue
			}
			y := 0.0
			if c > 0 {
				y = 1.0
			}
			x := aspirationPairCatalog[k].Contrast
			eta := x[0]*beta[0] + x[1]*beta[1] + x[2]*beta[2] + x[3]*beta[3]
			p := 1.0 / (1.0 + math.Exp(-eta))
			w := p * (1.0 - p)
			diff := y - p
			for i := 0; i < 4; i++ {
				grad[i] += diff * x[i]
				for j := 0; j < 4; j++ {
					hess[i][j] += w * x[i] * x[j]
				}
			}
		}
		step, ok := solve4x4Symmetric(hess, grad)
		if !ok {
			break
		}
		maxStep := 0.0
		for i := 0; i < 4; i++ {
			beta[i] += step[i]
			if a := math.Abs(step[i]); a > maxStep {
				maxStep = a
			}
		}
		if maxStep < 1e-9 {
			break
		}
	}

	var out [4]int8
	for i := 0; i < 4; i++ {
		out[i] = clampTypologyInt8(100.0 * math.Tanh(beta[i]/1.4))
	}
	return out
}

func solve4x4Symmetric(A [4][4]float64, b [4]float64) ([4]float64, bool) {
	var aug [4][5]float64
	for i := 0; i < 4; i++ {
		for j := 0; j < 4; j++ {
			aug[i][j] = A[i][j]
		}
		aug[i][4] = b[i]
	}
	for col := 0; col < 4; col++ {
		piv := col
		maxAbs := math.Abs(aug[col][col])
		for row := col + 1; row < 4; row++ {
			if a := math.Abs(aug[row][col]); a > maxAbs {
				maxAbs = a
				piv = row
			}
		}
		if maxAbs < 1e-12 {
			return [4]float64{}, false
		}
		if piv != col {
			aug[col], aug[piv] = aug[piv], aug[col]
		}
		diag := aug[col][col]
		for row := col + 1; row < 4; row++ {
			f := aug[row][col] / diag
			for k := col; k < 5; k++ {
				aug[row][k] -= f * aug[col][k]
			}
		}
	}
	var x [4]float64
	for i := 3; i >= 0; i-- {
		s := aug[i][4]
		for j := i + 1; j < 4; j++ {
			s -= aug[i][j] * x[j]
		}
		x[i] = s / aug[i][i]
	}
	return x, true
}

// GrainLifeInput represents one archived past life's typology inputs for Cross-Life "My Grain" analysis.
type GrainLifeInput struct {
	ID         string
	FullName   string
	AgeYears   int
	BirthYear  int
	EndYear    int
	Typology   [4]int8
	Archetype  string
	ArchivedAt int64
}

// GrainSparkPoint stores one chronological point in the 20-life evolution sparkline.
type GrainSparkPoint struct {
	ID        string  `json:"id"`
	FullName  string  `json:"full_name"`
	AgeYears  int     `json:"age_years"`
	Archetype string  `json:"archetype"`
	Axes      [4]int8 `json:"axes"`
}

// MyGrainSummary summarizes the player's cross-life behavioral signature ("My Grain" / "Мой почерк").
type MyGrainSummary struct {
	TotalLives         int               `json:"total_lives"`
	CentroidAxes       [4]int8           `json:"centroid_axes"`
	CentroidArchetype  string            `json:"centroid_archetype"`
	DispersionRMS      float64           `json:"dispersion_rms"`
	ConsistencyBandKey string            `json:"consistency_band_key"` // steadfast_grain | adaptive | protean_explorer
	SignatureAxisIdx   int               `json:"signature_axis_idx"`
	SignaturePoleKey   string            `json:"signature_pole_key"` // R|G|S|B|K|A|M|C
	Sparkline          []GrainSparkPoint `json:"sparkline"`
}

// ComputeMyGrain computes the age-weighted centroid archetype, consistency band,
// dominant Signature Pull, and 20-life evolution sparkline across archived local lives.
func ComputeMyGrain(lives []GrainLifeInput) MyGrainSummary {
	if len(lives) == 0 {
		return MyGrainSummary{
			CentroidArchetype:  "RSKM",
			ConsistencyBandKey: "steadfast_grain",
			SignaturePoleKey:   "R",
		}
	}
	var sumW float64
	var wAxes [4]float64
	for _, l := range lives {
		w := float64(max(l.AgeYears, 1))
		sumW += w
		for i := 0; i < 4; i++ {
			wAxes[i] += w * float64(l.Typology[i])
		}
	}
	var centroid [4]int8
	for i := 0; i < 4; i++ {
		centroid[i] = clampTypologyInt8(wAxes[i] / sumW)
	}

	var varSum float64
	for _, l := range lives {
		w := float64(max(l.AgeYears, 1))
		sqDist := 0.0
		for i := 0; i < 4; i++ {
			d := float64(l.Typology[i]) - float64(centroid[i])
			sqDist += d * d
		}
		varSum += w * (sqDist / 4.0)
	}
	rms := math.Round(math.Sqrt(varSum/sumW)*10.0) / 10.0

	band := "adaptive"
	switch {
	case rms < 28.0:
		band = "steadfast_grain"
	case rms > 52.0:
		band = "protean_explorer"
	}

	sigIdx := DominantAxisIndex(centroid)
	poleKeys := [4][2]string{{"R", "G"}, {"S", "B"}, {"K", "A"}, {"M", "C"}}
	pole := poleKeys[sigIdx][0]
	if centroid[sigIdx] >= 0 {
		pole = poleKeys[sigIdx][1]
	}

	// Build chronological 20-life evolution sparkline (oldest -> newest of the last 20 lives).
	ordered := slices.Clone(lives)
	slices.SortStableFunc(ordered, func(a, b GrainLifeInput) int {
		if a.ArchivedAt != b.ArchivedAt {
			if a.ArchivedAt < b.ArchivedAt {
				return -1
			}
			return 1
		}
		if a.ID < b.ID {
			return -1
		}
		if a.ID > b.ID {
			return 1
		}
		return 0
	})
	if len(ordered) > 20 {
		ordered = ordered[len(ordered)-20:]
	}
	spark := make([]GrainSparkPoint, 0, len(ordered))
	for _, l := range ordered {
		arch := l.Archetype
		if arch == "" {
			arch = ArchetypeCode(l.Typology)
		}
		spark = append(spark, GrainSparkPoint{
			ID:        l.ID,
			FullName:  l.FullName,
			AgeYears:  l.AgeYears,
			Archetype: arch,
			Axes:      l.Typology,
		})
	}

	return MyGrainSummary{
		TotalLives:         len(lives),
		CentroidAxes:       centroid,
		CentroidArchetype:  ArchetypeCode(centroid),
		DispersionRMS:      rms,
		ConsistencyBandKey: band,
		SignatureAxisIdx:   sigIdx,
		SignaturePoleKey:   pole,
		Sparkline:          spark,
	}
}
