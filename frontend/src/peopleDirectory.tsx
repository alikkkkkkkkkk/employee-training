import { useState } from "react";
import { useMutation } from "@tanstack/react-query";
import { Link, useLocation } from "react-router-dom";
import { ArrowDownAZ, ArrowUpAZ, Copy, Plus, UserPlus } from "lucide-react";
import { invalidate, post, useResource, type WorkspaceSession } from "./api";
import type { Department, Directory, Invitation, Member } from "./company";
import { EmployeePicker, Results } from "./studio-assignments";
import type { StudioAnalytics } from "./studio-contract";
import {
  Alert,
  Avatar,
  Badge,
  Button,
  Checkbox,
  EmptyState,
  ErrorState,
  Input,
  Modal,
  PageHeader,
  Select,
  Skeleton,
  Tabs,
  Toast,
} from "./ui";
import {
  ConfirmationDialog,
  DataTable,
  DepartmentSelector,
  FormField,
  RoleSelector,
  SearchInput,
  StatusBadge,
  roleNames,
} from "./peopleControls";

type User = WorkspaceSession["user"];
type View = { user: User; data: Directory; done: (message: string) => void };
type Dialog = View & { close: () => void };

function manages(user: User) {
  return user.role === "admin" || user.role === "owner";
}

function editable(user: User, member: Member) {
  return (
    manages(user) &&
    user.id !== member.id &&
    member.role !== "owner" &&
    (user.role === "owner" || member.role !== "admin")
  );
}

function departmentName(data: Directory, id: number) {
  return id
    ? (data.departments.find((d) => d.id === id)?.name ?? "Недоступен")
    : "Без отдела";
}

function personName({ data, user }: View, id: number) {
  if (!id) return "Не назначен";
  if (id === user.id) return user.name;
  return data.members.find((m) => m.id === id)?.name ?? "Недоступен";
}

function useSave(path: string, onSuccess: () => void) {
  return useMutation({
    mutationFn: (payload: unknown) => post(path, payload),
    onSuccess: async () => {
      await invalidate("/directory", "/events", "/studio");
      onSuccess();
    },
  });
}

function InviteDialog({ data, user, close }: Dialog) {
  const [email, setEmail] = useState("");
  const [role, setRole] = useState("employee");
  const [department, setDepartment] = useState(0);
  const [feedback, setFeedback] = useState("");
  const create = useMutation({
    mutationFn: () =>
      post<{ token: string }>("/invite", {
        email: email.trim(),
        role,
        department,
      }),
    onSuccess: () => invalidate("/directory", "/events"),
    gcTime: 0,
  });
  const link = create.data
    ? location.origin + "/app/#invite=" + encodeURIComponent(create.data.token)
    : "";
  async function copy() {
    try {
      await navigator.clipboard.writeText(link);
      setFeedback("Ссылка скопирована");
    } catch {
      setFeedback("Выделите ссылку в поле и скопируйте вручную.");
    }
  }
  return (
    <Modal
      title="Пригласить сотрудника"
      onClose={() => {
        if (!create.isPending) close();
      }}
    >
      {link ? (
        <div className="grid gap-4">
          <Alert tone="success">
            Ссылка действует 7 дней. Отправьте её на {email.trim()}. После
            закрытия окна скопировать ссылку ещё раз не получится.
          </Alert>
          <Input
            label="Ссылка-приглашение"
            readOnly
            value={link}
            onFocus={(e) => e.target.select()}
          />
          {feedback && <p role="status">{feedback}</p>}
          <div className="spread">
            <Button onClick={copy}>
              <Copy size={17} /> Скопировать ссылку
            </Button>
            <Button variant="secondary" onClick={close}>
              Готово
            </Button>
          </div>
        </div>
      ) : (
        <form
          className="grid gap-4"
          onSubmit={(e) => {
            e.preventDefault();
            if (!create.isPending) create.mutate();
          }}
        >
          <Input
            label="Электронная почта"
            type="email"
            placeholder="name@company.ru"
            value={email}
            required
            onChange={(e) => setEmail(e.target.value)}
          />
          <RoleSelector
            allowAdmin={user.role === "owner"}
            value={role}
            onChange={(e) => setRole(e.target.value)}
          />
          <DepartmentSelector
            departments={data.departments}
            value={department}
            onChange={(e) => setDepartment(Number(e.target.value))}
          />
          <small>
            Передайте одноразовую ссылку сотруднику самостоятельно. Войти по ней
            можно только с указанной почтой.
          </small>
          {create.error && <Alert>{create.error.message}</Alert>}
          <Button type="submit" loading={create.isPending}>
            Создать ссылку
          </Button>
        </form>
      )}
    </Modal>
  );
}

