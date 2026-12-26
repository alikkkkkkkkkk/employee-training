package store

import (
	"database/sql"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"employee-training/internal/documents"
)

func TestDocumentIndexLifecycle(t *testing.T) {
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "library.db")
	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Seed(); err != nil {
		t.Fatal(err)
	}
	data := []byte("Приёмка товара\n\nПроверьте упаковку\n" + strings.Repeat("Склад ", 300))
	doc, err := db.AddDocument(ctx, 1, "Инструкция.txt", data)
	if err != nil || doc.Chunks < 2 {
		t.Fatalf("add document: %+v, %v", doc, err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	full, err := db.Document(ctx, doc.ID)
	if err != nil || len(full.Fragments) != doc.Chunks {
		t.Fatalf("read document: %+v, %v", full, err)
	}
	for _, query := range []string{"ПРИЕМКА упак", "ПРИЁМКА", "упак* -приём"} {
		results, err := db.SearchDocuments(ctx, query)
		if err != nil || len(results) != 1 || results[0] != full.Fragments[0] ||
			results[0].Source != "Строки 1–3" || !strings.Contains(results[0].Text, "Приёмка") {
			t.Fatalf("search %q: %+v, %v", query, results, err)
		}
	}
	for _, q := range []string{"", "*()", strings.Repeat("x ", 13), strings.Repeat("я", 151)} {
		if _, err := db.SearchDocuments(ctx, q); !errors.Is(err, documents.ErrQuery) {
			t.Errorf("query %q: %v", q, err)
		}
	}
	if err := db.DeleteDocument(ctx, doc.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Document(ctx, doc.ID); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("document still available")
	}
	for _, table := range []string{"documents", "document_fragments", "document_search"} {
		var count int
		err := db.db.QueryRow("SELECT COUNT(*) FROM " + table).Scan(&count)
		if err != nil || count != 0 {
			t.Fatalf("stale rows in %s: %d, %v", table, count, err)
		}
	}
}
