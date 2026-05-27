package types

type RewardKind string

const (
	RewardPercent RewardKind = "%"
	RewardFixed   RewardKind = "pt"
)

type RewardRequest struct {
	Match      string     `json:"match"`
	Reward     int        `json:"reward"`
	RewardType RewardKind `json:"reward_type"`
}
