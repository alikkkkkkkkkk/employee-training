# Поток · журнал второй итерации

## Аудит и критерии
База e5196c3, 22 операции, три миграции, фиксированные вопросы Go, общая выборка сотрудников и FTS. Исходный make test прошёл. В WSL отсутствуют Docker Engine и psql. Сохраняем SQLite и явное обновление копий. Исторический кабинет должен продолжать проходить исходные тесты.

## Проектирование
У каждой сессии одно активное членство. При смене ротируем cookie и CSRF. Для прежних данных выделяем пространство 1, для регистраций используем новые пространства. Уникальная пара организации и пользователя задаёт роль. Наставник работает с закреплёнными людьми и отделами. Руководитель приглашает по ссылке, создаёт версию из черновика и назначает её текущему составу. Ученик открывает материал и сдаёт экзамен. Приёмка требует появления результата у наставника, сохранности первой версии и отсутствия доступа из соседней организации.

## Результат

На отдельной пустой базе в Chromium пройден путь от регистрации до оценки 100% и повторной публикации. Новая версия не изменила оценку и заголовок предыдущей. Прежний учебный кабинет тоже прошёл оба исходных сквозных теста. Рабочая ветка `feature/saas-management`, без push и PR.

| До | После |
|---|---|
| Общая команда, два типа демо-логинов | Самостоятельная регистрация, несколько членств, четыре роли, отзыв доступа и смена компании |
| Предустановленные программы | Каталог, копирование и архив, автосохранение черновика, предпросмотр, модули, Markdown, ссылки на документы, тесты трёх типов и экзамен |
| Назначение одному человеку | Отдельным людям или текущему составу отдела, сроки, обязательность, комментарии, неизменяемые версии |
| Сводка команды и общая библиотека | Отдельные библиотеки и поиск, показатели подразделений, CSV, уведомления и аудит |
| Три миграции и 22 операции API | Пять миграций и 48 операций. Прежние данные обособлены в пространстве 1 |

[Матрица ролей](permissions.md) · [Модель данных, защита и миграции](multi-tenancy.md) · [Публикации, экзамены и формулы](course-versioning.md) · [Архитектура](architecture-evolution.md) · [Адаптеры и сравнение провайдеров](ai-configuration.md)

## Запуск и демонстрация

