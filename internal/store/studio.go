package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"
)

const studioSchema = `
CREATE TABLE studio_courses (
 id INTEGER PRIMARY KEY,
 org INTEGER NOT NULL,
 author INTEGER NOT NULL,
 status TEXT NOT NULL DEFAULT 'draft' CHECK(status IN ('draft','published','archived')),
 revision INTEGER NOT NULL DEFAULT 1,
 version INTEGER NOT NULL DEFAULT 0,
 draft TEXT NOT NULL CHECK(json_valid(draft)),
 UNIQUE(org,id),
 FOREIGN KEY(org,author) REFERENCES members(org,user_id)
);
CREATE TABLE studio_versions (
 org INTEGER NOT NULL,
 course INTEGER NOT NULL,
 version INTEGER NOT NULL CHECK(version>0),
 content TEXT NOT NULL CHECK(json_valid(content)),
 published TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
 PRIMARY KEY(org,course,version),
 FOREIGN KEY(org,course) REFERENCES studio_courses(org,id)
);
CREATE TRIGGER studio_frozen_version BEFORE UPDATE ON studio_versions BEGIN
 SELECT RAISE(ABORT,'published versions are immutable');
END;
CREATE TABLE studio_assignments (
 id INTEGER PRIMARY KEY,
 org INTEGER NOT NULL,
 course INTEGER NOT NULL,
 version INTEGER NOT NULL,
 learner INTEGER NOT NULL,
 assigned_by INTEGER NOT NULL,
 assigned TEXT NOT NULL DEFAULT (date('now')),
 deadline TEXT NOT NULL,
 reminded INTEGER NOT NULL DEFAULT 0,
 required INTEGER NOT NULL,
 comment TEXT NOT NULL,
 progress TEXT NOT NULL CHECK(json_valid(progress)),
 UNIQUE(org,learner,course,version),
 FOREIGN KEY(org,course,version) REFERENCES studio_versions(org,course,version),
 FOREIGN KEY(org,learner) REFERENCES members(org,user_id),
 FOREIGN KEY(org,assigned_by) REFERENCES members(org,user_id)
);
CREATE INDEX studio_by_course ON studio_assignments(org,course,version);
`

type StudioDraft struct {
	Title       string         `json:"title"`
	Description string         `json:"description"`
	Category    string         `json:"category"`
	Duration    int            `json:"duration"`
	Color       string         `json:"color"`
	Modules     []StudioModule `json:"modules"`
	Exam        StudioQuiz     `json:"exam"`
}
type StudioModule struct {
	Title   string         `json:"title"`
	Lessons []StudioLesson `json:"lessons"`
	Quiz    StudioQuiz     `json:"quiz"`
}
type StudioLesson struct {
	Title     string `json:"title"`
	Content   string `json:"content"`
	Documents []int  `json:"documents"`
}
type StudioQuiz struct {
	Questions        []StudioQuestion `json:"questions"`
	Threshold        int              `json:"threshold"`
	Attempts         int              `json:"attempts"`
	Retry            bool             `json:"retry"`
	ShuffleQuestions bool             `json:"shuffleQuestions"`
	ShuffleOptions   bool             `json:"shuffleOptions"`
	ShowExplanations bool             `json:"showExplanations"`
}
type StudioQuestion struct {
	Type        string        `json:"type"`
	Text        string        `json:"text"`
	Options     []string      `json:"options"`
	Correct     StudioChoices `json:"correct"`
	Explanation string        `json:"explanation"`
	Points      int           `json:"points"`
}

// Reject null elements instead of coercing a missing answer to option zero.
type StudioChoices []int

// Keep even a partially saved draft editable by clients expecting JSON arrays.
func (d *StudioDraft) normalize() {
	if d.Modules == nil {
		d.Modules = []StudioModule{}
	}
	normalizeQuiz := func(q *StudioQuiz) {
		if q.Questions == nil {
			q.Questions = []StudioQuestion{}
		}
		for i := range q.Questions {
			item := &q.Questions[i]
			if item.Options == nil {
				item.Options = []string{}
			}
			if item.Correct == nil {
				item.Correct = StudioChoices{}
			}
		}
	}
	normalizeQuiz(&d.Exam)
	for i := range d.Modules {
		m := &d.Modules[i]
		normalizeQuiz(&m.Quiz)
		if m.Lessons == nil {
			m.Lessons = []StudioLesson{}
		}
		for j := range m.Lessons {
			if m.Lessons[j].Documents == nil {
				m.Lessons[j].Documents = []int{}
			}
		}
	}
}

func (c *StudioChoices) UnmarshalJSON(data []byte) error {
	var values []*int
	if err := json.Unmarshal(data, &values); err != nil {
		return err
	}
	*c = make(StudioChoices, len(values))
	for i, value := range values {
		if value == nil {
			return errors.New("null option")
		}
		(*c)[i] = *value
	}
	return nil
}

