package ltldensity_test

import (
	"fmt"
	"testing"

	"github.com/stjmelliott/ltldensity-go"
)

func TestClassifyStandardPallet(t *testing.T) {
	res, err := ltldensity.Classify(ltldensity.ShipmentInput{
		WeightPerUnitLbs: 500,
		LengthIn:         48,
		WidthIn:          40,
		HeightIn:         48,
		HandlingUnits:    1,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.DensityPCF != 9.38 || res.Standard18TierClass != 100 || res.NMFCDocket2025Class != 92.5 {
		t.Fatalf("unexpected pallet classification: %+v", res)
	}
	if !res.OverhangReclassRisk {
		t.Fatalf("expected +2in overhang to bump 9.38 PCF below 9.0 PCF into class 100")
	}
}

func TestLinearFootRuleTrigger(t *testing.T) {
	res, err := ltldensity.Classify(ltldensity.ShipmentInput{
		WeightPerUnitLbs: 400,
		LengthIn:         48,
		WidthIn:          48,
		HeightIn:         60,
		HandlingUnits:    7,
		Stackable:        false,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !res.LinearFootRuleTriggered || res.TrailerLinearFeet != 16.0 {
		t.Fatalf("expected LFR triggered at 16 linear feet, got %+v", res)
	}
}

func ExampleClassify() {
	res, _ := ltldensity.Classify(ltldensity.ShipmentInput{
		WeightPerUnitLbs: 500,
		LengthIn:         48,
		WidthIn:          40,
		HeightIn:         48,
		HandlingUnits:    1,
	})
	fmt.Printf("pcf=%.2f std=%.1f docket2025=%.1f overhang_risk=%v\n",
		res.DensityPCF, res.Standard18TierClass, res.NMFCDocket2025Class, res.OverhangReclassRisk)
	// Output:
	// pcf=9.38 std=100.0 docket2025=92.5 overhang_risk=true
}
