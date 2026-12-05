package architecture

const (
	MaxNodes = 30
	MaxEdges = 60

	// MaxRequestBodyBytes bounds the size of an incoming /api/simulate body.
	// Enforced by the API layer via http.MaxBytesReader, listed here so the
	// limit lives alongside the other architecture-level limits.
	MaxRequestBodyBytes = 256 * 1024

	MaxDurationSeconds  = 300
	MinStepSeconds      = 1
	MaxTimeseriesPoints = 300
)
