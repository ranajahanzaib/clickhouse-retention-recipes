package reporting

import (
	"math"
	"testing"
)

func TestCalculate(t *testing.T) {
	p, e := Calculate(PlanInput{Events: 1000, Bytes: 1000000, Hot: 3, Warm: 11, Cold: 16, HotCost: 3, WarmCost: 2, ColdCost: 1})
	if e != nil || p.TotalGB != 30 || p.Monthly != 47 || p.HotOnly != 90 || p.Savings != 43 || p.MigrationGB != 2 {
		t.Fatalf("%+v %v", p, e)
	}
	for _, v := range []float64{-1, math.NaN(), math.Inf(1)} {
		if _, e := Calculate(PlanInput{Events: v}); e == nil {
			t.Fatal("accepted invalid input")
		}
	}
}
