import { useState } from "react";
import { useMutation } from "@tanstack/react-query";
import { Link, useSearchParams } from "react-router-dom";
import { BookMarked, Plus } from "lucide-react";
import { invalidate, post, useResource } from "./api";
import {
  Badge,
  Button,
  Checkbox,
  CourseCard,
  EmptyState,
  ErrorState,
  Input,
  Modal,
  PageHeader,
  ProgressBar,
  Select,
  Skeleton,
  Table,
  Toast,
  Alert,
} from "./ui";
import type { Directory, Member } from "./company";
import type { StudioCourse, StudioAssignment } from "./studio-contract";

export const assignmentsPath = "/studio/assignments";
const labels = {
  assigned: "Назначен",
  progress: "В процессе",
  completed: "Завершён",
  overdue: "Просрочен",
  exhausted: "Попытки исчерпаны",
};
export function AssignmentStatus({
  status,
}: {
  status: StudioAssignment["status"];
}) {
  return (
    <Badge
      tone={
        status === "completed"
          ? "success"
          : status === "overdue"
            ? "warning"
            : status === "exhausted"
              ? "danger"
              : "accent"
      }
    >
      {labels[status]}
    </Badge>
  );
}
export function EmployeePicker({
  members,
  value,
  onChange,
}: {
  members: Member[];
  value: number[];
  onChange: (ids: number[]) => void;
}) {
  const [query, search] = useState("");
  const list = members.filter(
    (m) =>
      m.active &&
      m.role === "employee" &&
      (m.name + " " + m.email)
        .toLowerCase()
        .includes(query.trim().toLowerCase()),
  );
  return (
    <fieldset className="grid gap-3">
      <Input
        label={"Сотрудники · выбрано " + value.length}
        type="search"
        value={query}
        onChange={(e) => search(e.target.value)}
        placeholder="Имя или почта"
      />
      <div className="grid gap-2 text-sm max-h-40 overflow-auto p-1">
        {list.length ? (
          list.map((m) => (
            <Checkbox
              key={m.id}
              checked={value.includes(m.id)}
              onChange={() =>
                onChange(
                  value.includes(m.id)
                    ? value.filter((id) => id !== m.id)
                    : [...value, m.id],
                )
              }
              label={m.name + " · " + m.email}
            />
          ))
        ) : (
          <p>Нет доступных сотрудников</p>
        )}
      </div>
    </fieldset>
  );
}

export interface AssignmentInput {
  courseId: number;
  userIds: number[];
  department: number;
  assigned: string;
  deadline: string;
  required: boolean;
  comment: string;
}
export function AssignmentDialog({
  courses,
  directory,
  defaults = {},
  close,
  submit,
  error,
  busy,
}: {
  courses: StudioCourse[];
  directory: Directory;
  defaults?: Partial<AssignmentInput>;
  close: () => void;
  submit: (value: AssignmentInput) => void;
  error?: Error | null;
  busy?: boolean;
}) {
  const published = courses.filter((c) => c.status === "published");
  const [values, set] = useState<AssignmentInput>({
    courseId: published.length === 1 ? published[0].id : 0,
    userIds: [],
    department: 0,
    assigned: new Date().toISOString().slice(0, 10),
    deadline: "",
    required: true,
    comment: "",
    ...defaults,
  });
  function patch(change: Partial<AssignmentInput>) {
    set({ ...values, ...change });
  }
  return (
    <Modal title="Назначить курс" onClose={close}>
      {published.length ? (
        <form
          className="grid gap-4"
          onSubmit={(e) => {
            e.preventDefault();
            submit(values);
          }}
        >
          <Select
            label="Курс"
            value={values.courseId}
            onChange={(e) => patch({ courseId: Number(e.target.value) })}
          >
            <option value={0}>Выберите курс</option>
            {published.map((c) => (
              <option key={c.id} value={c.id}>
                {c.publishedTitle} · v{c.version}
              </option>
            ))}
          </Select>
          <Select
            label="Отдел"
            value={values.department}
            onChange={(e) => patch({ department: Number(e.target.value) })}
          >
            <option value={0}>Только выбранные сотрудники</option>
            {directory.departments
              .filter((d) => !d.archived)
              .map((d) => (
                <option key={d.id} value={d.id}>
                  {d.name}
                </option>
              ))}
          </Select>
          {values.department > 0 && (
            <small>
              Назначение получат доступные сотрудники отдела на сегодня. Новые
              сотрудники не добавятся автоматически.
            </small>
          )}
          <EmployeePicker
            members={directory.members}
            value={values.userIds}
            onChange={(userIds) => patch({ userIds })}
          />
          <Input
            label="Дата назначения"
            type="date"
            required
            max={new Date().toISOString().slice(0, 10)}
            value={values.assigned}
            onChange={(e) => patch({ assigned: e.target.value })}
          />
          <Input
            label="Срок прохождения"
            type="date"
            min={new Date().toISOString().slice(0, 10)}
            value={values.deadline}
            onChange={(e) => patch({ deadline: e.target.value })}
          />
          <Checkbox
            checked={values.required}
            label="Обязательный курс"
            onChange={() => patch({ required: !values.required })}
          />
          <Input
            label="Комментарий наставника"
            value={values.comment}
            onChange={(e) => patch({ comment: e.target.value })}
          />
          <small>
            Повторное назначение той же версии сохранит прежний прогресс и срок.
          </small>
          {error && <Alert>{error.message}</Alert>}
          <Button
            type="submit"
            loading={busy}
            disabled={
              !published.some((c) => c.id === values.courseId) ||
              (!values.department && !values.userIds.length)
            }
          >
            Назначить
          </Button>
        </form>
      ) : (
        <EmptyState title="Сначала опубликуйте курс">
          <Link className="link" to="/studio">
            К курсам
          </Link>
        </EmptyState>
      )}
    </Modal>
  );
}

