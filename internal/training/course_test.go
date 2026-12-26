package training

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestCatalogQuizzes(t *testing.T) {
	for _, course := range []Course{{ID: 1, Modules: Modules, Final: Final}, Damage, Inventory} {
		if len(course.Modules) != 3 || len(course.Final) != 10 {
			t.Fatalf("unexpected structure for course %d", course.ID)
		}
		quizzes := [][]Question{course.Final}
		for _, m := range course.Modules {
			if len(m.Questions) != 5 || m.Title == "" || len(m.Material) == 0 {
				t.Fatalf("missing content in course %d", course.ID)
			}
			quizzes = append(quizzes, m.Questions)
		}
		for _, questions := range quizzes {
			var answers []int
			for _, q := range questions {
				seen := map[string]bool{}
				for _, choice := range q.Options {
					if choice == "" || seen[choice] || q.Text == "" {
						t.Fatalf("invalid question: %s", q.Text)
					}
					seen[choice] = true
				}
				answers = append(answers, q.Correct)
			}
			if score, err := Score(questions, answers); err != nil || score != len(questions) {
				t.Fatalf("malformed answer key for course %d: %v", course.ID, err)
			}
			if _, err := Score(questions, answers[1:]); err == nil {
				t.Fatal("incomplete answers accepted")
			}
			answers[0] = 3
			if _, err := Score(questions, answers); err == nil {
				t.Fatal("out-of-range answer accepted")
			}
			encoded, err := json.Marshal(questions)
			if err != nil || strings.Contains(string(encoded), "Correct") {
				t.Fatalf("answer keys exposed or serialization failed: %v", err)
			}
		}
	}
}
