import { useState } from "react";
import { Link, useNavigate, useParams } from "react-router-dom";
import { useMutation } from "@tanstack/react-query";
import {
  BookOpen,
  Boxes,
  CheckCircle2,
  ClipboardCheck,
  LockKeyhole,
  PackageCheck,
  PackageSearch,
  TriangleAlert,
} from "lucide-react";
import {
  invalidate,
  post,
  useResource,
  type Course,
  type Exam,
  type Lesson,
  type Progress,
  type Question,
  type Result,
  type User,
} from "./api";
import {
  Alert,
  Badge,
  Button,
  Checkbox,
  CourseCard,
  EmptyState,
  ErrorState,
  PageHeader,
  ProgressBar,
  QuizQuestion,
  Skeleton,
  StatCard,
  Tabs,
} from "./ui";

export function percent(p: Progress) {
  return p.total ? (100 * p.passed) / p.total : 0;
}
export function CourseStatus({ p }: { p: Progress }) {
  if (p.completed) return <Badge tone="success">Завершён</Badge>;
  if (!p.remaining) return <Badge tone="danger">Не сдан</Badge>;
  if (p.finalOpen) return <Badge tone="accent">Экзамен</Badge>;
  return <Badge tone="accent">Назначен{p.passed ? " · в работе" : ""}</Badge>;
}
function nextLesson(c: Course) {
  const next = c.modules.find((m) => m.open && !m.passed);
  const base = "/courses/" + c.id;
  return next ? base + "/modules/" + next.number : base + "/final";
}

export function EmployeeHome({ user }: { user: User }) {
  const courses = useResource<Course[]>("/courses");
  const [filter, setFilter] = useState("all");
  if (courses.error)
    return <ErrorState error={courses.error} retry={courses.refetch} />;
  if (!courses.data) return <Skeleton />;
  const assigned = courses.data;
  const completed = assigned.filter((c) => c.progress?.completed).length;
  const passed = assigned.reduce((sum, c) => sum + c.progress!.passed, 0);
  const visible = assigned.filter(
    (c) =>
      filter === "all" || (filter === "completed") === c.progress!.completed,
  );
  return (
    <>
      <PageHeader
        title={"Здравствуйте, " + user.name.split(" ")[0] + "!"}
        subtitle="Моё обучение"
      />
      {assigned.length ? (
        <>
          <section className="metrics panel">
            <StatCard
              title="Назначено курсов"
              icon={<BookOpen size={18} />}
              value={assigned.length}
            />
            <StatCard
              title="Пройдено модулей"
              icon={<Boxes size={18} />}
              value={passed}
            />
            <StatCard
              title="Завершено курсов"
              icon={<CheckCircle2 size={18} />}
              value={completed}
            />
          </section>
          <div className="spread mb-4">
            <h2>Мои курсы</h2>
            <Tabs
              label="Статус курса"
              selected={filter}
              onChange={setFilter}
              items={[
                { id: "all", label: "Все" },
                { id: "active", label: "Незавершённые" },
                { id: "completed", label: "Завершённые" },
              ]}
            />
          </div>
          <div className="course-grid">
            {visible.map((c) => {
              const p = c.progress!,
                finished = p.completed || !p.remaining;
              const Icon =
                c.id === 1 ? PackageCheck : c.id === 2 ? PackageSearch : Boxes;
              return (
                <CourseCard
                  key={c.id}
                  tone={c.id}
                  title={<Link to={"/courses/" + c.id}>{c.title}</Link>}
                  status={<CourseStatus p={p} />}
                  icon={<Icon size={25} />}
                >
                  <p className="text-muted text-sm">{c.description}</p>
                  <div className="mt-auto">
                    <div className="text-muted text-sm mb-1">
                      Модули · {p.passed} из {p.total}
                    </div>
                    <ProgressBar value={percent(p)} />
                    {p.best != null && (
                      <div className="mt-3 text-sm">
                        Лучший результат · {p.best} из 10
                      </div>
                    )}
                  </div>
                  <Link
                    className={"button " + (finished ? "secondary" : "primary")}
                    to={nextLesson(c)}
                  >
                    {finished
                      ? "Итоги экзамена"
                      : p.finalOpen
                        ? "Перейти к экзамену"
                        : "Продолжить обучение"}
                  </Link>
                  <Link
                    className="link text-center text-sm"
                    to={"/courses/" + c.id}
                  >
                    О курсе
                  </Link>
                </CourseCard>
              );
            })}
          </div>
          {!visible.length && <EmptyState title="Таких курсов пока нет" />}
        </>
      ) : (
        <div className="panel">
          <EmptyState title="Вам пока не назначили курсы">
            <p>Когда наставник назначит курс, он появится здесь.</p>
            <Link className="link" to="/knowledge">
              Открыть базу знаний
            </Link>
          </EmptyState>
        </div>
      )}
    </>
  );
}

