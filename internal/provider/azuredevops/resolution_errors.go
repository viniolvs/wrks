package azuredevops

import "fmt"

// ResolutionKind classifies a failed normalized lookup.
type ResolutionKind string

const (
	ResolutionNotFound  ResolutionKind = "not_found"
	ResolutionAmbiguous ResolutionKind = "ambiguous"
)

// ResolutionError identifies an unresolved Azure resource without leaking
// credentials or raw API payloads.
type ResolutionError struct {
	Resource string
	Query    string
	Kind     ResolutionKind
}

func (e *ResolutionError) Error() string {
	return fmt.Sprintf("%s %q: %s", e.Resource, e.Query, e.Kind)
}
