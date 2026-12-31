package store

import (
	"errors"
	"fmt"
)

// SeedSaaS is explicitly requested and only allowed on a new database.
func (s *Store) SeedSaaS() error {
	var used bool
	if err := s.db.QueryRow("SELECT EXISTS(SELECT 1 FROM users)").Scan(&used); err != nil {
		return err
	}
	if used {
		return errors.New("для демонстрации требуется новая база")
	}
	var shared User
	for i, domain := range []string{"retail.test", "tech.test"} {
		names := []string{"Елена Волкова", "Антон Смирнов", "Ольга Морозова", "Денис Климов", "Иван Петров", "Мария Орлова", "Олег Сидоров", "Дарья Лебедева", "Анна Белова", "Ян Казаков"}
		teams := []string{"Склад", "Продажи", "Логистика"}
		company := "Розница · Север"
		if i == 1 {
			company = "ИТ · Спектр"
			teams = []string{"Разработка", "Тестирование", "Техническая поддержка"}
			names = []string{"Евгений Барсов", "Наталья Зайцева", "Илья Мартынов", "Нина Власова", "Дмитрий Поляков", "Андрей Лукин", "Пётр Корнев", "Светлана Новикова", "Максим Комаров", "Алиса Потапова"}
		}
		var accounts []User
		for j, login := range []string{"owner", "admin", "mentor", "mentor2", "employee1", "employee2", "employee3", "employee4", "employee5", "employee6"} {
			u, err := s.Register(login+"@"+domain, names[j], "Potok-demo-26")
			if err != nil {
				return err
			}
			accounts = append(accounts, u)
		}
		owner, err := s.Organization(accounts[0], company, "", "", true)
		if err != nil {
			return err
		}
		if i == 0 {
			shared = accounts[1]
		} else {
			accounts = append(accounts, shared)
		}
		for j := 1; j <= 3; j++ {
			role := "mentor"
			if j == 1 {
				role = "admin"
			}
			if _, err = s.db.Exec("INSERT INTO members(org,user_id,role) VALUES(?,?,?)", owner.Org, accounts[j].ID, role); err != nil {
				return err
			}
		}
		mentor, _, err := s.Refresh(accounts[2], true)
		if err != nil {
			return err
		}
		departments := []int{}
		for j, name := range teams {
			var id int
			if err = s.db.QueryRow("INSERT INTO departments(org,name,description,lead) VALUES(?,?,'',?) RETURNING id", owner.Org, name, accounts[2+j%2].ID).Scan(&id); err != nil {
				return err
			}
			departments = append(departments, id)
		}
		var employees []int
		for j, employee := range accounts[4:] {
			if _, err = s.db.Exec("INSERT INTO members(org,user_id,role,department,mentor) VALUES(?,?,'employee',?,?)", owner.Org, employee.ID, departments[j%3], mentor.ID); err != nil {
				return err
			}
			employees = append(employees, employee.ID)
		}
		if err = s.SeedStudio(owner, mentor, employees, i == 1); err != nil {
			return fmt.Errorf("demo %s: %w", domain, err)
		}
	}
	return nil
}
