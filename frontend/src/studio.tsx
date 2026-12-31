import { useEffect, useState } from "react";
import { Link, Route, Routes, useLocation, useParams } from "react-router-dom";
import { useMutation } from "@tanstack/react-query";
import {
  BookOpen,
  CalendarClock,
  ChartPie,
  ClipboardList,
  Download,
  GraduationCap,
  Network,
  Users,
} from "lucide-react";
import {
  invalidate,
  post,
  useResource,
  type DocumentInfo,
  type WorkspaceSession,
} from "./api";
import {
  Alert,
  Badge,
  Button,
  EmptyState,
  ErrorState,
  PageHeader,
  ProgressBar,
  Skeleton,
  StatCard,
  Table,
} from "./ui";
import { Catalog } from "./studio-catalog";
import {
  Assignments,
  AssignmentStatus,
  assignmentsPath,
} from "./studio-assignments";
import { Lesson } from "./studio-editor";
import type {
  StudioStudy,
  StudioResult,
  StudioTest,
  StudioAnalytics,
} from "./studio-contract";
import "./studio.css";

export { Results } from "./studio-assignments";

function Test({
  test,
  busy,
  submit,
}: {
  test: StudioTest;
  busy: boolean;
  submit: (answers: number[][]) => void;
}) {
  const [answers, setAnswers] = useState<number[][]>(() =>
    test.questions.map(() => []),
  );
  return (
    <form
      className="grid gap-4"
      onSubmit={(e) => {
        e.preventDefault();
        submit(answers);
      }}
    >
      <small>
        Проходной балл · {test.threshold}% &nbsp; Осталось попыток ·{" "}
        {test.remaining} из {test.attempts}
      </small>
      {test.questions.map((q, i) => {
        const multiple = q.type === "multiple";
        return (
          <fieldset disabled={busy} key={i} className="radio-group">
            <legend>
              {i + 1}. {q.text} <small>· Баллы {q.points}</small>
            </legend>
            {multiple && (
              <p className="mb-2 text-sm text-muted">
                Отметьте все верные ответы
              </p>
            )}
            {q.options.map((o, j) => {
              const selected = answers[i].includes(j);
              return (
                <label key={j} className={selected ? "chosen" : ""}>
                  <input
                    type={multiple ? "checkbox" : "radio"}
                    checked={selected}
                    name={"q" + i}
                    onChange={() => {
                      const next = multiple
                        ? selected
                          ? answers[i].filter((k) => k !== j)
                          : [...answers[i], j]
                        : [j];
                      setAnswers(
                        answers.map((value, k) => (k === i ? next : value)),
                      );
                    }}
                  />
                  {o}
                </label>
              );
            })}
          </fieldset>
        );
      })}
      <Button
        type="submit"
        disabled={answers.some((row) => !row.length)}
        loading={busy}
      >
        Отправить ответы
      </Button>
    </form>
  );
}

function Study() {
  const { id } = useParams();
  const path = assignmentsPath + "/" + id;
  const study = useResource<StudioStudy>(path);
  const docs = useResource<DocumentInfo[]>("/documents");
  const [feedback, show] = useState<{ module: number; result: StudioResult }>();
  const action = useMutation({
    mutationFn: async ({
      module,
      test,
      answers,
    }: {
      module: number;
      test?: StudioTest;
      answers?: number[][];
    }) => {
      if (test) {
        const result = await post<StudioResult>(path + "/quiz", {
          module,
          submission: test.submission,
          answers,
        });
        show({ module, result });
      } else await post(path + "/read", { module });
    },
    onSuccess: () => invalidate(assignmentsPath, "/events"),
  });
  if (study.isPending) return <Skeleton />;
  if (study.error)
    return <ErrorState error={study.error} retry={study.refetch} />;
  const { assignment: a, modules, exam } = study.data;
  function quiz(module: number, test: StudioTest, scores: number[]) {
    const result = feedback?.module === module ? feedback.result : null;
    return (
      <>
        {!!scores.length && (
          <p>Результаты · {scores.map((s) => s + "%").join(", ")}</p>
        )}
        {result && (
          <Alert tone={result.passed ? "success" : "accent"}>
            <strong>
              {result.passed ? "Зачтено" : "Порог не достигнут"} ·{" "}
              {result.score}%
            </strong>
            {result.explanations?.map(
              (message, i) =>
                message && (
                  <p key={i}>
                    Вопрос {i + 1}. {message}
                  </p>
                ),
            )}
          </Alert>
        )}
        {!!test.questions?.length && (
          <Test
            key={test.submission}
            test={test}
            busy={action.isPending}
            submit={(answers) => action.mutate({ module, test, answers })}
          />
        )}
      </>
    );
  }
  return (
    <div className="reading">
      <Link className="crumb" to="/learning">
        ← Моё обучение
      </Link>
      <PageHeader
        title={a.title}
        subtitle={
          "Версия " +
          a.version +
          " · Пройдено модулей " +
          a.passed +
          " из " +
          a.total
        }
        action={<AssignmentStatus status={a.status} />}
      />
      <div className="grid gap-5">
        {a.comment && <Alert tone="accent">{a.comment}</Alert>}
        {modules.map((m, i) => {
          if (!m.open && !m.passed)
            return (
              <div className="panel spread" key={i}>
                <strong>
                  {i + 1}. {m.title}
                </strong>
                <Badge>Закрыт</Badge>
              </div>
            );
          const materials = m.lessons.map((lesson, j) => (
            <Lesson key={j} value={lesson} documents={docs.data ?? []} />
          ));
          return (
            <section className="panel grid gap-5" key={i}>
              <div className="spread">
                <h2>
                  {i + 1}. {m.title}
                </h2>
                {m.passed && <Badge tone="success">Пройден</Badge>}
              </div>
              {m.passed ? (
                <details>
                  <summary>Повторить материал</summary>
                  <div className="grid gap-4 mt-4">{materials}</div>
                </details>
              ) : (
                materials
              )}
              {!m.read ? (
                <Button
                  loading={action.isPending}
                  onClick={() => action.mutate({ module: i + 1 })}
                >
                  Материал прочитан
                </Button>
              ) : (
                quiz(i + 1, m.quiz, m.scores)
              )}
            </section>
          );
        })}
        <section className="panel grid gap-4">
          <h2>Итоговый экзамен</h2>
          {a.status === "completed" && (
            <Alert tone="success">Курс завершён · {a.best}%</Alert>
          )}
          {a.passed < a.total ? (
            <p>Для доступа пройдите все модули.</p>
          ) : (
            quiz(0, exam, a.scores)
          )}
        </section>
        {a.status === "exhausted" && (
          <Alert>Попытки исчерпаны. Обратитесь к наставнику.</Alert>
        )}
        {action.error && <Alert>{action.error.message}</Alert>}
      </div>
    </div>
  );
}

