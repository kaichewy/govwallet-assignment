package apperrors

import "errors"

var (
	// ErrStaffNotFound is returned when a staff pass ID cannot be found in the mapping.
	ErrStaffNotFound = errors.New("staff pass ID not found")

	// ErrTeamAlreadyRedeemed is returned when a team has already redeemed their gift.
	ErrTeamAlreadyRedeemed = errors.New("team has already redeemed their gift")
)
