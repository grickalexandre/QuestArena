package seed

import (
	"context"
	"log"
	"slices"

	"github.com/questarena/questarena/internal/models"
	"github.com/questarena/questarena/internal/store"
)

const (
	timeLimitOneMin       = 60
	timeLimitOneMinThirty = 90
	timeLimitTwoMin       = 120
	timeLimitFiveMin      = 300
)

type draftQuestion struct {
	text            string
	options         []string
	correctIndex    int
	code            string
	codeLanguage    string
	diagram         string
	expectedAnswer  string
	expectedAnswers []string
	keyTerms        []string
	criteria        string
	threshold       float64
	timeLimitSec    int
}

func (d draftQuestion) toQuestion(quizID string, order int) *models.Question {
	limit := d.timeLimitSec
	if limit <= 0 {
		limit = timeLimitOneMin
	}
	q := &models.Question{
		QuizID:       quizID,
		Type:         models.QuestionMultipleChoice,
		Text:         d.text,
		Options:      append([]string{}, d.options...),
		CorrectIndex: d.correctIndex,
		CodeSnippet:  d.code,
		DiagramSvg:   d.diagram,
		Weight:       1,
		TimeLimitSec: limit,
		Order:        order,
	}
	if d.code != "" {
		q.CodeLanguage = models.NormalizeCodeLanguage(d.codeLanguage)
	}
	if d.diagram != "" {
		if svg, err := models.SanitizeDiagramSVG(d.diagram); err == nil {
			q.DiagramSvg = svg
		}
	}
	if d.expectedAnswer != "" {
		q.Type = models.QuestionEssay
		q.ExpectedAnswer = d.expectedAnswer
		if len(d.expectedAnswers) > 0 {
			q.ExpectedAnswers = append([]string{}, d.expectedAnswers...)
		}
		if len(d.keyTerms) > 0 {
			q.KeyTerms = append([]string{}, d.keyTerms...)
		}
		q.GradingCriteria = d.criteria
		q.Options = nil
		q.CorrectIndex = -1
		if d.threshold > 0 {
			q.SimilarityThreshold = d.threshold
		} else {
			q.SimilarityThreshold = 0.5
		}
		if d.timeLimitSec <= 0 {
			q.TimeLimitSec = timeLimitFiveMin
		}
	}
	return q
}

func sameContent(a, b *models.Question) bool {
	return a.Type == b.Type &&
		a.Text == b.Text &&
		a.CorrectIndex == b.CorrectIndex &&
		a.CodeSnippet == b.CodeSnippet &&
		a.CodeLanguage == b.CodeLanguage &&
		a.DiagramSvg == b.DiagramSvg &&
		a.Weight == b.Weight &&
		a.TimeLimitSec == b.TimeLimitSec &&
		a.ExpectedAnswer == b.ExpectedAnswer &&
		a.GradingCriteria == b.GradingCriteria &&
		a.SimilarityThreshold == b.SimilarityThreshold &&
		slices.Equal(a.Options, b.Options) &&
		slices.Equal(a.ExpectedAnswers, b.ExpectedAnswers) &&
		slices.Equal(a.KeyTerms, b.KeyTerms)
}

// pack is a fixed quiz that every teacher receives automatically on first access.
type pack struct {
	idPrefix  string
	title     string
	desc      string
	questions []draftQuestion
}

func (p pack) quizID(teacherID string) string {
	return p.idPrefix + teacherID
}

func (p pack) ensure(ctx context.Context, st store.Store, teacherID string) error {
	if teacherID == "" {
		return nil
	}
	id := p.quizID(teacherID)
	existing, err := st.GetQuiz(ctx, id)
	if err != nil || existing == nil {
		q := &models.Quiz{
			ID:          id,
			TeacherID:   teacherID,
			Title:       p.title,
			Description: p.desc,
		}
		if err := st.CreateQuiz(ctx, q); err != nil {
			return err
		}
	} else if existing.Title != p.title || existing.Description != p.desc {
		existing.Title = p.title
		existing.Description = p.desc
		if err := st.UpdateQuiz(ctx, existing); err != nil {
			return err
		}
	}
	qs, err := st.ListQuestions(ctx, id)
	if err != nil {
		return err
	}
	current := make(map[int]models.Question, len(qs))
	for _, q := range qs {
		if _, taken := current[q.Order]; !taken {
			current[q.Order] = q
		}
	}
	// Questions the teacher added after the seeded ones keep their own order and
	// are never touched here.
	for i, d := range p.questions {
		want := d.toQuestion(id, i)
		saved, ok := current[i]
		if !ok {
			if err := st.CreateQuestion(ctx, want); err != nil {
				return err
			}
			continue
		}
		if sameContent(&saved, want) {
			continue
		}
		want.ID = saved.ID
		if err := st.UpdateQuestion(ctx, want); err != nil {
			return err
		}
	}
	return nil
}

// EnsureAll writes the built-in classroom quizzes for this teacher (create or refresh).
func EnsureAll(ctx context.Context, st store.Store, teacherID string) {
	if teacherID == "" {
		return
	}
	if err := EnsureHerancaQuiz(ctx, st, teacherID); err != nil {
		log.Printf("seed heranca quiz: %v", err)
	}
	if err := EnsureNodeSupabaseQuiz(ctx, st, teacherID); err != nil {
		log.Printf("seed node+supabase quiz: %v", err)
	}
	if err := EnsureMerQuiz(ctx, st, teacherID); err != nil {
		log.Printf("seed mer quiz: %v", err)
	}
	if err := EnsureArquiteturaQuiz(ctx, st, teacherID); err != nil {
		log.Printf("seed analise-arquitetura quiz: %v", err)
	}
	if err := EnsureBancoDadosQuiz(ctx, st, teacherID); err != nil {
		log.Printf("seed banco-de-dados quiz: %v", err)
	}
	if err := EnsureRequisitosQuiz(ctx, st, teacherID); err != nil {
		log.Printf("seed engenharia de requisitos quiz: %v", err)
	}
	if err := EnsureToStringQuiz(ctx, st, teacherID); err != nil {
		log.Printf("seed heranca tostring quiz: %v", err)
	}
	if err := EnsureSorveteriaQuiz(ctx, st, teacherID); err != nil {
		log.Printf("seed heranca sorveteria quiz: %v", err)
	}
	if err := EnsureGerenciaConfiguracaoQuiz(ctx, st, teacherID); err != nil {
		log.Printf("seed gerencia de configuracao quiz: %v", err)
	}
	if err := EnsureEnadeRevisaoQuiz(ctx, st, teacherID); err != nil {
		log.Printf("seed enade revisao quiz: %v", err)
	}
	if err := EnsurePaginacaoQuiz(ctx, st, teacherID); err != nil {
		log.Printf("seed node supabase paginacao quiz: %v", err)
	}
}