function Analytics() {
  const stats = useResource<StudioAnalytics>("/studio/analytics");
  const { hash } = useLocation();
  useEffect(() => {
    if (hash && stats.data)
      document.getElementById(hash.slice(1))?.scrollIntoView();
  }, [hash, stats.data]);
  if (stats.isPending) return <Skeleton />;
  if (stats.error)
    return <ErrorState error={stats.error} retry={stats.refetch} />;
  const s = stats.data;
  const low = s.byCourse.filter((c) => c.assignments && c.completionRate < 60);
  return (
    <>
      <PageHeader
        title="Аналитика"
        subtitle="Все доступные назначения, включая предыдущие версии"
        action={
          <a className="button secondary" href="/api/v1/studio/export" download>
            <Download size={18} />
            Скачать CSV
          </a>
        }
      />
      <section className="panel studio-stats">
        <StatCard
          title="Сотрудники"
          value={s.employees}
          icon={<Users size={18} />}
        />
        <StatCard
          title="Отделы"
          value={s.departments}
          icon={<Network size={18} />}
        />
        <StatCard
          title="Опубликовано"
          value={s.published}
          icon={<BookOpen size={18} />}
        />
        <StatCard
          title="Назначения"
          value={s.assignments}
          icon={<ClipboardList size={18} />}
        />
        <StatCard
          title="Завершено"
          value={Math.round(s.completionRate) + "%"}
          detail={s.completed + " из " + s.assignments}
          icon={<ChartPie size={18} />}
        />
        <StatCard
          title="Средний балл"
          value={
            s.averageScore === null ? "—" : Math.round(s.averageScore) + "%"
          }
          icon={<GraduationCap size={18} />}
        />
        <StatCard
          title="Просрочено"
          value={s.overdue}
          icon={<CalendarClock size={18} />}
        />
      </section>
      <div className="grid gap-5 mt-5">
        <section className="panel">
          <h2 className="mb-4">Прогресс по отделам</h2>
          {s.byDepartment.length ? (
            <Table
              columns={["Отдел", "Назначения", "Прогресс"]}
              caption="Прогресс по отделам"
            >
              {s.byDepartment.map((d) => (
                <tr key={d.id} id={"department-" + d.id}>
                  <td>{d.name}</td>
                  <td>{d.assignments}</td>
                  <td>
                    <ProgressBar value={d.progress} />
                  </td>
                </tr>
              ))}
            </Table>
          ) : (
            <p className="text-muted">Нет данных по отделам.</p>
          )}
        </section>
        <section className="panel">
          <h2 className="mb-4">Курсы с завершением ниже 60%</h2>
          {low.length ? (
            <Table
              columns={["Курс", "Назначения", "Завершено"]}
              caption="Курсы с низким завершением"
            >
              {low.map((c) => (
                <tr key={c.id}>
                  <td>{c.title}</td>
                  <td>{c.assignments}</td>
                  <td>
                    <ProgressBar value={c.completionRate} />
                  </td>
                </tr>
              ))}
            </Table>
          ) : (
            <p className="text-muted">Нет курсов с таким показателем.</p>
          )}
        </section>
      </div>
    </>
  );
}

export function Studio({
  session,
  page,
}: {
  session: WorkspaceSession;
  page: string;
}) {
  const employee = session.user.role === "employee";
  const unavailable = (
    <EmptyState title="Страница недоступна">
      <Link className="link" to="/">
        На главную
      </Link>
    </EmptyState>
  );
  return (
    <div className="studio">
      {page === "learning" && employee ? (
        <Routes>
          <Route index element={<Assignments learning />} />
          <Route path=":id" element={<Study />} />
          <Route path="*" element={unavailable} />
        </Routes>
      ) : employee ? (
        unavailable
      ) : page === "studio" ? (
        <Routes>
          <Route index element={<Catalog />} />
          <Route path=":id" element={<Catalog />} />
          <Route path="*" element={unavailable} />
        </Routes>
      ) : page === "assignments" ? (
        <Assignments learning={false} />
      ) : page === "analytics" ? (
        <Analytics />
      ) : (
        unavailable
      )}
    </div>
  );
}
