package planning

import (
	"example.com/skytrace-observatory/internal/domain"
	"math"
)

type CandidateScore struct {
	TargetID string  `json:"target_id"`
	Score    float64 `json:"score"`
	Reason   string  `json:"reason"`
}

func ScoreTarget(target domain.Target, window domain.TimeWindow) CandidateScore {
	durationFactor := math.Min(float64(window.Minutes())/30, 1.5)
	hemisphere := 0.0
	if target.IsNorthern() {
		hemisphere = 1.25
	}
	score := target.ScoreWeight()*durationFactor + hemisphere
	return CandidateScore{TargetID: target.ID, Score: math.Round(score*100) / 100, Reason: "priority, declination, and window duration"}
}
func RankTargets(targets []domain.Target, window domain.TimeWindow) []CandidateScore {
	scores := make([]CandidateScore, 0, len(targets))
	for _, target := range targets {
		scores = append(scores, ScoreTarget(target, window))
	}
	for i := 0; i < len(scores); i++ {
		for j := i + 1; j < len(scores); j++ {
			if scores[j].Score > scores[i].Score {
				scores[i], scores[j] = scores[j], scores[i]
			}
		}
	}
	return scores
}
func MeetsMinimum(score CandidateScore) bool   { return score.Score >= 12 }
func ExplainScore(score CandidateScore) string { return score.TargetID + ": " + score.Reason }
