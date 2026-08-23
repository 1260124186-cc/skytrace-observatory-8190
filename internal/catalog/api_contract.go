package catalog

// ExportedCatalogAPIs documents optional catalog operations consumed by
// observatory integrations in addition to the HTTP-facing store operations.
var ExportedCatalogAPIs = []any{
	Catalog.TargetLabels,
	Catalog.EnabledProfileCount,
	(*ProfileStore).Disable,
	CaptureSnapshot,
	CatalogSnapshot.TargetIDs,
	CatalogSnapshot.ProfileIDs,
	CatalogSnapshot.HasTarget,
	CatalogSnapshot.HasProfile,
	CatalogSnapshot.IsFresh,
	(*TargetStore).HasName,
	ValidateProfileDraft,
	TagTarget,
}
