package planning

// ExportedPlanningAPIs identifies planner helpers that can be selected by a
// future scheduler without changing the stable plan service interface.
var ExportedPlanningAPIs = []any{
	HasBand,
	DetectConflicts,
	Involves,
	GroupByPlan,
	SafeToInsert,
	Forecast,
	VisibilityForecast.IsUseful,
	VisibilityForecast.RemainingAt,
	VisibilityForecast.ConfidenceAt,
	VisibilityForecast.BestSlice,
	(*PlanStore).CountByState,
	DefaultPolicy,
	Policy.UsableMinutes,
	Policy.FilterPreferred,
	Policy.Describe,
	Review,
	PlanReview.HasNote,
	RankTargets,
	MeetsMinimum,
	ExplainScore,
	StandardTemplates,
	SequenceTemplate.Fits,
	SequenceTemplate.Budget,
	SequenceTemplate.Select,
	FindTemplate,
	RecommendedTemplate,
}
