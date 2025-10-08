package entity

import (
	"fmt"
	"strings"
)

const (
	RubricCollection = "rubric"
)

// RubricMetric merepresentasikan satu aspek penilaian dalam rubric.
type RubricMetric struct {
	Name        string        `json:"name"`        // Nama rubric (misal: "Technical Skills Match")
	Weight      float64       `json:"weight"`      // Bobot dalam persen, misal 40
	Description string        `json:"description"` // Penjelasan singkat rubric
	Scale       []RubricScale `json:"scale"`       // Skala penilaian 1–5
}

// RubricScale merepresentasikan deskripsi tiap level nilai (1–5).
type RubricScale struct {
	Score       int    `json:"score"`       // Nilai (1–5)
	Description string `json:"description"` // Deskripsi untuk nilai tersebut
}

// RubricSet kumpulan rubric lengkap (misalnya untuk satu job assessment).
type RubricSet struct {
	Title   string         `json:"title"`
	Metrics []RubricMetric `json:"metrics"`
}

type NormalizedRubric struct {
	Rubrics []RubricItem `json:"rubrics"`
}

type RubricItem struct {
	Category    string      `json:"category"`
	Weight      float64     `json:"weight,omitempty"`
	Description string      `json:"description"`
	Levels      []RubricLvl `json:"levels"`
}

type RubricLvl struct {
	Level       int    `json:"level"`
	Description string `json:"description"`
}

func (r *RubricItem) SummaryLevelString() string {
	var levels []string
	for _, lvl := range r.Levels {
		levels = append(levels, fmt.Sprintf("%d: %s", lvl.Level, lvl.Description))
	}
	return strings.Join(levels, "; ")
}