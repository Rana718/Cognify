package service

import (
	"math"
	"time"
)

const (
	minEase           = 1.3
	maxEase           = 3.5
	defaultEase       = 2.5
	masteredRepetitio = 3
	masteredInterval  = 7
)

type SRSState struct {
	Interval   int
	Repetition int
	EaseFactor float64
	DueDate    time.Time
}

var qualityScores = map[string]int{
	"again": 0,
	"hard":  2,
	"good":  4,
	"easy":  5,
}

func QualityScore(rating string) (int, bool) {
	score, ok := qualityScores[rating]
	return score, ok
}

func CalculateSM2(quality, repetition, interval int, easeFactor float64, now time.Time) SRSState {
	var newInterval, newRepetition int

	if quality >= 3 {
		switch repetition {
		case 0:
			newInterval = 1
		case 1:
			newInterval = 6
		default:
			newInterval = int(math.Round(float64(interval) * easeFactor))
		}
		newRepetition = repetition + 1
	} else {
		newInterval = 1
		newRepetition = 0
	}

	q := float64(quality)
	newEase := math.Max(minEase, easeFactor+0.1-(5-q)*(0.08+(5-q)*0.02))

	return SRSState{
		Interval:   newInterval,
		Repetition: newRepetition,
		EaseFactor: newEase,
		DueDate:    now.AddDate(0, 0, newInterval),
	}
}

func ApplyRating(rating string, interval int, difficulty float64, repetition int, now time.Time) SRSState {
	switch rating {
	case "again":
		difficulty = math.Max(minEase, difficulty-0.3)
		interval = 1
		repetition = 0
	case "hard":
		difficulty = math.Max(minEase, difficulty-0.1)
		interval = max(1, int(math.Round(float64(interval)*1.2)))
		repetition++
	case "good":
		difficulty += 0.05
		interval = int(math.Round(float64(interval) * difficulty))
		repetition++
	case "easy":
		difficulty += 0.1
		interval = int(math.Round(float64(interval) * difficulty * 1.5))
		repetition++
	}

	return SRSState{
		Interval:   interval,
		Repetition: repetition,
		EaseFactor: difficulty,
		DueDate:    now.AddDate(0, 0, interval),
	}
}

func RecallRate(avgDifficulty float64) float64 {
	raw := ((avgDifficulty - minEase) / (maxEase - minEase)) * 100
	rounded := math.Round(raw*10) / 10
	return math.Min(100, math.Max(0, rounded))
}
