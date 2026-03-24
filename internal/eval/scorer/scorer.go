package scorer

import (
	"github.com/mojomast/clanker04/internal/eval/lintrunner"
	"github.com/mojomast/clanker04/internal/eval/testrunner"
)

type Scorer struct {
	Weights ScoreWeights
}

type ScoreWeights struct {
	TestPassRate float64
	Coverage     float64
	LintClean    float64
	CodeQuality  float64
}

type ScoreInput struct {
	TestResults *testrunner.TestResults
	LintResults *lintrunner.LintResults
}

func NewScorer() *Scorer {
	return &Scorer{
		Weights: ScoreWeights{
			TestPassRate: 0.4,
			Coverage:     0.2,
			LintClean:    0.1,
			CodeQuality:  0.3,
		},
	}
}

func NewScorerWithWeights(weights ScoreWeights) *Scorer {
	return &Scorer{
		Weights: weights,
	}
}

func (s *Scorer) Score(input ScoreInput) float64 {
	if input.TestResults == nil && input.LintResults == nil {
		return 0.0
	}

	var totalScore float64

	testPassRateScore := s.calculateTestPassRateScore(input.TestResults)
	totalScore += testPassRateScore * s.Weights.TestPassRate

	coverageScore := s.calculateCoverageScore(input.TestResults)
	totalScore += coverageScore * s.Weights.Coverage

	lintScore := s.calculateLintScore(input.LintResults)
	totalScore += lintScore * s.Weights.LintClean

	totalScore += s.Weights.CodeQuality

	return totalScore
}

func (s *Scorer) calculateTestPassRateScore(results *testrunner.TestResults) float64 {
	if results == nil {
		return 0.0
	}

	total := results.Passed + results.Failed + results.Skipped
	if total == 0 {
		return 0.0
	}

	return float64(results.Passed) / float64(total)
}

func (s *Scorer) calculateCoverageScore(results *testrunner.TestResults) float64 {
	if results == nil {
		return 0.0
	}

	if results.Coverage < 0 {
		return 0.0
	}

	if results.Coverage > 100 {
		return 1.0
	}

	return results.Coverage / 100.0
}

func (s *Scorer) calculateLintScore(results *lintrunner.LintResults) float64 {
	if results == nil {
		return 1.0
	}

	total := results.Errors + results.Warnings
	if total == 0 {
		return 1.0
	}

	errorPenalty := float64(results.Errors) * 0.1
	warningPenalty := float64(results.Warnings) * 0.02

	score := 1.0 - errorPenalty - warningPenalty
	if score < 0 {
		return 0.0
	}

	return score
}
