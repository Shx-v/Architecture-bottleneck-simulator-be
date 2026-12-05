package components

import "testing"

func TestAll_ReturnsAllSevenTypesSorted(t *testing.T) {
	all := All()
	if len(all) != 7 {
		t.Fatalf("expected 7 component types, got %d", len(all))
	}
	for i := 1; i < len(all); i++ {
		if all[i-1].Type >= all[i].Type {
			t.Fatalf("expected sorted types, got %q before %q", all[i-1].Type, all[i].Type)
		}
	}
}

func TestLookup_KnownAndUnknownType(t *testing.T) {
	if _, ok := Lookup(TypeDatabase); !ok {
		t.Fatal("expected database type to be found")
	}
	if _, ok := Lookup(Type("blob_storage")); ok {
		t.Fatal("expected unsupported type to not be found")
	}
}

func TestValidateConfig_AppliesDefaultsForMissingFields(t *testing.T) {
	out, err := ValidateConfig(TypeCache, map[string]float64{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := map[string]float64{
		FieldMaxThroughputRPS: 8000,
		FieldLatencyMS:        2,
		FieldHitRatio:         0.8,
	}
	for k, v := range want {
		if out[k] != v {
			t.Errorf("field %q: got %v, want %v", k, out[k], v)
		}
	}
}

func TestValidateConfig_AcceptsExplicitValueWithinBounds(t *testing.T) {
	out, err := ValidateConfig(TypeAPIServer, map[string]float64{
		FieldInstances: 5,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out[FieldInstances] != 5 {
		t.Errorf("got instances=%v, want 5", out[FieldInstances])
	}
	if out[FieldCapacityPerInstanceRPS] != 200 {
		t.Errorf("expected default capacity_per_instance_rps=200, got %v", out[FieldCapacityPerInstanceRPS])
	}
}

func TestValidateConfig_RejectsOutOfBoundsValue(t *testing.T) {
	_, err := ValidateConfig(TypeCache, map[string]float64{
		FieldHitRatio: 1.5, // bounds are 0..1
	})
	if err == nil {
		t.Fatal("expected error for out-of-bounds hit_ratio, got nil")
	}
}

func TestValidateConfig_RejectsUnknownField(t *testing.T) {
	_, err := ValidateConfig(TypeDatabase, map[string]float64{
		"made_up_field": 1,
	})
	if err == nil {
		t.Fatal("expected error for unknown field, got nil")
	}
}

func TestValidateConfig_RejectsUnknownType(t *testing.T) {
	_, err := ValidateConfig(Type("blob_storage"), map[string]float64{})
	if err == nil {
		t.Fatal("expected error for unknown component type, got nil")
	}
}
