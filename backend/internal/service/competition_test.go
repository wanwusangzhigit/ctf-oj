package service

import (
	"errors"
	"testing"
	"time"

	"github.com/ctf-oj/backend/internal/domain"
)

func timePtr(t time.Time) *time.Time { return &t }

func TestValidateCompetitionInput(t *testing.T) {
	start := time.Date(2026, 1, 1, 8, 0, 0, 0, time.UTC)
	end := start.Add(2 * time.Hour)
	freeze := start.Add(time.Hour)
	tests := []struct {
		name    string
		in      CompetitionInput
		wantErr bool
	}{
		{name: "valid schedule", in: CompetitionInput{Name: "Contest", Slug: "contest", StartAt: &start, EndAt: &end, FreezeAt: &freeze}},
		{name: "name required", in: CompetitionInput{Slug: "contest"}, wantErr: true},
		{name: "slug required", in: CompetitionInput{Name: "Contest"}, wantErr: true},
		{name: "end before start", in: CompetitionInput{Name: "Contest", Slug: "contest", StartAt: &end, EndAt: &start}, wantErr: true},
		{name: "freeze before start", in: CompetitionInput{Name: "Contest", Slug: "contest", StartAt: &start, EndAt: &end, FreezeAt: timePtr(start.Add(-time.Minute))}, wantErr: true},
		{name: "freeze after end", in: CompetitionInput{Name: "Contest", Slug: "contest", StartAt: &start, EndAt: &end, FreezeAt: timePtr(end.Add(time.Minute))}, wantErr: true},
		{name: "no freeze", in: CompetitionInput{Name: "Contest", Slug: "contest", StartAt: &start, EndAt: &end}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateCompetitionInput(tt.in)
			if (err != nil) != tt.wantErr {
				t.Fatalf("validateCompetitionInput() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr && !errors.Is(err, domain.ErrInvalidArgument) {
				t.Fatalf("expected ErrInvalidArgument, got %v", err)
			}
		})
	}
}

