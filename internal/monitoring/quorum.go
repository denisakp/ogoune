package monitoring

import "github.com/denisakp/ogoune/internal/domain"

// Decide applies the "N of M" rule to one round (spec 099, contracts/quorum.md):
//
//	downs >= required            -> failed
//	downs + silent < required    -> ok (the quorum can no longer be reached)
//	otherwise                    -> undecided
//
// A silent location is neither a failure nor a success. The result does not
// depend on the order of outcomes.
func Decide(required int, outcomes []domain.LocationOutcome) domain.RoundOutcome {
	if required < 1 {
		required = 1
	}
	var downs, silent int
	for _, o := range outcomes {
		switch o {
		case domain.LocationDown:
			downs++
		case domain.LocationSilent:
			silent++
		}
	}
	switch {
	case downs >= required:
		return domain.RoundFailed
	case downs+silent < required:
		return domain.RoundOK
	default:
		return domain.RoundUndecided
	}
}

// DefaultRequired is a majority of the assigned locations.
func DefaultRequired(total int) int {
	if total < 1 {
		return 1
	}
	return total/2 + 1
}

// ClampRequired keeps an operator-chosen number within [1, total].
func ClampRequired(required, total int) int {
	if total < 1 {
		total = 1
	}
	if required < 1 {
		return 1
	}
	if required > total {
		return total
	}
	return required
}
