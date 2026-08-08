package service

import (
	"math"
	"testing"
	"time"
)

var epoch = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

func TestCalculateSM2FirstSuccessIsOneDay(t *testing.T) {
	got := CalculateSM2(4, 0, 0, defaultEase, epoch)
	if got.Interval != 1 {
		t.Errorf("interval = %d, want 1", got.Interval)
	}
	if got.Repetition != 1 {
		t.Errorf("repetition = %d, want 1", got.Repetition)
	}
	if !got.DueDate.Equal(epoch.AddDate(0, 0, 1)) {
		t.Errorf("dueDate = %v", got.DueDate)
	}
}

func TestCalculateSM2SecondSuccessIsSixDays(t *testing.T) {
	got := CalculateSM2(4, 1, 1, defaultEase, epoch)
	if got.Interval != 6 {
		t.Errorf("interval = %d, want 6", got.Interval)
	}
	if got.Repetition != 2 {
		t.Errorf("repetition = %d, want 2", got.Repetition)
	}
}

func TestCalculateSM2ThirdSuccessMultipliesByEase(t *testing.T) {
	got := CalculateSM2(4, 2, 6, 2.5, epoch)
	if got.Interval != 15 {
		t.Errorf("interval = %d, want round(6*2.5)=15", got.Interval)
	}
}

func TestCalculateSM2FailureResets(t *testing.T) {
	got := CalculateSM2(0, 5, 40, 2.8, epoch)
	if got.Interval != 1 {
		t.Errorf("interval = %d, want 1 after failure", got.Interval)
	}
	if got.Repetition != 0 {
		t.Errorf("repetition = %d, want 0 after failure", got.Repetition)
	}
}

func TestCalculateSM2EaseFloor(t *testing.T) {
	ease := defaultEase
	for range 20 {
		ease = CalculateSM2(0, 0, 1, ease, epoch).EaseFactor
	}
	if ease < minEase-1e-9 {
		t.Errorf("ease dropped to %v, below floor %v", ease, minEase)
	}
}

func TestCalculateSM2EaseFormulaMatchesReference(t *testing.T) {
	got := CalculateSM2(5, 0, 0, 2.5, epoch).EaseFactor
	want := 2.5 + 0.1 - 0*(0.08+0*0.02)
	if math.Abs(got-want) > 1e-9 {
		t.Errorf("ease = %v, want %v", got, want)
	}

	got = CalculateSM2(3, 0, 0, 2.5, epoch).EaseFactor
	want = 2.5 + 0.1 - 2*(0.08+2*0.02)
	if math.Abs(got-want) > 1e-9 {
		t.Errorf("ease = %v, want %v", got, want)
	}
}

func TestQualityScoreMapping(t *testing.T) {
	cases := map[string]int{"again": 0, "hard": 2, "good": 4, "easy": 5}
	for rating, want := range cases {
		got, ok := QualityScore(rating)
		if !ok || got != want {
			t.Errorf("QualityScore(%q) = %d,%v want %d", rating, got, ok, want)
		}
	}
	if _, ok := QualityScore("bogus"); ok {
		t.Error("bogus rating should not resolve")
	}
}

func TestApplyRatingMatchesLegacyBehaviour(t *testing.T) {
	again := ApplyRating("again", 10, 2.5, 4, epoch)
	if again.Interval != 1 || again.Repetition != 0 {
		t.Errorf("again = %+v", again)
	}
	if math.Abs(again.EaseFactor-2.2) > 1e-9 {
		t.Errorf("again ease = %v, want 2.2", again.EaseFactor)
	}

	hard := ApplyRating("hard", 10, 2.5, 4, epoch)
	if hard.Interval != 12 {
		t.Errorf("hard interval = %d, want round(10*1.2)=12", hard.Interval)
	}

	good := ApplyRating("good", 10, 2.5, 4, epoch)
	if good.Interval != 26 {
		t.Errorf("good interval = %d, want round(10*2.55)=26", good.Interval)
	}

	easy := ApplyRating("easy", 10, 2.5, 4, epoch)
	if easy.Interval != 39 {
		t.Errorf("easy interval = %d, want round(10*2.6*1.5)=39", easy.Interval)
	}
}

func TestApplyRatingNeverGoesBelowOneDay(t *testing.T) {
	got := ApplyRating("hard", 0, minEase, 0, epoch)
	if got.Interval < 1 {
		t.Errorf("interval = %d, must be >= 1", got.Interval)
	}
}

func TestRecallRateClamped(t *testing.T) {
	if got := RecallRate(minEase); got != 0 {
		t.Errorf("RecallRate(min) = %v, want 0", got)
	}
	if got := RecallRate(maxEase); got != 100 {
		t.Errorf("RecallRate(max) = %v, want 100", got)
	}
	if got := RecallRate(10); got != 100 {
		t.Errorf("RecallRate above max should clamp, got %v", got)
	}
	if got := RecallRate(0); got != 0 {
		t.Errorf("RecallRate below min should clamp, got %v", got)
	}
}
