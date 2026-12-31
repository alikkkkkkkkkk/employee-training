package store

import (
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestExpiredOrRevokedInvitation(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "company.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	u, err := s.Register("owner@corp.test", "Иван Петров", "secret-password")
	if err != nil {
		t.Fatal(err)
	}
	o, err := s.Organization(u, "Компания", "", "", true)
	if err != nil {
		t.Fatal(err)
	}
	b, err := s.Register("staff@corp.test", "Ирина Иванова", "secret-password")
	if err != nil {
		t.Fatal(err)
	}
	invite := Invite{Email: b.Login, Role: "employee"}
	first, err := s.Invite(o, invite)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.Exec("UPDATE invitations SET expires=unixepoch()-1"); err != nil {
		t.Fatal(err)
	}
	if _, err = s.Accept(b, first); !errors.Is(err, ErrInvite) {
		t.Fatal(err)
	}
	second, err := s.Invite(o, invite)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.Revoke(o, 2); err != nil {
		t.Fatal(err)
	}
	if _, err = s.Accept(b, second); !errors.Is(err, ErrInvite) {
		t.Fatal(err)
	}
}

func TestWorkspaceMigrationFromPlatformCopy(t *testing.T) {
	dir := t.TempDir()
	original := filepath.Join(dir, "old.db")
	db, err := sql.Open("sqlite3", original)
	if err != nil {
		t.Fatal(err)
	}
	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	if _, err = tx.Exec(legacySchema); err != nil {
		t.Fatal(err)
	}
	if err = migrateCatalog(tx); err != nil {
		t.Fatal(err)
	}
	if _, err = tx.Exec(documentSchema); err != nil {
		t.Fatal(err)
	}
	if _, err = tx.Exec(`INSERT INTO users VALUES(1,'old','Анна','mentor',x'AB',x'CD');
 INSERT INTO documents(name,size,created_by) VALUES ('old.txt',10,1);
 INSERT INTO document_fragments(document_id,source,body) VALUES(1,'строка 1','алгоритм');
 INSERT INTO document_search(docid,terms) VALUES(1,'алгоритм');
 PRAGMA user_version=3;`); err != nil {
		t.Fatal(err)
	}
	if err = tx.Commit(); err != nil {
		t.Fatal(err)
	}
	if err = db.Close(); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(original)
	if err != nil {
		t.Fatal(err)
	}
	copyPath := filepath.Join(dir, "copy.db")
	if err = os.WriteFile(copyPath, data, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = Open(copyPath); !errors.Is(err, ErrMigrationRequired) {
		t.Fatal(err)
	}
	if err = Migrate(copyPath); err != nil {
		t.Fatal(err)
	}
	s, err := Open(copyPath)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if old, err := s.SearchDocuments(t.Context(), "алгоритм"); err != nil || len(old) != 1 {
		t.Fatal(old, err)
	}
	if other, err := s.Library(User{Org: 2, SaaS: true}).SearchDocuments(t.Context(), "алгоритм"); err != nil || len(other) > 0 {
		t.Fatal(other, err)
	}
	var issues int
	if err = s.db.QueryRow("SELECT count(*) FROM pragma_foreign_key_check").Scan(&issues); err != nil || issues != 0 {
		t.Fatal(issues, err)
	}
}
