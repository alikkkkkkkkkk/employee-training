package store

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"strings"
)

// Build arrays inside a single consistent snapshot, including empty arrays.
func records(tx *sql.Tx, q string, args ...any) ([]json.RawMessage, error) {
	list := []json.RawMessage{}
	rows, err := tx.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var raw string
		if err = rows.Scan(&raw); err != nil {
			return nil, err
		}
		list = append(list, json.RawMessage(raw))
	}
	return list, rows.Err()
}
func manager(u User) bool { return u.Role == "owner" || u.Role == "admin" }
func (s *Store) Directory(u User) (map[string]any, error) {
	if !manager(u) && u.Role != "mentor" {
		return nil, ErrAccess
	}
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if err = authorize(tx, u); err != nil {
		return nil, err
	}
	people, err := records(tx, `SELECT json_object('id',m.user_id,'email',u.login,'name',u.name,'role',m.role,'department',coalesce(m.department,0),'mentor',coalesce(m.mentor,0),'active',json(iif(m.active,'true','false')))
 FROM members m JOIN users u ON u.id=m.user_id WHERE m.org=? AND (? OR (m.role='employee' AND (m.mentor=? OR m.department IN (SELECT id FROM departments WHERE org=m.org AND lead=? AND NOT archived)))) ORDER BY u.name`, u.Org, manager(u), u.ID, u.ID)
	if err != nil {
		return nil, err
	}
	departments, err := records(tx, `SELECT json_object('id',id,'name',name,'description',description,'lead',coalesce(lead,0),'archived',json(iif(archived,'true','false'))) FROM departments WHERE org=? AND (? OR (lead=? AND NOT archived)) ORDER BY name`, u.Org, manager(u), u.ID)
	if err != nil {
		return nil, err
	}
	invitations, err := records(tx, `SELECT json_object('id',id,'email',email,'role',role,'department',coalesce(department,0),'expires',strftime('%Y-%m-%dT%H:%M:%SZ',expires,'unixepoch'),'status',iif(status='pending' AND expires<=unixepoch(),'expired',status)) FROM invitations WHERE org=? AND ? ORDER BY id DESC`, u.Org, manager(u))
	return map[string]any{"members": people, "departments": departments, "invitations": invitations}, err
}

func (s *Store) Events(u User) (map[string]any, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if err = authorize(tx, u); err != nil {
		return nil, err
	}
	if err = deadlineReminders(tx, u); err != nil {
		return nil, err
	}
	inbox, err := records(tx, `SELECT json_object('id',id,'message',message,'created',created,'read',json(iif(read,'true','false'))) FROM notifications WHERE org=? AND user_id=? ORDER BY id DESC`, u.Org, u.ID)
	if err != nil {
		return nil, err
	}
	log, err := records(tx, `SELECT json_object('id',e.id,'actor',u.name,'action',e.action,'object',e.object,'created',e.created) FROM events e JOIN users u ON e.actor=u.id WHERE e.org=? AND ? ORDER BY e.id DESC LIMIT 200`, u.Org, manager(u))
	if err == nil {
		err = tx.Commit()
	}
	return map[string]any{"notifications": inbox, "audit": log}, err
}

