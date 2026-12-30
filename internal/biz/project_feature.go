package biz

import "slices"

// ProjectFeature is a part of a project that its members can open.
type ProjectFeature struct {
	Key string
	// Enabled is what the project chose, also before the feature is available.
	Enabled bool
	// Available is false until the product has the feature.
	Available bool
}

// FeatureSetting is what a project chose for one feature.
type FeatureSetting struct {
	Key     string
	Enabled bool
}

// IntakeFeature is the key of the intake of a project.
const IntakeFeature = "intake"

// projectFeatures lists every feature in the order of a new project. It is the
// only place that says which exist and which are available.
var projectFeatures = []ProjectFeature{
	{Key: "work_items", Enabled: true, Available: true},
	{Key: "cycles", Enabled: true, Available: true},
	{Key: "modules", Enabled: true, Available: true},
	{Key: IntakeFeature, Enabled: true, Available: true},
	{Key: "views", Enabled: true},
	{Key: "analytics", Enabled: true},
}

// arrangeFeatures returns every feature as the settings order and enable them.
// Those that the settings do not name follow as a new project has them.
func arrangeFeatures(settings []FeatureSetting) []ProjectFeature {
	remaining := slices.Clone(projectFeatures)
	arranged := make([]ProjectFeature, 0, len(remaining))
	for _, setting := range settings {
		i := slices.IndexFunc(remaining, func(f ProjectFeature) bool { return f.Key == setting.Key })
		if i < 0 {
			continue // The product no longer has the feature.
		}
		feature := remaining[i]
		feature.Enabled = setting.Enabled
		arranged = append(arranged, feature)
		remaining = slices.Delete(remaining, i, i+1)
	}
	return append(arranged, remaining...)
}

// requireEveryFeature returns UnknownFeatures unless the settings name each
// feature once and nothing else.
func requireEveryFeature(settings []FeatureSetting) error {
	named := map[string]bool{}
	for _, setting := range settings {
		named[setting.Key] = true
	}
	for _, feature := range projectFeatures {
		if !named[feature.Key] {
			return UnknownFeatures
		}
	}
	if len(settings) != len(projectFeatures) {
		return UnknownFeatures
	}
	return nil
}
