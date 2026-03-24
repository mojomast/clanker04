package eval

import (
	"context"

	"github.com/mojomast/clanker04/internal/eval/lintrunner"
	"github.com/mojomast/clanker04/internal/eval/scorer"
	"github.com/mojomast/clanker04/internal/eval/testrunner"
)

type Service struct {
	tests  *testrunner.TestRunner
	lints  *lintrunner.LintRunner
	scorer *scorer.Scorer
}

type EvaluationResult struct {
	TestResults *testrunner.TestResults
	LintResults *lintrunner.LintResults
	Score       float64
}

func NewService() *Service {
	return &Service{
		tests:  testrunner.NewTestRunner(),
		lints:  lintrunner.NewLintRunner(),
		scorer: scorer.NewScorer(),
	}
}

func NewServiceWithWeights(weights scorer.ScoreWeights) *Service {
	return &Service{
		tests:  testrunner.NewTestRunner(),
		lints:  lintrunner.NewLintRunner(),
		scorer: scorer.NewScorerWithWeights(weights),
	}
}

func (s *Service) Evaluate(ctx context.Context, worktreePath string) (*EvaluationResult, error) {
	testResults, err := s.tests.Run(ctx, worktreePath)
	if err != nil {
		testResults = &testrunner.TestResults{
			Output: err.Error(),
		}
	}

	lintResults, err := s.lints.Run(ctx, worktreePath)
	if err != nil {
		lintResults = &lintrunner.LintResults{
			Output: err.Error(),
		}
	}

	score := s.scorer.Score(scorer.ScoreInput{
		TestResults: testResults,
		LintResults: lintResults,
	})

	return &EvaluationResult{
		TestResults: testResults,
		LintResults: lintResults,
		Score:       score,
	}, nil
}