type StudioCourse struct {
	ID             int         `json:"id"`
	Version        int         `json:"version"`
	Revision       int         `json:"revision"`
	Author         string      `json:"author"`
	AuthorID       int         `json:"authorId"`
	Status         string      `json:"status"`
	Draft          StudioDraft `json:"draft"`
	PublishedTitle string      `json:"publishedTitle"`
	Editable       bool        `json:"editable"`
}

var (
	ErrStudioDenied   = errors.New("недостаточно прав")
	ErrStudioConflict = errors.New("курс изменён. Обновите страницу")
	ErrStudioAttempts = errors.New("тест уже пройден или попытки исчерпаны")
	studioColor       = regexp.MustCompile("^#[a-fA-F0-9]{6}$")
)

type StudioInvalid string

func (e StudioInvalid) Error() string { return string(e) }

func (quiz StudioQuiz) validate() error {
	if len(quiz.Questions) < 1 || len(quiz.Questions) > 100 {
		return StudioInvalid("Добавьте от 1 до 100 вопросов")
	}
	if quiz.Threshold < 1 || quiz.Threshold > 100 || quiz.Attempts < 1 || quiz.Attempts > 50 {
		return StudioInvalid("Порог должен быть от 1 до 100%, число попыток — от 1 до 50")
	}
	for i, q := range quiz.Questions {
		invalid := StudioInvalid(fmt.Sprintf("Проверьте текст, варианты, правильные ответы и баллы вопроса №%d", i+1))
		if strings.TrimSpace(q.Text) == "" || q.Points < 1 || q.Points > 100 || len(q.Options) < 2 || len(q.Options) > 10 || len(q.Correct) == 0 {
			return invalid
		}
		switch q.Type {
		case "boolean":
			if len(q.Options) != 2 || len(q.Correct) != 1 {
				return invalid
			}
		case "single":
			if len(q.Correct) != 1 {
				return invalid
			}
		case "multiple":
		default:
			return invalid
		}
		seen := map[string]bool{}
		for _, option := range q.Options {
			key := strings.ToLower(strings.TrimSpace(option))
			if key == "" || seen[key] {
				return invalid
			}
			seen[key] = true
		}
		if !validChoices(q.Correct, len(q.Options)) {
			return invalid
		}
	}
	return nil
}

func validChoices(choices []int, count int) bool {
	seen := make([]bool, count)
	for _, choice := range choices {
		if choice < 0 || choice >= count || seen[choice] {
			return false
		}
		seen[choice] = true
	}
	return len(choices) > 0
}

func (d StudioDraft) validate() error {
	if strings.TrimSpace(d.Title) == "" || utf8.RuneCountInString(d.Title) > 200 || d.Duration < 1 || d.Duration > 100000 || !studioColor.MatchString(d.Color) {
		return StudioInvalid("Укажите название до 200 символов, продолжительность от 1 до 100000 минут и цвет обложки")
	}
	if len(d.Modules) == 0 || len(d.Modules) > 100 {
		return StudioInvalid("Добавьте от 1 до 100 модулей")
	}
	for i, m := range d.Modules {
		if strings.TrimSpace(m.Title) == "" || len(m.Lessons) == 0 {
			return StudioInvalid(fmt.Sprintf("Добавьте заголовок и урок в модуль №%d", i+1))
		}
		for j, l := range m.Lessons {
			if strings.TrimSpace(l.Title) == "" || strings.TrimSpace(l.Content) == "" {
				return StudioInvalid(fmt.Sprintf("Заполните урок №%d в модуле №%d", j+1, i+1))
			}
		}
		if len(m.Quiz.Questions) > 0 {
			if err := m.Quiz.validate(); err != nil {
				return StudioInvalid(fmt.Sprintf("Модуль №%d. %s", i+1, err))
			}
		}
	}
	if err := d.Exam.validate(); err != nil {
		return StudioInvalid("Экзамен. " + err.Error())
	}
	return nil
}

func (d StudioDraft) checkDocuments(tx *sql.Tx, org int) error {
	for _, m := range d.Modules {
		for _, lesson := range m.Lessons {
			for _, id := range lesson.Documents {
				var exists bool
				if err := tx.QueryRow("SELECT EXISTS(SELECT 1 FROM documents WHERE org=? AND id=?)", org, id).Scan(&exists); err != nil {
					return err
				}
				if !exists {
					return StudioInvalid("Прикреплённый документ недоступен")
				}
			}
		}
	}
	return nil
}

const studioCourseQuery = `SELECT c.id,c.version,c.revision,u.name,c.author,c.status,c.draft,v.content
FROM studio_courses c JOIN users u ON u.id=c.author
LEFT JOIN studio_versions v ON v.org=c.org AND v.course=c.id AND v.version=c.version
WHERE c.org=?`

