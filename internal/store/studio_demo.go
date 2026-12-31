package store

import (
	"encoding/json"
	"strings"
	"time"

	"employee-training/internal/training"
)

// SeedStudio is called on an empty demo database by SeedSaaS.
func (s *Store) SeedStudio(owner, mentor User, employees []int, it bool) error {
	if owner.Org != mentor.Org || owner.Role != "owner" || mentor.Role != "mentor" {
		return ErrAccess
	}
	drafts := retailDrafts()
	if it {
		drafts = softwareDrafts()
	}
	for i, d := range drafts {
		course, err := s.ChangeStudioCourse(mentor, "save", 0, 0, d)
		if err != nil {
			return err
		}
		course, err = s.ChangeStudioCourse(mentor, "publish", course.ID, course.Revision, StudioDraft{})
		if err != nil {
			return err
		}
		for j, id := range employees {
			if i > 0 && (i+j)%3 == 0 {
				continue
			}
			if err := s.demoAssignment(mentor, course, id, (i*2+j)%6); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *Store) demoAssignment(mentor User, c StudioCourse, id, stage int) error {
	now := time.Now().UTC()
	date := func(days int) string { return now.AddDate(0, 0, days).Format(time.DateOnly) }
	input := StudioRecipients{CourseID: c.ID, UserIDs: []int{id}, Assigned: date(-10), Deadline: date(2 + stage), Required: stage != 4, Comment: "После обучения обсудим практический пример на встрече."}
	created, err := s.AssignStudio(mentor, input)
	if err != nil || created == 0 {
		return err
	}
	p := emptyStudioProgress(c.Draft)
	switch stage {
	case 0:
		p.Read[1] = true
	case 1, 3, 5:
		for i := range c.Draft.Modules {
			p.Read[i+1] = true
			p.Attempts[i+1] = []studioAttempt{{Score: 100, Passed: true}}
		}
		if stage == 5 {
			p.Attempts[0] = []studioAttempt{{Score: 50}, {Score: 50}, {Score: 0}}
		} else {
			if stage == 3 {
				p.Attempts[0] = []studioAttempt{{Score: 50}}
			}
			score := 100
			if stage == 3 && len(c.Draft.Exam.Questions) == 10 {
				score = 90
			}
			p.Attempts[0] = append(p.Attempts[0], studioAttempt{Score: score, Passed: true})
		}
	case 2:
		input.Deadline = date(-2)
	}
	data, err := json.Marshal(p)
	if err != nil {
		return err
	}
	_, err = s.db.Exec("UPDATE studio_assignments SET progress=?,deadline=? WHERE org=? AND learner=? AND course=? AND version=?", string(data), input.Deadline, mentor.Org, id, c.ID, c.Version)
	return err
}

func demoQuiz(questions ...StudioQuestion) StudioQuiz {
	return StudioQuiz{Questions: questions, Threshold: 80, Attempts: 3, Retry: true, ShuffleQuestions: true, ShuffleOptions: true, ShowExplanations: true}
}

func retailDrafts() []StudioDraft {
	quiz := func(questions []training.Question) StudioQuiz {
		q := demoQuiz()
		for _, item := range questions {
			q.Questions = append(q.Questions, StudioQuestion{Type: "single", Text: item.Text, Options: item.Options[:], Correct: StudioChoices{item.Correct}, Points: 1, Explanation: "Верный вариант — " + item.Options[item.Correct]})
		}
		return q
	}
	drafts := []StudioDraft{}
	for i, c := range []training.Course{
		{Title: "Приёмка товара", Description: "Проверьте документы и упаковку, зафиксируйте расхождения.", Modules: training.Modules, Final: training.Final},
		training.Damage, training.Inventory,
	} {
		d := StudioDraft{Title: c.Title, Description: c.Description, Category: "Склад", Duration: 45, Color: []string{"#164e63", "#b45309", "#047857"}[i], Exam: quiz(c.Final)}
		for _, m := range c.Modules {
			d.Modules = append(d.Modules, StudioModule{Title: m.Title, Lessons: []StudioLesson{{Title: m.Title, Content: strings.Join(m.Material, "\n\n")}}, Quiz: quiz(m.Questions)})
		}
		drafts = append(drafts, d)
	}
	return drafts
}

func softwareDrafts() []StudioDraft {
	topics := []struct{ title, color, lesson, material, question, right, wrong, statement string }{
		{"Адаптация нового разработчика", "#0f766e", "Первый запуск", "Сверьте версию среды с README и запустите проект на тестовых данных. Прогоните тесты до первой правки.\n\n> Если не хватает прав, отправьте заявку с названием проекта и требуемой ролью.", "Где искать версию среды для сборки?", "В README проекта", "В истории чата", "Первый запуск выполняют на тестовых данных."},
		{"Процесс code review", "#4338ca", "Подготовка изменений", "В описании запроса свяжите изменение с задачей, укажите шаги проверки и приложите скриншоты интерфейса.\n\nРевьюер отделяет блокирующие замечания от предложений. Исправления нужно показать до слияния.", "Как помочь ревьюеру проверить изменение?", "Приложить шаги проверки и примеры", "Скрыть детали до встречи", "Блокирующее замечание можно игнорировать при слиянии."},
		{"Работа с задачами", "#1d4ed8", "Критерии готовности", "Сформулируйте наблюдаемый результат и согласуйте его с заказчиком. Разбейте крупную задачу на проверяемые этапы.\n\n**При блокировке** укажите причину и ответственного за следующий шаг в карточке.", "Как сообщить о блокировке?", "Записать причину и ответственного в задаче", "Молча перенести срок", "Заказчику важно видеть критерии готовности задачи."},
		{"Основы информационной безопасности", "#9333ea", "Обращение с данными", "Предоставляйте коллегам только необходимые права на ограниченный срок. Проверяйте список получателей и уровень доступа перед отправкой материалов.\n\n> Если файл отправлен не тому человеку, отзовите доступ и уведомите ответственную команду.", "Какие права нужны коллеге для чтения отчёта?", "Доступ на просмотр", "Администратор проекта", "Внутренние отчёты можно открывать по публичной ссылке."},
	}
	drafts := []StudioDraft{}
	for i, t := range topics {
		q := StudioQuestion{Type: "single", Text: t.question, Options: []string{t.right, t.wrong}, Correct: StudioChoices{0}, Explanation: t.right, Points: 1}
		b := StudioQuestion{Type: "boolean", Text: t.statement, Options: []string{"Верно", "Неверно"}, Correct: StudioChoices{i % 2}, Explanation: strings.Split(t.material, "\n")[0], Points: 1}
		d := StudioDraft{Title: t.title, Description: t.lesson, Category: "Рабочие процессы", Color: t.color, Duration: 15, Exam: demoQuiz(q, b)}
		d.Modules = []StudioModule{{Title: t.lesson, Lessons: []StudioLesson{{Title: t.lesson, Content: t.material}}, Quiz: demoQuiz(q)}}
		drafts = append(drafts, d)
	}
	return drafts
}
