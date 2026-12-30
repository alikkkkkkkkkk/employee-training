package store

import (
	"errors"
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