const inviteStatuses: Record<string, string> = {
  pending: "Ожидает",
  accepted: "Принято",
  expired: "Истекло",
  revoked: "Отозвано",
};

function Invitations({ data, user, done }: View) {
  const [target, setTarget] = useState<Invitation>();
  const revoke = useSave("/revoke", () => {
    setTarget(undefined);
    done("Приглашение отозвано");
  });
  return (
    <section className="people-panel">
      <DataTable
        caption="Приглашения"
        rows={data.invitations}
        empty="Приглашений пока нет"
        columns={[
          "Почта",
          "Роль",
          "Отдел",
          "Действует до",
          "Статус",
          "Действия",
        ]}
        cells={(item) => [
          item.email,
          roleNames[item.role],
          departmentName(data, item.department),
          new Date(item.expires).toLocaleString("ru-RU"),
          <Badge
            tone={
              item.status === "pending"
                ? "accent"
                : item.status === "accepted"
                  ? "success"
                  : "neutral"
            }
          >
            {inviteStatuses[item.status]}
          </Badge>,
          item.status === "pending" &&
            (item.role !== "admin" || user.role === "owner") && (
              <Button variant="quiet" onClick={() => setTarget(item)}>
                Отозвать
              </Button>
            ),
        ]}
      />
      {target && (
        <ConfirmationDialog
          title="Отозвать приглашение?"
          confirm="Отозвать"
          error={revoke.error}
          loading={revoke.isPending}
          onClose={() => {
            revoke.reset();
            setTarget(undefined);
          }}
          onConfirm={() => revoke.mutate({ id: target.id })}
        >
          Ссылка для {target.email} перестанет действовать.
        </ConfirmationDialog>
      )}
    </section>
  );
}

function MemberDialog({
  members,
  user,
  data,
  done,
  close,
}: Dialog & { members: Member[] }) {
  const [field, setField] = useState("department");
  const [department, setDepartment] = useState(
    members.length === 1 ? String(members[0].department) : "",
  );
  const [mentor, setMentor] = useState(
    members.length === 1 ? String(members[0].mentor) : "",
  );
  const [role, setRole] = useState(
    members.length === 1 ? members[0].role : "employee",
  );
  const save = useSave("/members", () => {
    close();
    done("Данные сотрудников обновлены");
  });
  const active = field === "enable";
  const change =
    field === "role"
      ? { role }
      : field === "department"
        ? { department: Number(department) }
        : field === "mentor"
          ? { mentor: Number(mentor) }
          : { active };
  const valid =
    field === "department"
      ? department !== ""
      : field === "mentor"
        ? mentor !== ""
        : true;
  const target =
    members.length === 1
      ? members[0].name
      : "Выбрано сотрудников · " + members.length;
  return (
    <Modal
      title="Изменить данные"
      onClose={() => {
        if (!save.isPending) close();
      }}
    >
      <form
        className="grid gap-4"
        onSubmit={(e) => {
          e.preventDefault();
          if (valid && !save.isPending)
            save.mutate({ ids: members.map((m) => m.id), ...change });
        }}
      >
        <p>{target}</p>
        <Select
          label="Действие"
          value={field}
          onChange={(e) => {
            save.reset();
            setField(e.target.value);
          }}
          disabled={save.isPending}
        >
          <option value="department">Изменить отдел</option>
          {members.every((m) => m.role === "employee") && (
            <option value="mentor">Назначить наставника</option>
          )}
          <option value="role">Изменить роль</option>
          {members.some((m) => m.active) && (
            <option value="disable">Деактивировать</option>
          )}
          {members.some((m) => !m.active) && (
            <option value="enable">Восстановить доступ</option>
          )}
        </Select>
        {field === "department" && (
          <>
            <DepartmentSelector
              departments={data.departments}
              value={department}
              required
              onChange={(e) => setDepartment(e.target.value)}
            />
            <small>
              При переводе сохраняются назначения и результаты обучения. Курсы
              нового отдела нужно назначить отдельно.
            </small>
          </>
        )}
        {field === "mentor" && (
          <Select
            label="Наставник"
            value={mentor}
            required
            onChange={(e) => setMentor(e.target.value)}
          >
            <option value="" disabled>
              Выберите наставника
            </option>
            <option value="0">Без наставника</option>
            {data.members
              .filter((m) => m.active && m.role === "mentor")
              .map((m) => (
                <option key={m.id} value={m.id}>
                  {m.name} · {m.email}
                </option>
              ))}
          </Select>
        )}
        {field === "role" && (
          <>
            <RoleSelector
              allowAdmin={user.role === "owner"}
              value={role}
              onChange={(e) => setRole(e.target.value)}
            />
            <Alert tone="accent">
              Новые права вступят в силу сразу. При смене роли наставника его
              подопечные останутся без личного наставника.
            </Alert>
          </>
        )}
        {field === "disable" && (
          <Alert>
            Сотрудники потеряют доступ к организации. Связи с подопечными и
            руководимыми отделами будут сняты. История обучения сохранится.
          </Alert>
        )}
        {field === "enable" && (
          <Alert tone="accent">
            Сотрудники снова получат доступ к организации с прежней ролью.
          </Alert>
        )}
        {save.error && <Alert>{save.error.message}</Alert>}
        <Button
          type="submit"
          variant={field === "disable" ? "danger" : "primary"}
          disabled={!valid}
          loading={save.isPending}
        >
          {field === "disable"
            ? "Подтвердить деактивацию"
            : field === "enable"
              ? "Восстановить доступ"
              : field === "role"
                ? "Подтвердить смену роли"
                : "Сохранить"}
        </Button>
      </form>
    </Modal>
  );
}

