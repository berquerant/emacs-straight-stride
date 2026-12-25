package score

import (
	"testing"

	"github.com/berquerant/emacs-straight-stride/internal/gitinfo"
)

func sampleLog() *gitinfo.Log {
	return &gitinfo.Log{
		URL: "https://example.com/owner/repo.git",
		Dir: "/tmp/repos/my-pkg",
		Local: gitinfo.LogElement{
			Hash: "abc123",
			Author: gitinfo.LogMember{
				Timestamp: 1700000000,
				Date:      "2023-11-14 22:13:20",
				RelDate:   "2 years ago",
			},
		},
		Remote: gitinfo.LogElement{
			TimeDiffFromLocal: gitinfo.LogTimeDiff{Day: 10},
			TimeDiffToNow:     gitinfo.LogTimeDiff{Day: 5},
		},
		RemoteTag: &gitinfo.LogElement{
			TimeDiffToNow: gitinfo.LogTimeDiff{Day: 7},
		},
		Diff: gitinfo.LogDiff{
			Commit: gitinfo.LogDiffList{Count: 4},
			Tag:    gitinfo.LogDiffList{Count: 2},
		},
	}
}

func TestCalculatorAndFilter(t *testing.T) {
	calc, err := NewCalculator(DefaultCalculatorFormula)
	if err != nil {
		t.Fatalf("NewCalculator failed: %v", err)
	}
	got, err := calc.Calculate(sampleLog())
	if err != nil {
		t.Fatalf("Calculate failed: %v", err)
	}
	// 4 + 3*2 + 3*10 + 2*5 = 50
	if got.Score != 50 {
		t.Errorf("Score = %v, want 50", got.Score)
	}
	if got.Basename != "my-pkg" {
		t.Errorf("Basename = %q, want my-pkg", got.Basename)
	}
	if got.RemoteTagDiffDay != 7 {
		t.Errorf("RemoteTagDiffDay = %d, want 7", got.RemoteTagDiffDay)
	}

	filter, err := NewFilter("score >= 50")
	if err != nil {
		t.Fatalf("NewFilter failed: %v", err)
	}
	ok, err := filter.Select(got)
	if err != nil {
		t.Fatalf("Select failed: %v", err)
	}
	if !ok {
		t.Errorf("expected filter to select log with score=%v", got.Score)
	}

	if _, err := NewFilter("score > 100"); err != nil {
		t.Fatalf("NewFilter failed: %v", err)
	}
	if _, err := NewCalculator("unknown_field + 1"); err == nil {
		t.Errorf("expected compile error for unknown field in calculator")
	}
	if _, err := NewFilter("unknown_field == 1"); err == nil {
		t.Errorf("expected compile error for unknown field in filter")
	}
	noTag := sampleLog()
	noTag.RemoteTag = nil
	if NewLog(noTag).RemoteTagDiffDay != 0 {
		t.Errorf("expected RemoteTagDiffDay=0 when RemoteTag is nil")
	}
}