export function CoursePage() {
  const { courseId } = useParams(),
    base = "/courses/" + courseId;
  const course = useResource<Course>(base);
  if (course.error)
    return <ErrorState error={course.error} retry={course.refetch} />;
  if (!course.data) return <Skeleton />;
  const c = course.data,
    p = c.progress!;
  return (
    <div className="reading">
      <Link to="/" className="crumb">
        Моё обучение
      </Link>
      <PageHeader title={c.title} subtitle={c.description} />
      <div className="panel grid gap-5">
        <div className="spread">
          <h2>
            Пройдено модулей · {p.passed} из {p.total}
          </h2>
          <CourseStatus p={p} />
        </div>
        <ProgressBar value={percent(p)} />
        <div>
          {c.modules.map((m) => (
            <div key={m.number} className="lesson-row">
              {m.passed ? (
                <CheckCircle2 className="text-emerald-700" />
              ) : m.open ? (
                <BookOpen className="text-brand" />
              ) : (
                <LockKeyhole />
              )}
              <div>
                <small>Модуль {m.number}</small>
                {m.open ? (
                  <Link
                    className="link block"
                    to={base + "/modules/" + m.number}
                  >
                    {m.title}
                  </Link>
                ) : (
                  <p>{m.title}</p>
                )}
              </div>
              <Badge
                tone={m.passed ? "success" : m.open ? "accent" : "neutral"}
              >
                {m.passed
                  ? "Пройден"
                  : m.open
                    ? m.read
                      ? "Прочитан"
                      : "Доступен"
                    : "Закрыт"}
                {m.score !== null ? " · " + m.score + "/5" : ""}
              </Badge>
            </div>
          ))}
          <div className="lesson-row">
            {p.finalOpen ? (
              <ClipboardCheck className="text-brand" />
            ) : (
              <LockKeyhole />
            )}
            <div>
              {p.finalOpen ? (
                <Link className="link" to={base + "/final"}>
                  Итоговый экзамен
                </Link>
              ) : (
                <strong>Итоговый экзамен</strong>
              )}
              <p>
                <small>10 вопросов · проходной балл 8 · до 3 попыток</small>
              </p>
            </div>
            <Badge>
              {p.best !== null
                ? "Лучший · " + p.best + "/10"
                : p.finalOpen
                  ? "Доступен"
                  : "Закрыт"}
            </Badge>
          </div>
        </div>
        <Link to={nextLesson(c)} className="button primary justify-self-start">
          {p.completed || !p.remaining
            ? "Посмотреть результат"
            : p.finalOpen
              ? "Перейти к экзамену"
              : "Продолжить обучение"}
        </Link>
      </div>
    </div>
  );
}

export function LessonPage({ quiz = false }: { quiz?: boolean }) {
  const { courseId, number } = useParams(),
    navigate = useNavigate();
  const course = "/courses/" + courseId,
    base = course + "/modules/" + number;
  const lesson = useResource<Lesson>(base);
  const [confirmed, setConfirmed] = useState(false);
  const read = useMutation({
    mutationFn: () => post(base + "/read"),
    onSuccess: async () => {
      await invalidate("/courses");
      navigate(base + "/quiz");
    },
  });
  if (lesson.error)
    return <ErrorState error={lesson.error} retry={lesson.refetch} />;
  if (!lesson.data) return <Skeleton />;
  const m = lesson.data;
  return (
    <div className="reading">
      <Link to={course} className="crumb">
        К программе курса
      </Link>
      <PageHeader
        title={m.title}
        subtitle={
          "Модуль " +
          number +
          (quiz ? " · Тестирование" : " · Учебный материал")
        }
      />
      {quiz && m.read && !m.passed ? (
        <Quiz
          endpoint={base + "/quiz"}
          questions={m.questions}
          back={course}
          refresh={lesson.refetch}
        />
      ) : (
        <>
          <section className="panel material">
            <h2>Порядок действий</h2>
            {m.material.map((paragraph, i) =>
              i === m.material.length - 1 ? (
                <div key={i} className="example">
                  <h3>
                    <TriangleAlert size={18} /> Обратите внимание
                  </h3>
                  <p>{paragraph}</p>
                </div>
              ) : (
                <p key={i}>{paragraph}</p>
              ),
            )}
          </section>
          <section className="panel grid gap-4 mt-4">
            <h2>Проверка знаний</h2>
            {m.score !== null && (
              <Alert tone={m.passed ? "success" : "accent"}>
                Результат теста · {m.score} из 5.{" "}
                {m.passed
                  ? "Модуль пройден."
                  : "Прочитайте материал ещё раз и повторите тест."}
              </Alert>
            )}
            {!m.read && (
              <Checkbox
                label="Материал прочитан"
                checked={confirmed}
                onChange={(e) => setConfirmed(e.target.checked)}
              />
            )}
            {read.error && <Alert>{read.error.message}</Alert>}
            <div className="spread">
              <span className="text-muted text-sm">
                5 вопросов · проходной балл 4
              </span>
              {m.passed ? (
                <Link className="button primary" to={course}>
                  К программе курса
                </Link>
              ) : (
                <Button
                  disabled={!m.read && !confirmed}
                  loading={read.isPending}
                  onClick={() =>
                    m.read ? navigate(base + "/quiz") : read.mutate()
                  }
                >
                  Перейти к тесту
                </Button>
              )}
            </div>
          </section>
        </>
      )}
    </div>
  );
}

