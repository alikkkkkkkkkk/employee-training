package web

import (
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"strconv"

	"employee-training/internal/documents"
)

func (a *app) documentRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/documents", a.api("library", a.listDocuments))
	mux.HandleFunc("POST /api/v1/documents", a.api("librarian", a.uploadDocument))
	mux.HandleFunc("GET /api/v1/documents/{id}", a.api("library", a.getDocument))
	mux.HandleFunc("DELETE /api/v1/documents/{id}", a.api("librarian", a.deleteDocument))
	mux.HandleFunc("GET /api/v1/search", a.api("library", a.searchDocuments))
	generator := documents.LocalGenerator(os.Getenv("OLLAMA_URL"), os.Getenv("OLLAMA_MODEL"))
	mux.HandleFunc("GET /api/v1/assistant", a.api("library", func(w http.ResponseWriter, _ *http.Request, _ session) {
		jsonResponse(w, 200, map[string]bool{"enabled": generator != nil})
	}))
	mux.HandleFunc("POST /api/v1/assistant", a.api("library", func(w http.ResponseWriter, r *http.Request, s session) {
		a.askAssistant(w, r, generator, s)
	}))
}

func (a *app) askAssistant(w http.ResponseWriter, r *http.Request, generator documents.AnswerGenerator, s session) {
	if generator == nil {
		apiError(w, 503, "Локальная модель не настроена. Воспользуйтесь поиском по документам.")
		return
	}
	var body struct{ Question string }
	if !decodeJSON(w, r, &body) {
		return
	}
	evidence, err := documents.Retrieve(r.Context(), a.store.Library(s.user), body.Question)
	if errors.Is(err, documents.ErrQuestion) {
		apiError(w, 400, err.Error())
		return
	}
	if err != nil {
		apiFailure(w, err)
		return
	}
	result, err := generator.Answer(r.Context(), body.Question, evidence)
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		apiError(w, 504, "Локальная модель не успела ответить")
	case err != nil:
		apiError(w, 502, documents.ErrModel.Error())
	default:
		jsonResponse(w, 200, result)
	}
}

func (a *app) listDocuments(w http.ResponseWriter, r *http.Request, s session) {
	list, err := a.store.Library(s.user).Documents(r.Context())
	if err != nil {
		apiFailure(w, err)
		return
	}
	jsonResponse(w, 200, list)
}

func (a *app) uploadDocument(w http.ResponseWriter, r *http.Request, s session) {
	// Bounded multipart overhead. Never save untrusted originals in a public directory.
	r.Body = http.MaxBytesReader(w, r.Body, documents.MaxFileSize+(64<<10))
	reader, err := r.MultipartReader()
	if err != nil {
		apiError(w, 415, "Отправьте файл в формате multipart/form-data")
		return
	}
	part, err := reader.NextPart()
	if err != nil || part.FormName() != "file" || part.FileName() == "" {
		apiError(w, 400, "Выберите один файл для загрузки")
		return
	}
	data, err := io.ReadAll(io.LimitReader(part, documents.MaxFileSize+1))
	var sizeErr *http.MaxBytesError
	if len(data) > documents.MaxFileSize || errors.As(err, &sizeErr) {
		apiError(w, 413, documents.ErrSize.Error())
		return
	}
	if err != nil {
		apiError(w, 400, "Файл загружен не полностью")
		return
	}
	if _, err := reader.NextPart(); !errors.Is(err, io.EOF) {
		apiError(w, 400, "Отправьте один файл за запрос")
		return
	}
	doc, err := a.store.Library(s.user).AddDocument(r.Context(), s.user.ID, part.FileName(), data)
	switch {
	case err == nil:
		jsonResponse(w, 201, doc)
	case errors.Is(err, documents.ErrSize):
		apiError(w, 413, err.Error())
	case errors.Is(err, documents.ErrFormat):
		apiError(w, 415, err.Error())
	case errors.Is(err, documents.ErrOCR), errors.Is(err, documents.ErrEmpty), errors.Is(err, documents.ErrPDF):
		apiError(w, 422, err.Error())
	case errors.Is(err, documents.ErrUnavailable):
		apiError(w, 503, err.Error())
	default:
		apiFailure(w, err)
	}
}

func documentID(w http.ResponseWriter, r *http.Request) int64 {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		apiError(w, 400, "Неверный номер документа")
		return 0
	}
	return id
}

func (a *app) getDocument(w http.ResponseWriter, r *http.Request, s session) {
	id := documentID(w, r)
	if id == 0 {
		return
	}
	doc, err := a.store.Library(s.user).Document(r.Context(), id)
	if err != nil {
		apiFailure(w, err)
		return
	}
	jsonResponse(w, 200, doc)
}

func (a *app) deleteDocument(w http.ResponseWriter, r *http.Request, s session) {
	id := documentID(w, r)
	if id == 0 {
		return
	}
	if err := a.store.Library(s.user).DeleteDocument(r.Context(), id); err != nil {
		apiFailure(w, err)
		return
	}
	w.WriteHeader(204)
}

func (a *app) searchDocuments(w http.ResponseWriter, r *http.Request, s session) {
	results, err := a.store.Library(s.user).SearchDocuments(r.Context(), r.URL.Query().Get("q"))
	if errors.Is(err, documents.ErrQuery) {
		apiError(w, 400, err.Error())
		return
	}
	if err != nil {
		apiFailure(w, err)
		return
	}
	jsonResponse(w, 200, results)
}