function AssignmentForm({
  close,
  done,
  params,
}: {
  close: () => void;
  done: (message: string) => void;
  params: URLSearchParams;
}) {
  const directory = useResource<Directory>("/directory");
  const courses = useResource<StudioCourse[]>("/studio/courses");
  const assign = useMutation({
    mutationFn: (data: AssignmentInput) =>
      post<{ created: number }>(assignmentsPath, data),
    onSuccess: async ({ created }) => {
      await invalidate("/studio", "/events");
      done(
        created
          ? "Новых назначений · " + created
          : "Эта версия уже назначена. Результаты сохранены.",
      );
    },
  });
  if (directory.error || courses.error)
    return (
      <Modal title="Назначение" onClose={close}>
        <ErrorState
          error={(directory.error ?? courses.error)!}
          retry={() => {
            void courses.refetch();
            void directory.refetch();
          }}
        />
      </Modal>
    );
  if (!directory.data || !courses.data)
    return (
      <Modal title="Назначение" onClose={close}>
        <Skeleton />
      </Modal>
    );
  const user = Number(params.get("user")),
    courseId = Number(params.get("course")),
    department = Number(params.get("department"));
  return (
    <AssignmentDialog
      courses={courses.data}
      directory={directory.data}
      defaults={{
        ...(courseId ? { courseId } : {}),
        userIds: directory.data.members.some(
          (m) => m.id === user && m.active && m.role === "employee",
        )
          ? [user]
          : [],
        department: directory.data.departments.some(
          (d) => d.id === department && !d.archived,
        )
          ? department
          : 0,
      }}
      close={() => {
        if (!assign.isPending) close();
      }}
      submit={assign.mutate}
      busy={assign.isPending}
      error={assign.error}
    />
  );
}

function ResultTable({
  list,
  userId,
}: {
  list: StudioAssignment[];
  userId?: number;
}) {
  if (!list.length)
    return (
      <EmptyState title="Нет назначений">
        Здесь появятся прогресс и результаты экзаменов.
      </EmptyState>
    );
  return (
    <div className="panel overflow-hidden p-0">
      <Table
        columns={[
          ...(!userId ? ["Сотрудник"] : []),
          "Курс",
          "Срок",
          "Статус",
          "Модули",
          "Экзамен",
        ]}
        caption="История обучения"
      >
        {list.map((a) => (
          <tr key={a.id}>
            {!userId && <td>{a.name}</td>}
            <td>
              <strong>
                {a.title} · v{a.version}
              </strong>
              <small className="block">
                {a.assigned} · {a.required ? "Обязательный" : "По желанию"}
              </small>
              {a.comment && <p className="text-sm">{a.comment}</p>}
            </td>
            <td>{a.deadline || "—"}</td>
            <td>
              <AssignmentStatus status={a.status} />
            </td>
            <td>
              {a.passed} из {a.total}
            </td>
            <td>
              {a.best === null ? (
                "—"
              ) : (
                <details>
                  <summary>{a.best}%</summary>Попытки ·{" "}
                  {a.scores.map((s) => s + "%").join(", ")}
                </details>
              )}
            </td>
          </tr>
        ))}
      </Table>
    </div>
  );
}

