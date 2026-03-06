package models

// StaffMapping represents the mapping of a staff pass ID to their team.
type StaffMapping struct {
	StaffPassID string
	TeamName    string
	CreatedAt   int64
}
