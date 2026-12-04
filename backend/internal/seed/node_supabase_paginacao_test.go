package seed

import (
	"context"
	"testing"

	"github.com/questarena/questarena/internal/models"
	"github.com/questarena/questarena/internal/store"
)

func TestPaginacaoQuestions(t *testing.T) {
	qs := paginacaoQuestions()
	if len(qs) != 20 {
		t.Fatalf("want 20 questions, got %d", len(qs))
	}
	wantCorrect := []int{0, 1, 1, 1, 1, 0, 1, 1, 1, 0, 1, 1, 0, 0, 1, 1, 1, 0, 1, 3}
	for i, d := range qs {
		if d.text == "" {
			t.Errorf("q%d: empty text", i+1)
		}
		if len(d.options) != 4 {
			t.Errorf("q%d: want 4 options, got %d", i+1, len(d.options))
		}
		if d.correctIndex != wantCorrect[i] {
			t.Errorf("q%d: want correct %d, got %d", i+1, wantCorrect[i], d.correctIndex)
		}
		if d.timeLimitSec != timeLimitOneMinThirty {
			t.Errorf("q%d: want %ds, got %ds", i+1, timeLimitOneMinThirty, d.timeLimitSec)
		}
		q := d.toQuestion("quiz", i)
		if q.Type != models.QuestionMultipleChoice {
			t.Errorf("q%d: want multiple choice", i+1)
		}
		if q.TimeLimitSec != timeLimitOneMinThirty {
			t.Errorf("q%d: stored time %d", i+1, q.TimeLimitSec)
		}
	}
}

func TestEnsurePaginacaoQuizIsIdempotent(t *testing.T) {
	ctx := context.Background()
	st := store.NewMemoryStore()
	const teacherID = "teacher-paginacao"

	for i := 0; i < 2; i++ {
		if err := EnsurePaginacaoQuiz(ctx, st, teacherID); err != nil {
			t.Fatalf("ensure run %d: %v", i+1, err)
		}
	}
	quizzes, err := st.ListQuizzes(ctx, teacherID)
	if err != nil {
		t.Fatalf("list quizzes: %v", err)
	}
	if len(quizzes) != 1 || !IsPaginacaoSeedQuiz(quizzes[0].ID) {
		t.Fatalf("quiz not seeded: %+v", quizzes)
	}
	qs, err := st.ListQuestions(ctx, quizzes[0].ID)
	if err != nil {
		t.Fatalf("list questions: %v", err)
	}
	if len(qs) != 20 {
		t.Fatalf("want 20 questions, got %d", len(qs))
	}
}