export function Results({ userId }: { userId: number }) {
  const results = useResource<StudioAssignment[]>(assignmentsPath);
  if (results.isPending) return <Skeleton />;
  if (results.error)
    return <ErrorState error={results.error} retry={results.refetch} />;
  return (
    <ResultTable
      list={results.data.filter((a) => a.userId === userId)}
      userId={userId}
    />
  );
}

export function Assignments({ learning }: { learning: boolean }) {
  const results = useResource<StudioAssignment[]>(assignmentsPath);
  const [query, search] = useState("");
  const [status, filter] = useState("");
  const [notice, setNotice] = useState("");
  const [params, change] = useSearchParams();
  const open = ["course", "department", "user", "new"].some((key) =>
    params.has(key),
  );
  const close = () => change({}, { replace: true });
  if (results.isPending) return <Skeleton />;
  if (results.error)
    return <ErrorState error={results.error} retry={results.refetch} />;
  const list = results.data.filter(
    (a) =>
      (!status || status === a.status) &&
      (a.title + " " + a.name)
        .toLowerCase()
        .includes(query.trim().toLowerCase()),
  );
  return (
    <>
      <PageHeader
        title={learning ? "Моё обучение" : "Назначения"}
        subtitle={
          learning
            ? "Доступные курсы и результаты экзаменов"
            : "Отслеживайте сроки и результаты обучения"
        }
        action={
          !learning && (
            <Button onClick={() => change({ new: "1" })}>
              <Plus size={18} />
              Назначить курс
            </Button>
          )
        }
      />
      {!!results.data.length && (
        <div className="studio-fields mb-5">
          <Input
            type="search"
            label="Поиск"
            placeholder={learning ? "Название курса" : "Курс или сотрудник"}
            value={query}
            onChange={(e) => search(e.target.value)}
          />
          <Select
            label="Статус"
            value={status}
            onChange={(e) => filter(e.target.value)}
          >
            <option value="">Все назначения</option>
            {Object.entries(labels).map(([v, label]) => (
              <option key={v} value={v}>
                {label}
              </option>
            ))}
          </Select>
        </div>
      )}
      {!learning ? (
        <ResultTable list={list} />
      ) : !list.length ? (
        <EmptyState
          title={
            results.data.length ? "Ничего не найдено" : "Нет назначенных курсов"
          }
        >
          {results.data.length
            ? "Измените условия поиска."
            : "Когда наставник назначит курс, он появится здесь."}
        </EmptyState>
      ) : (
        <div className="course-grid">
          {list.map((a) => (
            <CourseCard
              title={a.title + " · v" + a.version}
              key={a.id}
              tone={a.id}
              icon={<BookMarked size={22} />}
              status={<AssignmentStatus status={a.status} />}
            >
              <small>
                {a.required ? "Обязательный" : "По желанию"} ·{" "}
                {a.deadline ? "до " + a.deadline : "без срока"}
              </small>
              {a.comment && <p>{a.comment}</p>}
              <div className="mt-auto">
                <small>
                  Модули · {a.passed} из {a.total}
                </small>
                <ProgressBar value={(100 * a.passed) / a.total} />
              </div>
              {a.best !== null && <p>Экзамен · {a.best}%</p>}
              <Link className="button primary" to={"/learning/" + a.id}>
                {a.status === "completed" || a.status === "exhausted"
                  ? "Результаты"
                  : a.passed || a.status === "progress"
                    ? "Продолжить"
                    : "Начать"}
              </Link>
            </CourseCard>
          ))}
        </div>
      )}
      {open && !learning && (
        <AssignmentForm
          params={params}
          close={close}
          done={(text) => {
            close();
            setNotice(text);
          }}
        />
      )}
      {notice && <Toast message={notice} onClose={() => setNotice("")} />}
    </>
  );
}
