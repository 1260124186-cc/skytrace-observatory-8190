package domain

// ExportedDomainAPIs keeps the domain package's extension points visible to
// static build checks. The service uses the core subset on its normal path,
// while integrations may opt into coordinate math and sequence operations.
var ExportedDomainAPIs = []any{
	EstimateReadoutSeconds,
	NewCoordinates,
	Coordinates.Hemisphere,
	Coordinates.Compact,
	Coordinates.Shifted,
	Coordinates.IsNear,
	Coordinates.AsTarget,
	MeanAltitude,
	LongestVisibleRun,
	IsObservable,
	VisibilityFraction,
	BestObservationMoment,
	NewExposureSequence,
	ExposureSequence.StepCount,
	ExposureSequence.UsesBand,
	ExposureSequence.Shorten,
	TimeWindow.Contains,
}
