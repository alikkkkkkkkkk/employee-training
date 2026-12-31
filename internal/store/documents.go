package store

import (
	"context"
	"database/sql"

	"employee-training/internal/documents"
)

// FTS4 and its unicode61 tokenizer are included in the default SQLite driver.
// The searchable text is normalized, while fragments retain the source spelling.
const documentSchema = `
CREATE TABLE documents (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    size INTEGER NOT NULL CHECK(size > 0),
    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    created_by INTEGER NOT NULL REFERENCES users(id)
);
CREATE TABLE document_fragments (
    id INTEGER PRIMARY KEY,
    document_id INTEGER NOT NULL REFERENCES documents(id) ON DELETE CASCADE,
    source TEXT NOT NULL,
    body TEXT NOT NULL
);
CREATE INDEX fragments_by_document ON document_fragments(document_id);
CREATE VIRTUAL TABLE document_search USING fts4(terms, tokenize=unicode61);
CREATE TRIGGER delete_search_entry AFTER DELETE ON document_fragments BEGIN
    DELETE FROM document_search WHERE docid = OLD.id;
END;
`

func (s *Store) AddDocument(ctx context.Context, userID int, name string, data []byte) (documents.Document, error) {
	// Complete potentially expensive parsing before taking SQLite's write lock.
	parts, err := documents.Extract(ctx, name, data)
	if err != nil {
		return documents.Document{}, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return documents.Document{}, err
	}
	defer tx.Rollback()
	if s.org > 1 {
		var allowed bool
		if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM members WHERE org=? AND user_id=? AND active AND role!='employee')", s.org, userID).Scan(&allowed); err != nil {
			return documents.Document{}, err
		}
		if !allowed {
			return documents.Document{}, ErrAccess
		}
	}
	doc := documents.Document{Name: name, Size: len(data), Chunks: len(parts)}
	err = tx.QueryRowContext(ctx, `
		INSERT INTO documents(name, size, created_by, org)
		VALUES (?, ?, ?, ?) RETURNING id, created_at`, name, doc.Size, userID, s.org).
		Scan(&doc.ID, &doc.CreatedAt)
	if err != nil {
		return documents.Document{}, err
	}
	insert, err := tx.PrepareContext(ctx, `INSERT INTO document_fragments(document_id, source, body) VALUES(?, ?, ?)`)
	if err != nil {
		return documents.Document{}, err
	}
	defer insert.Close()
	index, err := tx.PrepareContext(ctx, `INSERT INTO document_search(docid, terms) VALUES(?, ?)`)
	if err != nil {
		return documents.Document{}, err
	}
	defer index.Close()
	for _, part := range parts {
		result, err := insert.ExecContext(ctx, doc.ID, part.Source, part.Text)
		if err != nil {
			return documents.Document{}, err
		}
		id, err := result.LastInsertId()
		if err != nil {
			return documents.Document{}, err
		}
		if _, err := index.ExecContext(ctx, id, documents.Normalize(part.Text)); err != nil {
			return documents.Document{}, err
		}
	}
	return doc, tx.Commit()
}

func (s *Store) Documents(ctx context.Context) ([]documents.Document, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT d.id, d.name, d.size, d.created_at, COUNT(f.id)
		FROM documents AS d JOIN document_fragments AS f ON f.document_id=d.id
		WHERE d.org=? GROUP BY d.id ORDER BY d.id DESC`, s.org)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []documents.Document{}
	for rows.Next() {
		var doc documents.Document
		if err := rows.Scan(&doc.ID, &doc.Name, &doc.Size, &doc.CreatedAt, &doc.Chunks); err != nil {
			return nil, err
		}
		list = append(list, doc)
	}
	return list, rows.Err()
}

func (s *Store) Document(ctx context.Context, id int64) (documents.Document, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT d.name, d.size, d.created_at, f.source, f.body
		FROM documents AS d JOIN document_fragments AS f ON f.document_id=d.id
		WHERE d.id=? AND d.org=? ORDER BY f.id`, id, s.org)
	if err != nil {
		return documents.Document{}, err
	}
	defer rows.Close()
	doc := documents.Document{ID: id}
	for rows.Next() {
		var part documents.Fragment
		if err := rows.Scan(&doc.Name, &doc.Size, &doc.CreatedAt, &part.Source, &part.Text); err != nil {
			return documents.Document{}, err
		}
		part.DocumentID, part.Name = id, doc.Name
		doc.Fragments = append(doc.Fragments, part)
	}
	if err := rows.Err(); err != nil {
		return documents.Document{}, err
	}
	doc.Chunks = len(doc.Fragments)
	if doc.Chunks == 0 {
		return documents.Document{}, sql.ErrNoRows
	}
	return doc, nil
}

func (s *Store) DeleteDocument(ctx context.Context, id int64) error {
	result, err := s.db.ExecContext(ctx, "DELETE FROM documents WHERE id=? AND org=?", id, s.org)
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (s *Store) SearchDocuments(ctx context.Context, query string) ([]documents.Fragment, error) {
	match, err := documents.MatchExpression(query)
	if err != nil {
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT d.id, d.name, f.source, f.body
		FROM document_search AS idx
		JOIN document_fragments AS f ON f.id=idx.docid
		JOIN documents AS d ON d.id=f.document_id
		WHERE d.org=? AND idx.terms MATCH ?
		ORDER BY d.id DESC, f.id LIMIT 50`, s.org, match)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	results := []documents.Fragment{}
	for rows.Next() {
		var f documents.Fragment
		if err := rows.Scan(&f.DocumentID, &f.Name, &f.Source, &f.Text); err != nil {
			return nil, err
		}
		results = append(results, f)
	}
	return results, rows.Err()
}

func (s *Store) Library(u User) *Store {
	if !u.SaaS {
		return s
	}
	return &Store{db: s.db, org: u.Org}
}
