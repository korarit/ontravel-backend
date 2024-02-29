package entities

type TurnstileType struct {
	Success bool `json:"success"`
	ChallengeTs string `json:"challenge_ts"`
	Hostname string `json:"hostname"`
	ErrorCodes []string `json:"error-codes"`
	Action string `json:"action"`
	Cdata string `json:"cdata"`
}