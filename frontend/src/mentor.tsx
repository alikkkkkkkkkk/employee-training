import { useState } from "react";
import { Link, useParams } from "react-router-dom";
import { useMutation } from "@tanstack/react-query";
import {
  Award,
  BookOpen,
  ChartNoAxesCombined,
  CircleCheck,
  Plus,
  Users,
} from "lucide-react";
import {
  invalidate,
  post,
  useResource,
  type Course,
  type Employee,
  type Stats,
} from "./api";
import {
  Alert,
  Avatar,
  Badge,
  Button,
  EmptyState,
  ErrorState,
  Input,
  Modal,
  PageHeader,
  ProgressBar,
  Select,
  Skeleton,
  StatCard,
  Table,
  Toast,
} from "./ui";
import { CourseStatus, percent } from "./learning";

function AssignDialog({
  employees,
  initial,
  close,
  success,
}: {
  employees: Employee[];
  initial?: Employee;
  close: () => void;
  success: (message: string) => void;
}) {
  const courses = useResource<Course[]>("/courses");
  const [employee, setEmployee] = useState(initial ? String(initial.id) : "");
  const [course, setCourse] = useState("");
  const person = employees.find((e) => e.id === Number(employee));
  const existing = person?.courses.some((c) => c.id === Number(course));
  const assignment = useMutation({
    mutationFn: () =>
      post("/mentor/assignments", {
        employeeId: Number(employee),
        courseId: Number(course),
      }),
    onSuccess: async () => {
      await invalidate("/mentor");
      success("Курс назначен · " + person?.name);
    },
  });
  return (
    <Modal
      title="Назначить курс"
      onClose={() => {
        if (!assignment.isPending) close();
      }}
    >
      {courses.error ? (
        <ErrorState error={courses.error} retry={courses.refetch} />
      ) : !courses.data ? (
        <Skeleton />
      ) : (
        <form
          className="grid gap-5"
          onSubmit={(event) => {
            event.preventDefault();
            if (employee && course && !existing && !assignment.isPending)
              assignment.mutate();
          }}
        >
          <Select
            label="Сотрудник"
            required
            value={employee}
            disabled={employees.length === 1 || assignment.isPending}
            onChange={(event) => setEmployee(event.target.value)}
          >
            <option value="">Выберите сотрудника</option>
            {employees.map((e) => (
              <option key={e.id} value={e.id}>
                {e.name}
              </option>
            ))}
          </Select>
          <Select
            label="Курс"
            required
            value={course}
            disabled={assignment.isPending}
            onChange={(event) => setCourse(event.target.value)}
          >
            <option value="">Выберите курс</option>
            {courses.data.map((c) => (
              <option key={c.id} value={c.id}>
                {c.title}
              </option>
            ))}
          </Select>
          {existing && (
            <Alert tone="accent">Этот курс уже назначен сотруднику.</Alert>
          )}
          {assignment.error && <Alert>{assignment.error.message}</Alert>}
          <div className="flex justify-end gap-3">
            <Button
              variant="secondary"
              disabled={assignment.isPending}
              onClick={close}
            >
              Отмена
            </Button>
            <Button
              type="submit"
              disabled={!employee || !course || existing}
              loading={assignment.isPending}
            >
              Назначить
            </Button>
          </div>
        </form>
      )}
    </Modal>
  );
}

function useAssignment() {
  const [target, setTarget] = useState<Employee | null>();
  const [message, setMessage] = useState("");
  return {
    button: (employee?: Employee) => (
      <Button onClick={() => setTarget(employee ?? null)}>
        <Plus size={18} />
        Назначить курс
      </Button>
    ),
    feedback: (employees: Employee[]) => (
      <>
        {target !== undefined && (
          <AssignDialog
            employees={employees}
            initial={target ?? undefined}
            close={() => setTarget(undefined)}
            success={(text) => {
              setTarget(undefined);
              setMessage(text);
            }}
          />
        )}
        {message && <Toast message={message} onClose={() => setMessage("")} />}
      </>
    ),
  };
}

function status(employee: Employee) {
  if (!employee.courses.length) return "none";
  if (employee.courses.every((c) => c.progress?.completed)) return "completed";
  if (
    employee.courses.some(
      (c) => !c.progress?.completed && c.progress?.remaining === 0,
    )
  )
    return "failed";
  return "active";
}
const statusNames = {
  active: "В процессе",
  completed: "Завершено",
  failed: "Попытки исчерпаны",
  none: "Без курсов",
};
const statusTones = {
  active: "accent",
  completed: "success",
  failed: "danger",
  none: "neutral",
} as const;