func (s *Store) Read(u User, id int) error {
	_, err := s.db.Exec("UPDATE notifications SET read=1 WHERE org=? AND user_id=? AND (?=0 OR id=?)", u.Org, u.ID, id, id)
	return err
}
func (s *Store) manage(u User, f func(*sql.Tx) error) error {
	if !manager(u) {
		return ErrAccess
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err = authorize(tx, u); err != nil {
		return err
	}
	if err = f(tx); err != nil {
		return err
	}
	return tx.Commit()
}
func canSet(u User, role string) bool {
	return role == "employee" || role == "mentor" || (role == "admin" && u.Role == "owner")
}
func departmentOK(tx *sql.Tx, org, id int) bool {
	if id == 0 {
		return true
	}
	return tx.QueryRow("SELECT id FROM departments WHERE org=? AND id=? AND NOT archived", org, id).Scan(&id) == nil
}

type Invite struct {
	Email, Role string
	Department  int
}

func (s *Store) Invite(u User, b Invite) (string, error) {
	token := rand.Text()
	digest := sha256.Sum256([]byte(token))
	err := s.manage(u, func(tx *sql.Tx) error {
		b.Email = emailAddress(b.Email)
		if !canSet(u, b.Role) {
			return ErrAccess
		}
		if b.Email == "" || !departmentOK(tx, u.Org, b.Department) {
			return ErrFields
		}
		var exists bool
		if err := tx.QueryRow("SELECT EXISTS(SELECT 1 FROM members m JOIN users u ON m.user_id=u.id WHERE m.org=? AND u.login=?)", u.Org, b.Email).Scan(&exists); err != nil {
			return err
		}
		if exists {
			return ErrConflict
		}
		var id int
		err := tx.QueryRow("INSERT INTO invitations(org,email,role,department,digest,expires) VALUES(?,?,?,nullif(?,0),?,unixepoch()+604800) RETURNING id", u.Org, b.Email, b.Role, b.Department, digest[:]).Scan(&id)
		if err != nil {
			return err
		}
		return audit(tx, u, "Приглашение создано", id)
	})
	return token, err
}
func (s *Store) Revoke(u User, id int) error {
	return s.manage(u, func(tx *sql.Tx) error {
		if err := tx.QueryRow("UPDATE invitations SET status='revoked' WHERE id=? AND org=? AND status='pending' AND (role!='admin' OR ?) RETURNING id", id, u.Org, u.Role == "owner").Scan(&id); err != nil {
			return err
		}
		return audit(tx, u, "Приглашение отозвано", id)
	})
}

type DepartmentEdit struct {
	ID, Lead          int
	Name, Description string
	Archived          bool
}

func (s *Store) Department(u User, b DepartmentEdit) error {
	return s.manage(u, func(tx *sql.Tx) error {
		b.Name = strings.TrimSpace(b.Name)
		if b.Name == "" || len(b.Name) > 240 || len(b.Description) > 4000 {
			return ErrFields
		}
		if b.Lead != 0 && tx.QueryRow("SELECT user_id FROM members WHERE org=? AND active AND role!='employee' AND user_id=?", u.Org, b.Lead).Scan(&b.Lead) != nil {
			return ErrFields
		}
		var duplicate bool
		if err := tx.QueryRow("SELECT EXISTS(SELECT 1 FROM departments WHERE org=? AND name=? AND id!=?)", u.Org, b.Name, b.ID).Scan(&duplicate); err != nil {
			return err
		}
		if duplicate {
			return ErrConflict
		}
		var err error
		action := "Отдел обновлён"
		if b.ID == 0 {
			action = "Отдел создан"
			err = tx.QueryRow("INSERT INTO departments(org,name,description,lead) VALUES(?,?,?,nullif(?,0)) RETURNING id", u.Org, b.Name, b.Description, b.Lead).Scan(&b.ID)
		} else {
			err = tx.QueryRow("UPDATE departments SET name=?,description=?,lead=nullif(?,0),archived=? WHERE org=? AND id=? RETURNING id", b.Name, b.Description, b.Lead, b.Archived, u.Org, b.ID).Scan(&b.ID)
		}
		if err != nil {
			return err
		}
		if b.Archived {
			action = "Отдел архивирован"
			if _, err = tx.Exec("UPDATE members SET department=NULL WHERE org=? AND department=?", u.Org, b.ID); err != nil {
				return err
			}
			if _, err = tx.Exec("UPDATE invitations SET status='revoked' WHERE org=? AND department=? AND status='pending'", u.Org, b.ID); err != nil {
				return err
			}
		}
		return audit(tx, u, action, b.ID)
	})
}

type MemberEdit struct {
	IDs                []int
	Role               string
	Active             *bool
	Department, Mentor *int
}

func (s *Store) Members(u User, b MemberEdit) error {
	return s.manage(u, func(tx *sql.Tx) error {
		if len(b.IDs) == 0 || len(b.IDs) > 1000 {
			return ErrFields
		}
		if b.Role != "" && !canSet(u, b.Role) {
			return ErrAccess
		}
		if b.Department != nil && !departmentOK(tx, u.Org, *b.Department) {
			return ErrFields
		}
		if b.Mentor != nil && *b.Mentor != 0 {
			var id int
			if tx.QueryRow("SELECT user_id FROM members WHERE org=? AND user_id=? AND role='mentor' AND active", u.Org, *b.Mentor).Scan(&id) != nil {
				return ErrFields
			}
		}
		for _, id := range b.IDs {
			var role string
			var active bool
			if err := tx.QueryRow("SELECT role,active FROM members WHERE org=? AND user_id=?", u.Org, id).Scan(&role, &active); err != nil {
				return err
			}
			if !canSet(u, role) || id == u.ID {
				return ErrAccess
			}
			if b.Role != "" && role != b.Role {
				role = b.Role
				if err := notify(tx, u.Org, id, "Ваша роль в организации изменена"); err != nil {
					return err
				}
			}
			if b.Active != nil {
				active = *b.Active
			}
			if _, err := tx.Exec(`UPDATE members SET role=?,active=?,department=nullif(coalesce(?,department),0),mentor=CASE WHEN ?='employee' THEN nullif(coalesce(?,mentor),0) END WHERE org=? AND user_id=?`, role, active, b.Department, role, b.Mentor, u.Org, id); err != nil {
				return err
			}
			if !active || role != "mentor" {
				if _, err := tx.Exec("UPDATE members SET mentor=NULL WHERE org=? AND mentor=?", u.Org, id); err != nil {
					return err
				}
			}
			if !active || role == "employee" {
				if _, err := tx.Exec("UPDATE departments SET lead=NULL WHERE org=? AND lead=?", u.Org, id); err != nil {
					return err
				}
			}
			if err := audit(tx, u, "Доступ и параметры сотрудника обновлены", id); err != nil {
				return err
			}
		}
		return nil
	})
}
func (s *Store) Transfer(u User, id int) error {
	if u.Role != "owner" || id == u.ID {
		return ErrAccess
	}
	return s.manage(u, func(tx *sql.Tx) error {
		if _, err := tx.Exec("UPDATE members SET role='admin' WHERE org=? AND user_id=?", u.Org, u.ID); err != nil {
			return err
		}
		if err := tx.QueryRow("UPDATE members SET role='owner',mentor=NULL WHERE org=? AND user_id=? AND active RETURNING user_id", u.Org, id).Scan(&id); err != nil {
			return err
		}
		if _, err := tx.Exec("UPDATE members SET mentor=NULL WHERE org=? AND mentor=?", u.Org, id); err != nil {
			return err
		}
		if err := notify(tx, u.Org, id, "Вам передано владение организацией"); err != nil {
			return err
		}
		return audit(tx, u, "Владение передано", id)
	})
}