function StaffTable({ members, ...view }: View & { members: Member[] }) {
  const { user, data } = view;
  const [ids, setIds] = useState<number[]>([]);
  const [edit, setEdit] = useState(false);
  const selected = members.filter(
    (m) => ids.includes(m.id) && editable(user, m),
  );
  const allowed = members.filter((m) => editable(user, m));
  return (
    <>
      <div className="spread people-actions">
        {allowed.length ? (
          <Checkbox
            label={"Выбрать всех доступных · " + allowed.length}
            checked={selected.length === allowed.length}
            onChange={(e) =>
              setIds(e.target.checked ? allowed.map((m) => m.id) : [])
            }
          />
        ) : (
          <span>Всего · {members.length}</span>
        )}
        {selected.length > 0 && (
          <Button variant="secondary" onClick={() => setEdit(true)}>
            Изменить выбранных · {selected.length}
          </Button>
        )}
      </div>
      <DataTable
        rows={members}
        caption="Сотрудники"
        empty="Сотрудники не найдены"
        columns={["Сотрудник", "Роль", "Отдел", "Статус"]}
        cells={(m) => [
          <div className="person">
            {editable(user, m) && (
              <Checkbox
                label=""
                aria-label={"Выбрать " + m.name}
                checked={ids.includes(m.id)}
                onChange={(e) =>
                  setIds(
                    e.target.checked
                      ? [...ids, m.id]
                      : ids.filter((id) => id !== m.id),
                  )
                }
              />
            )}
            <Avatar name={m.name} />
            <div>
              <Link className="link" to={"/employees/" + m.id}>
                {m.name}
              </Link>
              <small>{m.email}</small>
            </div>
          </div>,
          roleNames[m.role],
          departmentName(data, m.department),
          <StatusBadge active={m.active} />,
        ]}
      />
      {edit && selected.length > 0 && (
        <MemberDialog
          {...view}
          members={selected}
          close={() => {
            setEdit(false);
            setIds([]);
          }}
        />
      )}
    </>
  );
}

