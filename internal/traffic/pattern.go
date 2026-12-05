// Package traffic samples a configured workload pattern (constant, ramp-up,
// spike) into a per-second arrival-rate series that the simulation engine
// feeds through the architecture graph.
package traffic

import "fmt"

type PatternKind string

const (
	Constant PatternKind = "constant"
	RampUp   PatternKind = "ramp_up"
	Spike    PatternKind = "spike"
)

// Config is the wire-level traffic configuration submitted by a client.
type Config struct {
	Pattern         PatternKind `json:"pattern"`
	DurationSeconds int         `json:"duration_seconds"`
	StepSeconds     int         `json:"step_seconds"`
	Params          Params      `json:"params"`
}

// Params holds the union of fields used by any pattern; only the fields
// relevant to Config.Pattern are read.
type Params struct {
	// constant
	RPS float64 `json:"rps"`

	// ramp_up
	StartRPS float64 `json:"start_rps"`
	EndRPS   float64 `json:"end_rps"`

	// spike
	BaselineRPS      float64 `json:"baseline_rps"`
	SpikeRPS         float64 `json:"spike_rps"`
	SpikeStartSecond int     `json:"spike_start_second"`
	SpikeEndSecond   int     `json:"spike_end_second"`
}

// Sample returns the offered arrival rate (requests/sec) at atSecond
// elapsed seconds into the run (0 <= atSecond <= DurationSeconds).
func (c Config) Sample(atSecond int) (float64, error) {
	switch c.Pattern {
	case Constant:
		return c.Params.RPS, nil
	case RampUp:
		if c.DurationSeconds <= 0 {
			return c.Params.EndRPS, nil
		}
		frac := float64(atSecond) / float64(c.DurationSeconds)
		if frac > 1 {
			frac = 1
		}
		return c.Params.StartRPS + frac*(c.Params.EndRPS-c.Params.StartRPS), nil
	case Spike:
		if atSecond >= c.Params.SpikeStartSecond && atSecond <= c.Params.SpikeEndSecond {
			return c.Params.SpikeRPS, nil
		}
		return c.Params.BaselineRPS, nil
	default:
		return 0, fmt.Errorf("unknown traffic pattern %q", c.Pattern)
	}
}

// Steps returns the number of discrete time steps in the run.
func (c Config) Steps() int {
	if c.StepSeconds <= 0 {
		return 0
	}
	return c.DurationSeconds / c.StepSeconds
}
