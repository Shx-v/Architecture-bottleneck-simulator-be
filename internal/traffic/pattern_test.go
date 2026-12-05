package traffic

import "testing"

func TestSample_Constant(t *testing.T) {
	c := Config{Pattern: Constant, DurationSeconds: 60, Params: Params{RPS: 1000}}
	for _, second := range []int{0, 30, 59} {
		got, err := c.Sample(second)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != 1000 {
			t.Errorf("at second %d: got %v, want 1000", second, got)
		}
	}
}

func TestSample_RampUp(t *testing.T) {
	c := Config{Pattern: RampUp, DurationSeconds: 100, Params: Params{StartRPS: 100, EndRPS: 10000}}

	start, _ := c.Sample(0)
	if start != 100 {
		t.Errorf("at second 0: got %v, want 100", start)
	}

	end, _ := c.Sample(100)
	if end != 10000 {
		t.Errorf("at second 100: got %v, want 10000", end)
	}

	mid, _ := c.Sample(50)
	if mid != 5050 {
		t.Errorf("at second 50: got %v, want 5050", mid)
	}
}

func TestSample_Spike(t *testing.T) {
	c := Config{
		Pattern: Spike,
		Params: Params{
			BaselineRPS:      500,
			SpikeRPS:         15000,
			SpikeStartSecond: 20,
			SpikeEndSecond:   30,
		},
	}

	before, _ := c.Sample(10)
	if before != 500 {
		t.Errorf("before spike: got %v, want 500", before)
	}

	during, _ := c.Sample(25)
	if during != 15000 {
		t.Errorf("during spike: got %v, want 15000", during)
	}

	after, _ := c.Sample(35)
	if after != 500 {
		t.Errorf("after spike: got %v, want 500", after)
	}
}

func TestSample_UnknownPattern(t *testing.T) {
	c := Config{Pattern: "bogus"}
	if _, err := c.Sample(0); err == nil {
		t.Fatal("expected error for unknown pattern")
	}
}

func TestSteps(t *testing.T) {
	c := Config{DurationSeconds: 60, StepSeconds: 1}
	if got := c.Steps(); got != 60 {
		t.Errorf("got %d steps, want 60", got)
	}

	c2 := Config{DurationSeconds: 60, StepSeconds: 5}
	if got := c2.Steps(); got != 12 {
		t.Errorf("got %d steps, want 12", got)
	}
}
