package models

// Redemption represents a gift redemption record for a team.
type Redemption struct {
	TeamName   string `json:"team_name"`
	RedeemedAt int64  `json:"redeemed_at"`
}