func TestScoreboardCutoff(t *testing.T) {
	start := time.Date(2026, 1, 1, 8, 0, 0, 0, time.UTC)
	end := start.Add(2 * time.Hour)
	freeze := start.Add(time.Hour)
	tests := []struct {
		name string
		c    *domain.Competition
		now  time.Time
		want *time.Time
	}{
		{name: "nil competition", c: nil, now: start, want: nil},
		{name: "no freeze", c: &domain.Competition{StartAt: &start, EndAt: &end}, now: end, want: nil},
		{name: "before freeze", c: &domain.Competition{StartAt: &start, EndAt: &end, FreezeAt: &freeze}, now: freeze.Add(-time.Minute), want: nil},
		{name: "at freeze", c: &domain.Competition{StartAt: &start, EndAt: &end, FreezeAt: &freeze}, now: freeze, want: &freeze},
		{name: "between freeze and end", c: &domain.Competition{StartAt: &start, EndAt: &end, FreezeAt: &freeze}, now: end.Add(-time.Minute), want: &freeze},
		{name: "at end", c: &domain.Competition{StartAt: &start, EndAt: &end, FreezeAt: &freeze}, now: end, want: nil},
		{name: "after end", c: &domain.Competition{StartAt: &start, EndAt: &end, FreezeAt: &freeze}, now: end.Add(time.Minute), want: nil},
		{name: "open ended", c: &domain.Competition{StartAt: &start, FreezeAt: &freeze}, now: end.Add(time.Hour), want: &freeze},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := scoreboardCutoff(tt.c, tt.now)
			if (got == nil) != (tt.want == nil) {
				t.Fatalf("scoreboardCutoff() = %v, want %v", got, tt.want)
			}
			if got != nil && !got.Equal(*tt.want) {
				t.Fatalf("scoreboardCutoff() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestRegistrationOpen(t *testing.T) {
	start := time.Date(2026, 1, 1, 8, 0, 0, 0, time.UTC)
	end := start.Add(2 * time.Hour)
	archived := start.Add(-time.Hour)
	tests := []struct {
		name string
		c    *domain.Competition
		now  time.Time
		want bool
	}{
		{name: "nil competition", c: nil, now: start, want: false},
		{name: "before start", c: &domain.Competition{StartAt: &start, EndAt: &end}, now: start.Add(-time.Minute), want: true},
		{name: "exactly at start closes", c: &domain.Competition{StartAt: &start, EndAt: &end}, now: start, want: false},
		{name: "live closes", c: &domain.Competition{StartAt: &start, EndAt: &end}, now: start.Add(time.Hour), want: false},
		{name: "at end closes", c: &domain.Competition{StartAt: &start, EndAt: &end}, now: end, want: false},
		{name: "no schedule stays open", c: &domain.Competition{}, now: start, want: true},
		{name: "archived closes", c: &domain.Competition{StartAt: &start, EndAt: &end, ArchivedAt: &archived}, now: start.Add(-time.Minute), want: false},
		{name: "open ended before start", c: &domain.Competition{StartAt: &start}, now: start.Add(-time.Hour), want: true},
		{name: "open ended after start closes", c: &domain.Competition{StartAt: &start}, now: start.Add(time.Hour), want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := registrationOpen(tt.c, tt.now); got != tt.want {
				t.Fatalf("registrationOpen() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestRegistrationCodeRequired(t *testing.T) {
	tests := []struct {
		name string
		c    *domain.Competition
		want bool
	}{
		{name: "required with code", c: &domain.Competition{RegistrationRequired: true, RegistrationCode: "abc"}, want: true},
		{name: "required without code", c: &domain.Competition{RegistrationRequired: true}, want: false},
		{name: "optional with code ignored", c: &domain.Competition{RegistrationCode: "abc"}, want: false},
		{name: "optional without code", c: &domain.Competition{}, want: false},
		{name: "nil competition", c: nil, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := registrationCodeRequired(tt.c); got != tt.want {
				t.Fatalf("registrationCodeRequired() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestRawScoreForMode(t *testing.T) {
	c := &domain.Challenge{BaseScore: 500, MinScore: 100, Decay: 10}
	tests := []struct {
		name  string
		mode  string
		count int64
		want  int
	}{
		{name: "fixed ignores solve count", mode: "fixed", count: 8, want: 500},
		{name: "three blood first", mode: "three_blood", count: 0, want: 550},
		{name: "three blood second", mode: "three_blood", count: 1, want: 525},
		{name: "three blood third", mode: "three_blood", count: 2, want: 510},
		{name: "three blood fourth", mode: "three_blood", count: 3, want: 500},
		{name: "dynamic first", mode: "dynamic", count: 0, want: 500},
		{name: "dynamic decays", mode: "dynamic", count: 10, want: 247},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := rawScoreForMode(c, tt.mode, tt.count); got != tt.want {
				t.Fatalf("rawScoreForMode() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestBuildReviewItems(t *testing.T) {
	now := time.Date(2026, 11, 1, 12, 0, 0, 0, time.UTC)
	cases := []struct {
		name            string
		challenges      []*domain.Challenge
		contest         map[uint]*domain.CompetitionSolve
		practice        map[uint]*domain.Solve
		wantItems       int
		wantContestSum  int
		wantPracticeSum int
		wantCompetition []bool
		wantPractice    []bool
	}{
		{
			name:       "no challenges",
			challenges: nil,
		},
		{
			name:            "no solves at all",
			challenges:      []*domain.Challenge{{ID: 1, Title: "a"}, {ID: 2, Title: "b"}},
			wantItems:       2,
			wantCompetition: []bool{false, false},
			wantPractice:    []bool{false, false},
		},
		{
			name:       "both sides solved",
			challenges: []*domain.Challenge{{ID: 1, Title: "a", BaseScore: 300}},
			contest: map[uint]*domain.CompetitionSolve{
				1: {ChallengeID: 1, Score: 330, SolvedAt: now},
			},
			practice: map[uint]*domain.Solve{
				1: {ChallengeID: 1, Score: 280, SolvedAt: now},
			},
			wantItems: 1, wantContestSum: 330, wantPracticeSum: 280,
			wantCompetition: []bool{true}, wantPractice: []bool{true},
		},
		{
			name:       "unrelated solve ids are ignored",
			challenges: []*domain.Challenge{{ID: 1, Title: "a"}},
			contest: map[uint]*domain.CompetitionSolve{
				99: {ChallengeID: 99, Score: 999},
			},
			practice: map[uint]*domain.Solve{
				99: {ChallengeID: 99, Score: 999},
			},
			wantItems:       1,
			wantCompetition: []bool{false}, wantPractice: []bool{false},
		},
		{
			name:            "category is preserved when preloaded",
			challenges:      []*domain.Challenge{{ID: 1, Title: "a", Category: &domain.Category{Name: "Web"}}},
			wantItems:       1,
			wantCompetition: []bool{false}, wantPractice: []bool{false},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := &domain.Competition{Challenges: tc.challenges}
			items := buildReviewItems(c, tc.contest, tc.practice)
			if len(items) != tc.wantItems {
				t.Fatalf("items = %d, want %d", len(items), tc.wantItems)
			}
			for i, it := range items {
				if it.CompetitionSolved != tc.wantCompetition[i] {
					t.Errorf("item %d competitionSolved = %v, want %v", i, it.CompetitionSolved, tc.wantCompetition[i])
				}
				if it.PracticeSolved != tc.wantPractice[i] {
					t.Errorf("item %d practiceSolved = %v, want %v", i, it.PracticeSolved, tc.wantPractice[i])
				}
			}
			if got := sumReviewScores(c, tc.contest); got != tc.wantContestSum {
				t.Errorf("contest sum = %d, want %d", got, tc.wantContestSum)
			}
			if got := sumPracticeScores(c, tc.practice); got != tc.wantPracticeSum {
				t.Errorf("practice sum = %d, want %d", got, tc.wantPracticeSum)
			}
			if tc.name == "category is preserved when preloaded" && items[0].CategoryName != "Web" {
				t.Errorf("category lost: %q", items[0].CategoryName)
			}
		})
	}
}