Из корня при наличии Go 1.26, GCC, Make, Node 22 и Poppler выполните `make dev DB=potok.db` с новым именем файла. [Откройте кабинет](http://127.0.0.1:5173/app/). [Пошаговое создание компании и список аккаунтов](../README.md). Для показа на синтетических данных выполните один раз `make demo DB=showcase-saas.db`, затем `make dev DB=showcase-saas.db`. Пароль демо-пользователей — `Potok-demo-26`.

| Время | Действия |
|---|---|
| 0–1 мин | Войдите как admin@retail.test. Покажите сводку, отделы и приглашение. Переключитесь в ИТ-компанию и покажите кабинет сотрудника. Выйдите |
| 1–3 мин | Войдите как mentor@retail.test. Создайте курс «Деловая переписка», модуль «Письмо клиенту» и урок «Тема». Введите «В теме укажите действие и срок». На экзамене спросите «Какая тема понятнее?». Укажите варианты «Утвердите макет до пятницы» и «Срочно!». Отметьте первый ответ и опубликуйте |
| 3–4 мин | Назначьте курс Ивану Петрову с дедлайном через два дня. В приватном окне войдите как employee1@retail.test, проверьте уведомления |
| 4–5 мин | В «Моём обучении» откройте курс. Подтвердите чтение и выберите ответ с конкретным сроком. Обновите список назначений наставника и покажите оценку |
| 5–6 мин | Измените заголовок и опубликуйте версию 2. Проверьте прежнюю оценку версии 1 и скачайте CSV из аналитики |

## Новые операции

Все пути относительно /api/v1. Тела запросов, заголовки и ответы приведены в [OpenAPI](openapi.yaml).

| Метод | Пути |
|---|---|
| POST | /register, /profile, /organizations, /organization, /switch, /accept |
| GET | /directory, /events |
| POST | /members, /departments, /transfer, /invite, /revoke, /read |
| GET и POST | /studio/courses, /studio/assignments |
| POST | /studio/courses/{id}/publish, /studio/courses/{id}/duplicate, /studio/courses/{id}/archive |
| GET | /studio/assignments/{id}, /studio/analytics, /studio/export |
| POST | /studio/assignments/{id}/read, /studio/assignments/{id}/quiz |

## Проверки и ревью

- Пройдены make lint, make test, make build, go test -race ./internal/..., 12 тестов Vitest, статическая сборка Storybook и проверка OpenAPI 3.1. Storybook предупреждает о размере отдельных пакетов.
- Пять тестов Playwright в Chromium прошли. Один проверяет регистрацию и полный цикл на пустой БД. Второй переключает компании. Ещё два воспроизводят старое обучение и библиотеку. Пятый проверяет сценарий наставника, экзамен и повторную публикацию. Проверены вход через Tab и Enter и переходы по четырём разделам с клавиатуры.
- На копиях training.db и platform.db сравнены все старые столбцы пользователей, назначений, модулей прогресса и попыток. Для второй базы также проверены курсы, модули, вопросы, документы и фрагменты. PRAGMA foreign_key_check вернул пустой результат. Оригиналы, architecture и ARD_notice.pdf не менялись.
- После ревью исправлены отзыв сессии даже после восстановления членства, проверка получателя уведомления при смене наставника и повторная проверка доступа после обработки файла. Устранено наложение навигации на узком экране. Добавлены регрессионные тесты переноса базы и перевода сотрудника.

## Снимки Chromium

Полноэкранные снимки со сменой размера окна. [Каталог](screenshots/saas-catalog-1440.png) · [Команда](screenshots/saas-team-1440.png) · [Назначения](screenshots/saas-assignments-1440.png) · [Аналитика](screenshots/saas-analytics-1440.png).

| Экран | 1440×900 | 1280×720 | 768×1024 | 390×844 |
|---|---|---|---|---|
| Обзор | [1440](screenshots/saas-overview-1440.png) | [1280](screenshots/saas-overview-1280.png) | [768](screenshots/saas-overview-768.png) | [390](screenshots/saas-overview-390.png) |
| Сотрудники | [1440](screenshots/saas-employees-1440.png) | [1280](screenshots/saas-employees-1280.png) | [768](screenshots/saas-employees-768.png) | [390](screenshots/saas-employees-390.png) |
| Редактор | [1440](screenshots/saas-editor-1440.png) | [1280](screenshots/saas-editor-1280.png) | [768](screenshots/saas-editor-768.png) | [390](screenshots/saas-editor-390.png) |
| Урок | [1440](screenshots/saas-study-1440.png) | [1280](screenshots/saas-study-1280.png) | [768](screenshots/saas-study-768.png) | [390](screenshots/saas-study-390.png) |

## Частичная реализация и ограничения

- Приглашения передаются по ссылке. Доставки писем, самостоятельного подтверждения почты и импорта сотрудников из CSV нет. Логотип задаётся ссылкой HTTPS. Библиотека общая внутри компании, права на отдельные документы не задаются.
- Напоминания о сроке создаются при запросе уведомлений. Для изменений из другого окна может потребоваться обновление страницы. Новая публикация уведомляет автора. Вложения ссылаются на текущий документ, удаление делает ссылку недоступной.
- SQLite, сессии и лимиты рассчитаны на один процесс. Таблицы сотрудников фильтруются и разбиваются на страницы на клиенте. Старый кабинет не получил конструктор. Отложены переход на PostgreSQL, перенос фиксированных курсов в конструктор и оптимизация аналитики.
- Docker Engine недоступен в этом WSL. PostgreSQL, контейнерный запуск, удалённый CI и реальная модель Ollama не проверялись. Облачные адаптеры проверены на имитациях. Реальные документы в облако не передавались. Генерация курсов и семантический поиск не запускались.
- До внешнего пилота нужны подтверждение адресов, восстановление из резервной копии и нагрузочный тест. Следующим шагом стоит проверить на синтетическом наборе русский язык и точность источников только после согласования режима обработки.

## Коммиты разработки

Полный список с отчётным коммитом выводит `git log --reverse --oneline e5196c3..feature/saas-management`.

```text
71750b4 docs: record baseline and workspace acceptance criteria
dd632fa Isolate legacy roster and scope document storage and search by organization
2b79e03 Register accounts and revalidate membership on session and library requests
3372af8 Manage teams, expiring invitations, ownership and scoped activity in transactions
a96bb8e Publish immutable courses and grade scoped assignments with transactional attempts
0b87418 Seed isolated retail and technology workspaces on explicit demo command
002c697 Verify version history, deadlines, concurrent submissions and tenant boundaries
05173d0 Recheck mentor access at completion and revoke affected sessions on suspension
52e2319 Prepare opt-in generation and embedding adapters with bounded retries
257cac3 Document all workspace routes and throttle password changes
64fb20e Build course editor, learner flow, assignments and analytics
76f659d Connect registration, workspace switching, people management and inbox
5b71b5d Exercise empty and seeded workspaces and check concurrent mutations in CI
4045bd1 Cover platform database upgrades and stop completion notices after transfers
afaefd5 Describe workspace operations and capture desktop and mobile walkthroughs
```