func scanCourse(row interface{ Scan(...any) error }, u User) (StudioCourse, error) {
	var c StudioCourse
	var draft, published []byte
	if err := row.Scan(&c.ID, &c.Version, &c.Revision, &c.Author, &c.AuthorID, &c.Status, &draft, &published); err != nil {
		return c, err
	}
	c.Editable = u.Role == "owner" || u.Role == "admin" || u.Role == "mentor" && c.AuthorID == u.ID
	if len(published) > 0 {
		var meta struct {
			Title, Description, Category, Color string
			Duration                            int
		}
		if err := json.Unmarshal(published, &meta); err != nil {
			return c, err
		}
		c.PublishedTitle = meta.Title
		c.Draft = StudioDraft{Title: meta.Title, Description: meta.Description, Category: meta.Category, Color: meta.Color, Duration: meta.Duration, Modules: []StudioModule{}, Exam: StudioQuiz{Questions: []StudioQuestion{}}}
	}
	if c.Editable {
		c.Draft = StudioDraft{}
		if err := json.Unmarshal(draft, &c.Draft); err != nil {
			return c, err
		}
	}
	return c, nil
}

func (s *Store) StudioCourses(u User) ([]StudioCourse, error) {
	if u.Role == "employee" {
		return nil, ErrStudioDenied
	}
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if err := authorize(tx, u); err != nil {
		return nil, err
	}
	rows, err := tx.Query(studioCourseQuery+` AND (?!='mentor' OR c.author=? OR c.status='published') ORDER BY c.id DESC`, u.Org, u.Role, u.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []StudioCourse{}
	for rows.Next() {
		c, err := scanCourse(rows, u)
		if err != nil {
			return nil, err
		}
		list = append(list, c)
	}
	return list, rows.Err()
}

func (s *Store) ChangeStudioCourse(u User, action string, id, revision int, draft StudioDraft) (StudioCourse, error) {
	var c StudioCourse
	if u.Role == "employee" {
		return c, ErrStudioDenied
	}
	tx, err := s.db.Begin()
	if err != nil {
		return c, err
	}
	defer tx.Rollback()
	if err := authorize(tx, u); err != nil {
		return c, err
	}
	get := func() (StudioCourse, error) {
		return scanCourse(tx.QueryRow(studioCourseQuery+" AND c.id=?", u.Org, id), u)
	}
	if id != 0 {
		c, err = get()
		if err != nil {
			return c, err
		}
		if !c.Editable {
			return c, ErrStudioDenied
		}
		if c.Revision != revision {
			return c, ErrStudioConflict
		}
	} else if action != "save" || revision != 0 {
		return c, StudioInvalid("Проверьте идентификатор курса")
	}
	switch action {
	case "save", "duplicate":
		if action == "duplicate" {
			draft = c.Draft
			draft.Title += " (копия)"
			id = 0
		}
		draft.normalize()
		if err := draft.checkDocuments(tx, u.Org); err != nil {
			return c, err
		}
		body, err := json.Marshal(draft)
		if err != nil {
			return c, err
		}
		if id == 0 {
			err = tx.QueryRow("INSERT INTO studio_courses(org,author,draft) VALUES(?,?,?) RETURNING id", u.Org, u.ID, string(body)).Scan(&id)
		} else {
			_, err = tx.Exec("UPDATE studio_courses SET draft=?,revision=revision+1 WHERE org=? AND id=?", string(body), u.Org, id)
		}
		if err != nil {
			return c, err
		}
	case "publish":
		if err := c.Draft.validate(); err != nil {
			return c, err
		}
		if err := c.Draft.checkDocuments(tx, u.Org); err != nil {
			return c, err
		}
		if _, err := tx.Exec(`INSERT INTO studio_versions(org,course,version,content)
 SELECT org,id,version+1,draft FROM studio_courses WHERE org=? AND id=?`, u.Org, id); err != nil {
			return c, err
		}
		if _, err := tx.Exec(`UPDATE studio_courses SET status='published',version=version+1,revision=revision+1 WHERE org=? AND id=?`, u.Org, id); err != nil {
			return c, err
		}
		if err := notify(tx, u.Org, c.AuthorID, fmt.Sprintf("Опубликован курс «%s», версия %d", c.Draft.Title, c.Version+1)); err != nil {
			return c, err
		}
	case "archive":
		if _, err := tx.Exec(`UPDATE studio_courses SET status='archived',revision=revision+1 WHERE org=? AND id=?`, u.Org, id); err != nil {
			return c, err
		}
	default:
		return c, StudioInvalid("Неизвестное действие")
	}
	message := map[string]string{"save": "Сохранён черновик курса", "duplicate": "Создана копия курса", "publish": "Опубликована версия курса", "archive": "Курс архивирован"}
	if err := audit(tx, u, message[action], id); err != nil {
		return c, err
	}
	c, err = get()
	if err != nil {
		return c, err
	}
	return c, tx.Commit()
}
