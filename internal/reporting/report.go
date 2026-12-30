package reporting

import (
	"fmt"
	"math"
)

type PlanInput struct {
	Compression float64 `json:"compression_ratio,omitempty"`
	Events      float64 `json:"events"`
	Bytes       float64 `json:"bytes"`
	Hot         float64 `json:"hot"`
	Warm        float64 `json:"warm"`
	Cold        float64 `json:"cold"`
	HotCost     float64 `json:"hot_cost"`
	WarmCost    float64 `json:"warm_cost"`
	ColdCost    float64 `json:"cold_cost"`
}
type Plan struct {
	GB          [3]float64 `json:"gb"`
	Costs       [3]float64 `json:"costs"`
	TotalGB     float64    `json:"total_gb"`
	Monthly     float64    `json:"monthly"`
	HotOnly     float64    `json:"hot_only"`
	Savings     float64    `json:"savings"`
	MigrationGB float64    `json:"migration_gb"`
}

func Calculate(i PlanInput) (Plan, error) {
	for _, v := range []float64{i.Events, i.Bytes, i.Hot, i.Warm, i.Cold, i.HotCost, i.WarmCost, i.ColdCost, i.Compression} {
		if v < 0 || v > 1e15 || math.IsNaN(v) || math.IsInf(v, 0) {
			return Plan{}, fmt.Errorf("inputs must be finite nonnegative numbers up to 1e15")
		}
	}
	ratio := i.Compression
	if ratio == 0 {
		ratio = 1
	}
	if ratio < 1 {
		return Plan{}, fmt.Errorf("compression ratio must be at least 1")
	}
	d := i.Events * i.Bytes / ratio / 1e9
	p := Plan{GB: [3]float64{d * i.Hot, d * i.Warm, d * i.Cold}, MigrationGB: 2 * d}
	for n, c := range []float64{i.HotCost, i.WarmCost, i.ColdCost} {
		p.TotalGB += p.GB[n]
		p.Costs[n] = p.GB[n] * c
		p.Monthly += p.Costs[n]
	}
	p.HotOnly = p.TotalGB * i.HotCost
	p.Savings = p.HotOnly - p.Monthly
	return p, nil
}
