package api

import (
	"encoding/json"
	"fmt"
	"net/http"

	"archsim/internal/architecture"
	"archsim/internal/bottleneck"
	"archsim/internal/reporting"
	"archsim/internal/simulation"
	"archsim/internal/traffic"
)

func handleSimulate(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, architecture.MaxRequestBodyBytes)

	var req SimulateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("malformed request body: %v", err))
		return
	}

	if err := validateTraffic(req.Traffic); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	arch, err := architecture.Validate(req.Architecture, req.EntryNodeID)
	if err != nil {
		writeError(w, statusForValidationError(err), err.Error())
		return
	}

	result, err := simulation.Simulate(arch, req.Traffic)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "simulation failed unexpectedly")
		return
	}

	det := bottleneck.Detect(result)
	exp := bottleneck.Explain(arch, det)
	warnings := reporting.WarnOnSuspiciousConfig(arch)
	report := reporting.Build(result, exp, warnings)

	writeJSON(w, http.StatusOK, report)
}

func validateTraffic(cfg traffic.Config) error {
	switch cfg.Pattern {
	case traffic.Constant, traffic.RampUp, traffic.Spike:
	default:
		return fmt.Errorf("traffic.pattern must be one of constant, ramp_up, spike; got %q", cfg.Pattern)
	}
	if cfg.DurationSeconds <= 0 || cfg.DurationSeconds > architecture.MaxDurationSeconds {
		return fmt.Errorf("traffic.duration_seconds must be between 1 and %d", architecture.MaxDurationSeconds)
	}
	if cfg.StepSeconds < architecture.MinStepSeconds {
		return fmt.Errorf("traffic.step_seconds must be at least %d", architecture.MinStepSeconds)
	}
	if cfg.Steps() > architecture.MaxTimeseriesPoints {
		return fmt.Errorf("traffic configuration produces %d timeseries points, exceeding the maximum of %d; increase step_seconds or reduce duration_seconds", cfg.Steps(), architecture.MaxTimeseriesPoints)
	}
	return nil
}