function Employees(view: View) {
  const { user, data } = view;
  const [tab, setTab] = useState("staff");
  const [invite, setInvite] = useState(false);
  const [q, setQ] = useState("");
  const [role, setRole] = useState("");
  const [department, setDepartment] = useState("");
  const [status, setStatus] = useState("");
  const [ascending, setAscending] = useState(true);
  const people = data.members
    .filter(
      (m) =>
        (m.name + " " + m.email)
          .toLowerCase()
          .includes(q.trim().toLowerCase()) &&
        (!role || m.role === role) &&
        (!status || String(m.active) === status) &&
        (!department || m.department === Number(department)),
    )
    .sort((a, b) => a.name.localeCompare(b.name, "ru") * (ascending ? 1 : -1));
  const Sort = ascending ? ArrowDownAZ : ArrowUpAZ;
  return (
    <>
      <PageHeader
        title="Сотрудники"
        subtitle={
          manages(user)
            ? "Команда, роли и доступ к организации"
            : "Ваши подопечные и сотрудники ваших отделов"
        }
        action={
          manages(user) && (
            <Button onClick={() => setInvite(true)}>
              <UserPlus size={17} />
              Пригласить сотрудника
            </Button>
          )
        }
      />
      <div className="spread mb-4">
        {manages(user) && (
          <Tabs
            label="Участники"
            items={[
              { id: "staff", label: "Команда · " + data.members.length },
              { id: "invites", label: "Приглашения" },
            ]}
            selected={tab}
            onChange={setTab}
          />
        )}
        {tab === "staff" && (
          <Button variant="quiet" onClick={() => setAscending(!ascending)}>
            <Sort size={17} />
            {ascending ? "По имени А–Я" : "По имени Я–А"}
          </Button>
        )}
      </div>
      {tab === "invites" && manages(user) ? (
        <Invitations {...view} />
      ) : (
        <section className="people-panel">
          <div className="people-toolbar">
            <SearchInput value={q} onChange={(e) => setQ(e.target.value)} />
            <DepartmentSelector
              filter
              departments={data.departments}
              value={department}
              onChange={(e) => setDepartment(e.target.value)}
            />
            <RoleSelector
              filter
              value={role}
              onChange={(e) => setRole(e.target.value)}
            />
            <Select
              label="Статус"
              value={status}
              onChange={(e) => setStatus(e.target.value)}
            >
              <option value="">Любой статус</option>
              <option value="true">Активен</option>
              <option value="false">Без доступа</option>
            </Select>
          </div>
          <StaffTable
            key={JSON.stringify([q, role, department, status, ascending])}
            {...view}
            members={people}
          />
        </section>
      )}
      {invite && <InviteDialog {...view} close={() => setInvite(false)} />}
    </>
  );
}

function Employee({ member, ...view }: View & { member: Member }) {
  const [edit, setEdit] = useState(false);
  return (
    <>
      <Link className="crumb" to="/employees">
        ← Сотрудники
      </Link>
      <PageHeader
        title={member.name}
        subtitle={member.email}
        action={
          editable(view.user, member) && (
            <Button variant="secondary" onClick={() => setEdit(true)}>
              Изменить данные
            </Button>
          )
        }
      />
      <dl className="panel grid grid-cols-2 md:grid-cols-4 gap-5 mb-7">
        <div>
          <dt className="text-sm text-muted mb-1">Статус</dt>
          <dd>
            <StatusBadge active={member.active} />
          </dd>
        </div>
        <div>
          <dt className="text-sm text-muted mb-1">Роль</dt>
          <dd>{roleNames[member.role]}</dd>
        </div>
        <div>
          <dt className="text-sm text-muted mb-1">Отдел</dt>
          <dd>{departmentName(view.data, member.department)}</dd>
        </div>
        <div>
          <dt className="text-sm text-muted mb-1">Наставник</dt>
          <dd>{personName(view, member.mentor)}</dd>
        </div>
      </dl>
      <div className="spread mb-4">
        <h2>Курсы и результаты</h2>
        {member.active && member.role === "employee" && (
          <Link
            className="button primary"
            to={"/assignments?user=" + member.id}
          >
            Назначить курс
          </Link>
        )}
      </div>
      <Results userId={member.id} />
      {edit && editable(view.user, member) && (
        <MemberDialog
          {...view}
          members={[member]}
          close={() => setEdit(false)}
        />
      )}
    </>
  );
}

