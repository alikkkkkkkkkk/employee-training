package store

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
