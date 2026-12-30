package store

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"errors"
	"net/mail"
	"net/url"
	"strings"
	"unicode/utf8"
)

var (
	ErrAccess   = errors.New("Доступ запрещён")
	ErrFields   = errors.New("Проверьте заполнение полей")
	ErrInvite   = errors.New("Приглашение недействительно или предназначено для другой почты")
	ErrConflict = errors.New("Запись с такими данными уже существует")
)

func emailAddress(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	a, e := mail.ParseAddress(value)
	if e != nil || a.Address != value || len(value) > 254 {
		return ""
	}
	return value
}
func validName(name string) bool { return len(strings.Fields(name)) >= 2 && len(name) <= 300 }
func validPassword(pass string) bool {
	n := utf8.RuneCountInString(pass)
	return n >= 10 && n <= 128 && strings.TrimSpace(pass) != ""
}

func (s *Store) Register(email, name, password string) (User, error) {
	u := User{Login: emailAddress(email), Name: strings.TrimSpace(name), SaaS: true}
	if !validPassword(password) || !validName(name) || u.Login == "" {
		return User{}, ErrFields
	}
	salt := make([]byte, 16)
	rand.Read(salt)
	err := s.db.QueryRow("INSERT INTO users(login,name,role,salt,hash,saas) VALUES(?,?,'employee',?,?,1) ON CONFLICT(login) DO NOTHING RETURNING id", u.Login, u.Name, salt, passwordHash(password, salt)).Scan(&u.ID)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrConflict
	}
	return u, err
}

func (s *Store) EditProfile(u User, name, password, next string) (User, error) {
	name = strings.TrimSpace(name)
	if !validName(name) {
		return u, ErrFields
	}
	if next != "" {
		if !validPassword(next) {
			return u, ErrFields
		}
		if _, err := s.Login(u.Login, password); err != nil {
			return u, ErrAccess
		}
		salt := make([]byte, 16)
		rand.Read(salt)
		err := s.db.QueryRow("UPDATE users SET name=?, salt=?, hash=?,revision=revision+1 WHERE id=? AND revision=? RETURNING revision", name, salt, passwordHash(next, salt), u.ID, u.Revision).Scan(&u.Revision)
		if err != nil {
			return u, err
		}
	} else if _, err := s.db.Exec("UPDATE users SET name=? WHERE id=? AND revision=?", name, u.ID, u.Revision); err != nil {
		return u, err
	}
	u.Name = name
	return u, nil
}

type Organization struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Role        string `json:"role"`
	Description string `json:"description"`
	Logo        string `json:"logo"`
	Created     string `json:"created"`
}

// Refresh resolves privileges from current membership, never from a submitted role.
func (s *Store) Refresh(u User, initial bool) (User, []Organization, error) {
	if !u.SaaS {
		return u, nil, nil
	}
	if err := s.db.QueryRow("SELECT name FROM users WHERE id=? AND revision=? AND saas=1", u.ID, u.Revision).Scan(&u.Name); err != nil {
		return User{}, nil, err
	}
	rows, err := s.db.Query("SELECT o.id,o.name,o.description,o.logo,o.created,m.role FROM organizations o JOIN members m ON o.id=m.org WHERE m.user_id=? AND m.active AND o.id>1 ORDER BY o.id", u.ID)
	if err != nil {
		return User{}, nil, err
	}
	defer rows.Close()
	list := []Organization{}
	u.Role = ""
	for rows.Next() {
		var o Organization
		if err := rows.Scan(&o.ID, &o.Name, &o.Description, &o.Logo, &o.Created, &o.Role); err != nil {
			return User{}, nil, err
		}
		list = append(list, o)
		if initial && u.Org == 0 {
			u.Org = o.ID
		}
		if u.Org == o.ID {
			u.Role = o.Role
		}
	}
	if u.Org != 0 && u.Role == "" {
		return User{}, nil, ErrAccess
	}
	return u, list, rows.Err()
}
func authorize(tx *sql.Tx, u User) error {
	var ok bool
	if err := tx.QueryRow("SELECT EXISTS(SELECT 1 FROM members WHERE org=? AND user_id=? AND role=? AND active)", u.Org, u.ID, u.Role).Scan(&ok); err != nil {
		return err
	}
	if !ok || u.Org <= 1 {
		return ErrAccess
	}
	return nil
}
func audit(tx *sql.Tx, u User, action string, object int) error {
	_, err := tx.Exec("INSERT INTO events(org,actor,action,object) VALUES(?,?,?,?)", u.Org, u.ID, action, object)
	return err
}
func notify(tx *sql.Tx, org, userID int, message string) error {
	_, err := tx.Exec("INSERT INTO notifications(org,user_id,message) VALUES(?,?,?)", org, userID, message)
	return err
}
func (s *Store) Organization(u User, name, description, logo string, create bool) (User, error) {
	name = strings.TrimSpace(name)
	if logo != "" {
		link, e := url.Parse(logo)
		if e != nil || link.Scheme != "https" || link.Hostname() == "" || link.User != nil {
			return u, ErrFields
		}
	}
	if name == "" || len(name) > 240 || len(description) > 4000 || len(logo) > 1024 {
		return u, ErrFields
	}
	tx, err := s.db.Begin()
	if err != nil {
		return u, err
	}
	defer tx.Rollback()
	action := "Настройки организации обновлены"
	if create {
		action = "Создана организация"
		if err = tx.QueryRow("INSERT INTO organizations(name,description,logo) VALUES(?,?,?) RETURNING id", name, description, logo).Scan(&u.Org); err != nil {
			return u, err
		}
		u.Role = "owner"
		_, err = tx.Exec("INSERT INTO members(org,user_id,role) VALUES(?,?,'owner')", u.Org, u.ID)
	} else {
		if u.Role != "owner" || authorize(tx, u) != nil {
			return u, ErrAccess
		}
		_, err = tx.Exec("UPDATE organizations SET name=?,description=?,logo=? WHERE id=?", name, description, logo, u.Org)
	}
	if err != nil {
		return u, err
	}
	if err = audit(tx, u, action, u.Org); err != nil {
		return u, err
	}
	return u, tx.Commit()
}
func (s *Store) Accept(u User, token string) (User, error) {
	digest := sha256.Sum256([]byte(token))
	tx, err := s.db.Begin()
	if err != nil {
		return u, err
	}
	defer tx.Rollback()
	var department sql.NullInt64
	err = tx.QueryRow(`UPDATE invitations SET status='accepted' WHERE digest=? AND email=? AND status='pending' AND expires>unixepoch()
 AND (department IS NULL OR EXISTS(SELECT 1 FROM departments d WHERE d.id=invitations.department AND d.org=invitations.org AND NOT d.archived))
 RETURNING org,role,department`, digest[:], u.Login).Scan(&u.Org, &u.Role, &department)
	if errors.Is(err, sql.ErrNoRows) {
		return u, ErrInvite
	}
	if err != nil {
		return u, err
	}
	err = tx.QueryRow("INSERT INTO members(org,user_id,role,department) VALUES(?,?,?,?) ON CONFLICT DO NOTHING RETURNING user_id", u.Org, u.ID, u.Role, department).Scan(&u.ID)
	if errors.Is(err, sql.ErrNoRows) {
		return u, ErrConflict
	}
	if err != nil {
		return u, err
	}
	if err = audit(tx, u, "Приглашение принято", u.ID); err != nil {
		return u, err
	}
	return u, tx.Commit()
}