function DepartmentDialog({
  data,
  department,
  done,
  close,
}: Dialog & { department?: Department }) {
  const [values, set] = useState(
    department ?? {
      id: 0,
      name: "",
      description: "",
      lead: 0,
      archived: false,
    },
  );
  const save = useSave("/departments", () => {
    close();
    done(department ? "Изменения сохранены" : "Отдел создан");
  });
  return (
    <Modal
      title={department ? "Изменить отдел" : "Создать отдел"}
      onClose={() => {
        if (!save.isPending) close();
      }}
    >
      <form
        className="grid gap-4"
        onSubmit={(e) => {
          e.preventDefault();
          if (!save.isPending) save.mutate(values);
        }}
      >
        <Input
          label="Название отдела"
          required
          value={values.name}
          onChange={(e) => set({ ...values, name: e.target.value })}
        />
        <FormField
          label="Описание"
          value={values.description}
          onChange={(e) => set({ ...values, description: e.target.value })}
        />
        <Select
          label="Руководитель"
          value={values.lead}
          onChange={(e) => set({ ...values, lead: Number(e.target.value) })}
        >
          <option value={0}>Не назначен</option>
          {data.members
            .filter((m) => m.active && m.role !== "employee")
            .map((m) => (
              <option key={m.id} value={m.id}>
                {m.name} · {m.email}
              </option>
            ))}
        </Select>
        <small>
          Наставник, назначенный руководителем, сможет видеть прогресс всех
          сотрудников отдела и назначать им курсы.
        </small>
        {save.error && <Alert>{save.error.message}</Alert>}
        <Button
          type="submit"
          disabled={!values.name.trim()}
          loading={save.isPending}
        >
          Сохранить
        </Button>
      </form>
    </Modal>
  );
}

function AddMembers({
  data,
  department,
  done,
  close,
}: Dialog & { department: Department }) {
  const [ids, set] = useState<number[]>([]);
  const save = useSave("/members", () => {
    close();
    done("Сотрудники добавлены в отдел");
  });
  return (
    <Modal
      title="Добавить сотрудников"
      onClose={() => {
        if (!save.isPending) close();
      }}
    >
      <div className="grid gap-4">
        <EmployeePicker
          members={data.members.filter((m) => m.department !== department.id)}
          value={ids}
          onChange={set}
        />
        <small>
          Выбранные сотрудники перейдут в отдел «{department.name}». Их
          назначения и результаты сохранятся. Новые курсы потребуется назначить
          отдельно.
        </small>
        {save.error && <Alert>{save.error.message}</Alert>}
        <Button
          disabled={!ids.length}
          loading={save.isPending}
          onClick={() => save.mutate({ ids, department: department.id })}
        >
          Добавить в отдел
        </Button>
      </div>
    </Modal>
  );
}

function Departments(view: View) {
  const [create, setCreate] = useState(false);
  const { data, user } = view;
  return (
    <>
      <PageHeader
        title="Отделы"
        subtitle="Состав и руководители подразделений"
        action={
          manages(user) && (
            <Button onClick={() => setCreate(true)}>
              <Plus size={18} />
              Создать отдел
            </Button>
          )
        }
      />
      <section className="people-panel">
        <DataTable
          caption="Отделы"
          rows={data.departments}
          empty="Отделов пока нет"
          columns={["Название", "Руководитель", "Участники", "Статус"]}
          cells={(d) => [
            <Link className="link" to={"/departments/" + d.id}>
              {d.name}
            </Link>,
            personName(view, d.lead),
            data.members.filter((m) => m.department === d.id).length,
            d.archived ? <Badge>В архиве</Badge> : <StatusBadge active />,
          ]}
        >
          {manages(user) &&
            "Создайте первый отдел, чтобы назначать курсы сразу группе сотрудников."}
        </DataTable>
      </section>
      {create && <DepartmentDialog {...view} close={() => setCreate(false)} />}
    </>
  );
}

