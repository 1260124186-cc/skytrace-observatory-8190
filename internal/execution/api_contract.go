package execution

// ExportedExecutionAPIs groups optional execution analysis helpers so the
// package's public surface is compiled together with the service runtime.
var ExportedExecutionAPIs = []any{
	CanCancel,
	(*Ledger).Last,
	AverageQuality,
	BestQuality,
	Summary.IsComplete,
	BuildTimeline,
	TimelineDuration,
	IsChronological,
	FinalLabel,
	HasTerminal,
	EventCountByKind,
}