export function Team() {
  const employees = useResource<Employee[]>("/mentor/employees"),
    stats = useResource<Stats>("/mentor/stats");
  const assignment = useAssignment();
  const [search, setSearch] = useState(""),
    [filter, setFilter] = useState("");
  if (employees.error || stats.error)
    return (
      <ErrorState
        error={employees.error ?? stats.error!}
        retry={() => invalidate("/mentor")}
      />
    );
  if (!employees.data || !stats.data) return <Skeleton />;
  const records = employees.data.filter(
    (e) =>
      (e.name + " " + e.login)
        .toLowerCase()
        .includes(search.trim().toLowerCase()) &&
      (!filter || status(e) === filter),
  );
  const s = stats.data;
  const completedEmployees = employees.data.filter(
    (employee) => status(employee) === "completed",
  ).length;
  return (
    <>
      <PageHeader
        title="Обучение команды"
        subtitle="Обзор курсов и результатов сотрудников"
        action={assignment.button()}
      />
      <div className="metrics panel team-stats">
        <StatCard
          title="Сотрудники"
          value={s.employees}
          icon={<Users size={18} />}
        />
        <StatCard
          title="Назначения"
          value={s.assignments}
          detail={"Завершено · " + s.completed}
          icon={<BookOpen size={18} />}
        />
        <StatCard
          title="Прогресс"
          value={Math.round(s.averageProgress) + "%"}
          detail="В среднем по курсам"
          icon={<ChartNoAxesCombined size={18} />}
        />
        <StatCard
          title="Обучены"
          value={completedEmployees}
          detail="Прошли все курсы"
          icon={<CircleCheck size={18} />}
        />
        <StatCard
          title="Средний балл"
          value={
            s.averageScore === null
              ? "—"
              : s.averageScore.toLocaleString("ru", {
                  maximumFractionDigits: 1,
                }) + " / 10"
          }
          detail="По лучшим попыткам"
          icon={<Award size={18} />}
        />
      </div>
      <section className="panel team-list roster">
        <div className="spread toolbar">
          <h2>
            Сотрудники <span className="count">{records.length}</span>
          </h2>
          <div className="filters">
            <Input
              label="Поиск"
              type="search"
              placeholder="Имя или логин"
              value={search}
              onChange={(event) => setSearch(event.target.value)}
            />
            <Select
              label="Статус"
              value={filter}
              onChange={(event) => setFilter(event.target.value)}
            >
              <option value="">Все статусы</option>
              {Object.entries(statusNames).map(([id, label]) => (
                <option key={id} value={id}>
                  {label}
                </option>
              ))}
            </Select>
          </div>
        </div>
        {records.length ? (
          <Table
            caption="Прогресс сотрудников"
            columns={[
              "Сотрудник",
              "Курсы",
              "Прогресс по модулям",
              "Статус",
              "Лучший балл",
            ]}
          >
            {records.map((e) => {
              const state = status(e);
              const scores = e.courses.flatMap((c) =>
                c.progress?.best == null ? [] : [c.progress.best],
              );
              const modules = e.courses.reduce(
                (total, c) => total + c.progress!.total,
                0,
              );
              const passed = e.courses.reduce(
                (total, c) => total + c.progress!.passed,
                0,
              );
              return (
                <tr key={e.id}>
                  <td>
                    <Link to={"/employees/" + e.id} className="person">
                      <Avatar name={e.name} />
                      <span>
                        <strong>{e.name}</strong>
                        <small>{e.login}</small>
                      </span>
                    </Link>
                  </td>
                  <td data-label="Курсы">{e.courses.length}</td>
                  <td data-label="Модули">
                    {modules ? (
                      <ProgressBar
                        label={"Модули · " + e.name}
                        value={(100 * passed) / modules}
                      />
                    ) : (
                      <span className="text-muted">—</span>
                    )}
                  </td>
                  <td>
                    <Badge tone={statusTones[state]}>
                      {statusNames[state]}
                    </Badge>
                  </td>
                  <td data-label="Лучший балл">
                    {scores.length ? (
                      Math.max(...scores) + " из 10"
                    ) : (
                      <small>Нет попытки</small>
                    )}
                  </td>
                </tr>
              );
            })}
          </Table>
        ) : (
          <EmptyState title="Сотрудники не найдены">
            Проверьте имя и выбранный статус.
          </EmptyState>
        )}
      </section>
      {assignment.feedback(employees.data)}
    </>
  );
}

export function Profile() {
  const { employeeId } = useParams();
  const employee = useResource<Employee>("/mentor/employees/" + employeeId),
    assignment = useAssignment();
  if (employee.error)
    return <ErrorState error={employee.error} retry={employee.refetch} />;
  if (!employee.data) return <Skeleton />;
  const e = employee.data;
  return (
    <>
      <Link className="crumb" to="/">
        Команда
      </Link>
      <PageHeader
        title={e.name}
        subtitle={"Сотрудник · " + e.login}
        action={assignment.button(e)}
      />
      <h2 className="mb-4">Назначенные курсы</h2>
      {!e.courses.length && (
        <EmptyState title="Курсов пока нет">
          Назначьте сотруднику первый курс.
        </EmptyState>
      )}
      <div className="grid gap-4">
        {e.courses.map((c) => {
          const p = c.progress!;
          return (
            <section key={c.id} className="panel grid gap-4">
              <div className="spread">
                <h3>{c.title}</h3>
                <CourseStatus p={p} />
              </div>
              <div>
                <p className="text-muted text-sm">
                  Пройдено модулей · {p.passed} из {p.total}
                </p>
                <ProgressBar value={percent(p)} />
              </div>
              <div>
                {c.modules.map((m) => (
                  <div
                    key={m.number}
                    className="spread py-2 border-b border-line text-sm"
                  >
                    <span>
                      {m.number}. {m.title}
                    </span>
                    <strong>
                      {m.score === null
                        ? m.read
                          ? "Прочитан"
                          : m.open
                            ? "Доступен"
                            : "Закрыт"
                        : m.score + " из 5"}
                    </strong>
                  </div>
                ))}
              </div>
              <h3>Итоговый экзамен</h3>
              {p.attempts.length ? (
                <>
                  <p>
                    Первый балл · {p.first} из 10. Лучший · {p.best} из 10.
                  </p>
                  <ol className="flex flex-wrap gap-2">
                    {p.attempts.map((score, i) => (
                      <li key={i}>
                        <Badge tone={score >= 8 ? "success" : "neutral"}>
                          Попытка {i + 1} · {score}/10
                        </Badge>
                      </li>
                    ))}
                  </ol>
                </>
              ) : (
                <p className="text-muted">Нет попытки</p>
              )}
            </section>
          );
        })}
      </div>
      {assignment.feedback([e])}
    </>
  );
}
