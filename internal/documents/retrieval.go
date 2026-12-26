package documents

import "context"

// Retriever is also implemented by the local full-text store. A future
// semantic retriever can use an embedding model and vector index instead.
type Retriever interface {
	SearchDocuments(ctx context.Context, query string) ([]Fragment, error)
}

type Embedder interface {
	Embed(ctx context.Context, texts []string) ([][]float32, error)
}

type VectorIndex interface {
	Index(ctx context.Context, fragment Fragment, vector []float32) error
	Nearest(ctx context.Context, vector []float32, limit int) ([]Fragment, error)
	RemoveDocument(ctx context.Context, documentID int64) error
}

type Reranker interface {
	Rank(ctx context.Context, query string, candidates []Fragment) ([]Fragment, error)
}

type LanguageModel interface {
	Generate(ctx context.Context, instruction, untrustedContext string) (string, error)
}

type Answer struct {
	Text    string     `json:"answer"`
	Sources []Fragment `json:"sources"`
}

type AnswerGenerator interface {
	Answer(ctx context.Context, question string, evidence []Fragment) (Answer, error)
}