function DepartmentInfo({
  department,
  ...view
}: View & { department: Department }) {
  const { user, data } = view;
  const [modal, setModal] = useState("");
  function close() {
    setModal("");
  }
  const archive = useSave("/departments", () => {
    close();
    view.done("Отдел перенесён в архив");
  });
  const analytics = useResource<StudioAnalytics>(
    "/studio/analytics",
    !department.archived,
  );
  const summary = analytics.data?.byDepartment.find(
    (row) => row.id === department.id,
  );
  const members = data.members.filter((m) => m.department === department.id);
  return (
    <>
      <Link className="crumb" to="/departments">
        ← Отделы
      </Link>
      <PageHeader
        title={department.name}
        subtitle={department.description}
        action={
          manages(user) &&
          !department.archived && (
            <div className="flex flex-wrap gap-2">
              <Button variant="secondary" onClick={() => setModal("edit")}>
                Изменить отдел
              </Button>
              <Button variant="quiet" onClick={() => setModal("archive")}>
                В архив
              </Button>
            </div>
          )
        }
      />
      {department.archived ? (
        <EmptyState title="Отдел в архиве">
          Состав расформирован. Результаты обучения сохранены в карточках
          сотрудников.
        </EmptyState>
      ) : (
        <>
          <div className="panel grid gap-4 mb-7">
            <div className="spread">
              <p>
                Руководитель ·{" "}
                <strong>{personName(view, department.lead)}</strong>
              </p>
              <Link
                className="link"
                to={"/analytics#department-" + department.id}
              >
                Аналитика отдела
              </Link>
            </div>
            {analytics.isPending ? (
              <Skeleton />
            ) : analytics.error ? (
              <ErrorState error={analytics.error} retry={analytics.refetch} />
            ) : (
              <div className="flex flex-wrap gap-4">
                <p>Назначений · <strong>{summary?.assignments ?? 0}</strong></p>
                <p>Средний прогресс · <strong>{summary?.progress ?? 0}%</strong></p>
              </div>
            )}
            <div className="spread">
              <small>
                Назначение получат только активные сотрудники текущего состава.
                Для новых участников курс нужно назначить отдельно.
              </small>
              {members.some((m) => m.active && m.role === "employee") && (
                <Link
                  className="button primary"
                  to={"/assignments?department=" + department.id}
                >
                  Назначить курс отделу
                </Link>
              )}
            </div>
          </div>
          <div className="spread mb-4">
            <h2>Участники · {members.length}</h2>
            {manages(user) && (
              <Button variant="secondary" onClick={() => setModal("add")}>
                Добавить сотрудников
              </Button>
            )}
          </div>
          <section className="people-panel">
            <StaffTable {...view} members={members} />
          </section>
        </>
      )}
      {modal === "edit" && (
        <DepartmentDialog {...view} department={department} close={close} />
      )}
      {modal === "add" && (
        <AddMembers {...view} department={department} close={close} />
      )}
      {modal === "archive" && (
        <ConfirmationDialog
          title="Архивировать отдел?"
          confirm="Архивировать"
          onClose={() => {
            archive.reset();
            close();
          }}
          onConfirm={() => archive.mutate({ ...department, archived: true })}
          loading={archive.isPending}
          error={archive.error}
        >
          Все участники покинут отдел «{department.name}». Открытые приглашения
          в этот отдел будут отозваны. Доступ к организации, назначения и
          результаты обучения сохранятся.
        </ConfirmationDialog>
      )}
    </>
  );
}

export function DirectoryPage({
  session,
  page,
}: {
  session: WorkspaceSession;
  page: string;
}) {
  const { user } = session;
  const allowed = manages(user) || user.role === "mentor";
  const directory = useResource<Directory>("/directory", allowed);
  const [message, done] = useState("");
  const [, , id] = useLocation().pathname.split("/");
  if (!allowed) return <EmptyState title="Нет доступа к разделу" />;
  if (directory.isPending) return <Skeleton />;
  if (directory.error)
    return <ErrorState error={directory.error} retry={directory.refetch} />;
  const data = directory.data;
  const view = { user, data, done };
  const department = data.departments.find((d) => d.id === Number(id));
  const member = data.members.find((m) => m.id === Number(id));
  const missing = (
    <EmptyState title="Запись недоступна">
      <Link className="link" to={"/" + page}>
        К списку
      </Link>
    </EmptyState>
  );
  return (
    <>
      {page === "departments" ? (
        !id ? (
          <Departments {...view} />
        ) : department ? (
          <DepartmentInfo key={id} {...view} department={department} />
        ) : (
          missing
        )
      ) : !id ? (
        <Employees {...view} />
      ) : member ? (
        <Employee key={id} {...view} member={member} />
      ) : (
        missing
      )}
      {message && <Toast message={message} onClose={() => done("")} />}
    </>
  );
}