function ExamSummary({ p }: { p: Progress }) {
  return (
    <div className="panel grid gap-4 mb-5">
      <div className="spread">
        <h2>Результаты экзамена</h2>
        <CourseStatus p={p} />
      </div>
      <div className="exam-scores">
        <span>
          Первый балл
          <strong>
            {p.first === null ? "Нет попытки" : p.first + " из 10"}
          </strong>
        </span>
        <span>
          Лучший балл
          <strong>{p.best === null ? "Нет попытки" : p.best + " из 10"}</strong>
        </span>
        <span>
          Осталось попыток<strong>{p.remaining}</strong>
        </span>
      </div>
      {!!p.attempts.length && (
        <p className="text-muted text-sm">
          Баллы по попыткам · {p.attempts.join(" / ")}
        </p>
      )}
    </div>
  );
}

export function ExamPage() {
  const { courseId } = useParams(),
    base = "/courses/" + courseId;
  const exam = useResource<Exam>(base + "/final");
  if (exam.error) return <ErrorState error={exam.error} retry={exam.refetch} />;
  if (!exam.data) return <Skeleton />;
  const { progress, questions, submission } = exam.data;
  return (
    <div className="reading">
      <Link to={base} className="crumb">
        К программе курса
      </Link>
      <PageHeader
        title="Итоговый экзамен"
        subtitle="Наберите минимум 8 из 10 баллов. Доступно три попытки."
      />
      <ExamSummary p={progress} />
      {submission ? (
        <Quiz
          endpoint={base + "/final"}
          back={base}
          questions={questions}
          submission={submission}
          refresh={exam.refetch}
        />
      ) : (
        <Alert tone={progress.completed ? "success" : "danger"}>
          {progress.completed
            ? "Курс завершён."
            : "Попытки исчерпаны. Курс не пройден."}
        </Alert>
      )}
    </div>
  );
}

function Quiz({
  endpoint,
  questions,
  submission,
  back,
  refresh,
}: {
  endpoint: string;
  questions: Question[];
  submission?: string;
  back: string;
  refresh: () => Promise<unknown>;
}) {
  const [choices, setChoices] = useState<Record<number, number>>({});
  const [warn, setWarn] = useState(false);
  const count = Object.keys(choices).length;
  const mutation = useMutation({
    mutationFn: () =>
      post<Result>(endpoint, {
        answers: questions.map((_, i) => choices[i]),
        submission,
      }),
    onSuccess: () => {
      window.scrollTo(0, 0);
      void invalidate("/courses");
    },
  });
  if (mutation.data) {
    const { score, passed } = mutation.data;
    return (
      <div className="panel grid gap-4">
        <Alert tone={passed ? "success" : "danger"}>
          Результат · {score} из {questions.length}.{" "}
          {passed ? "Тест пройден." : "Проходной балл не набран."}
        </Alert>
        <div className="spread">
          <Link className="link" to={back}>
            К программе курса
          </Link>
          {!passed && (
            <Button
              onClick={async () => {
                await refresh();
                setChoices({});
                setWarn(false);
                mutation.reset();
              }}
            >
              Повторить тест
            </Button>
          )}
        </div>
      </div>
    );
  }
  return (
    <form
      className="grid gap-4"
      onSubmit={(event) => {
        event.preventDefault();
        if (count !== questions.length) {
          setWarn(true);
          const first = questions.findIndex((_, i) => choices[i] === undefined);
          const fields = event.currentTarget.querySelectorAll("fieldset");
          fields[first]?.querySelector("input")?.focus();
          return;
        }
        if (!mutation.isPending) mutation.mutate();
      }}
    >
      <div className="panel grid gap-2">
        <strong>
          Ответов · {count} из {questions.length}
        </strong>
        <ProgressBar value={(100 * count) / questions.length} />
      </div>
      {questions.map((q, i) => (
        <QuizQuestion
          key={i}
          number={i + 1}
          label={q.text}
          options={q.options}
          value={choices[i]}
          disabled={mutation.isPending}
          onChange={(answer) =>
            setChoices((prev) => ({ ...prev, [i]: answer }))
          }
        />
      ))}
      {warn && count < questions.length && (
        <Alert>
          Ответьте на все вопросы. Осталось · {questions.length - count}
        </Alert>
      )}
      {mutation.error && <Alert>{mutation.error.message}</Alert>}
      <Button type="submit" loading={mutation.isPending}>
        Отправить ответы
      </Button>
    </form>
  );
}
