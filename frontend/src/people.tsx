import { useState } from "react";
import { useMutation } from "@tanstack/react-query";
import { Bell, CheckCheck, Eye, EyeOff, LogOut } from "lucide-react";
import { Link } from "react-router-dom";
import {
  invalidate,
  post,
  restart,
  useResource,
  type WorkspaceSession,
} from "./api";
import type { Directory } from "./company";
import {
  Alert,
  Avatar,
  Brand,
  Button,
  EmptyState,
  ErrorState,
  Input,
  PageHeader,
  Select,
  Skeleton,
  Tabs,
  Toast,
} from "./ui";
import {
  ConfirmationDialog,
  DataTable,
  FormField,
  roleNames,
} from "./peopleControls";
import { DirectoryPage } from "./peopleDirectory";

function inviteCode(value: string) {
  const raw = value.trim();
  return raw.includes("#")
    ? (new URLSearchParams(raw.split("#")[1]).get("invite") ?? "")
    : raw;
}

export function Access() {
  const [register, setRegister] = useState(false);
  const [reveal, setReveal] = useState(false);
  const [login, setLogin] = useState("");
  const [name, setName] = useState("");
  const [password, setPassword] = useState("");
  const auth = useMutation({
    mutationFn: () =>
      register
        ? post("/register", {
            email: login.trim(),
            name: name.trim(),
            password,
          })
        : post("/login", { login: login.trim(), password }),
    onSuccess: () => restart(location.href),
  });
  return (
    <main className="login">
      <section className="login-art">
        <Brand />
        <div className="login-copy">
          <h1>Обучение команды</h1>
          <p>
            Курсы, адаптация сотрудников и база знаний компании в одном
            пространстве.
          </p>
        </div>
        <div className="stack-art" aria-hidden>
          {[1, 2, 3].map((n) => (
            <div key={n}>
              <span />
              <i />
              <b />
            </div>
          ))}
        </div>
      </section>
      <div className="login-form">
        <form
          className="grid gap-5"
          onSubmit={(event) => {
            event.preventDefault();
            if (!auth.isPending) auth.mutate();
          }}
        >
          <h2>{register ? "Регистрация" : "Вход в кабинет"}</h2>
          {inviteCode(location.hash) && (
            <Alert tone="accent">
              Используйте почту, на которую вас пригласили в организацию.
            </Alert>
          )}
          {register && (
            <Input
              label="Имя и фамилия"
              autoComplete="name"
              required
              pattern={String.raw`.*\S\s+\S.*`}
              title="Введите имя и фамилию через пробел"
              value={name}
              onChange={(e) => setName(e.target.value)}
            />
          )}
          <Input
            label={register ? "Электронная почта" : "Логин"}
            type={register ? "email" : "text"}
            required
            autoComplete="username"
            value={login}
            onChange={(e) => setLogin(e.target.value)}
            placeholder={register ? "name@company.ru" : "Почта или логин"}
          />
          <div className="password">
            <Input
              label="Пароль"
              type={reveal ? "text" : "password"}
              required
              minLength={register ? 10 : undefined}
              placeholder={register ? "От 10 до 128 символов" : undefined}
              maxLength={register ? 128 : undefined}
              autoComplete={register ? "new-password" : "current-password"}
              value={password}
              onChange={(e) => setPassword(e.target.value)}
            />
            <Button
              variant="quiet"
              aria-label={reveal ? "Скрыть пароль" : "Показать пароль"}
              onClick={() => setReveal(!reveal)}
            >
              {reveal ? <EyeOff size={18} /> : <Eye size={18} />}
            </Button>
            {register && (
              <small className="block mt-2">От 10 до 128 символов</small>
            )}
          </div>
          {auth.error && <Alert>{auth.error.message}</Alert>}
          <Button type="submit" loading={auth.isPending}>
            {register ? "Зарегистрироваться" : "Войти"}
          </Button>
          <Button
            variant="secondary"
            disabled={auth.isPending}
            onClick={() => {
              setRegister(!register);
              setPassword("");
              setReveal(false);
              auth.reset();
            }}
          >
            {register ? "Уже есть аккаунт? Войти" : "Создать аккаунт"}
          </Button>
        </form>
      </div>
    </main>
  );
}

function OrganizationForm({
  organization,
}: {
  organization?: WorkspaceSession["organizations"][number];
}) {
  const [name, setName] = useState(organization?.name ?? "");
  const [description, setDescription] = useState(
    organization?.description ?? "",
  );
  const [logo, setLogo] = useState(organization?.logo ?? "");
  const save = useMutation({
    mutationFn: () =>
      post(organization ? "/organization" : "/organizations", {
        name: name.trim(),
        description: description.trim(),
        logo: logo.trim(),
      }),
    onSuccess: () => restart(organization ? location.href : undefined),
  });
  return (
    <form
      className="grid gap-4"
      onSubmit={(e) => {
        e.preventDefault();
        if (!save.isPending) save.mutate();
      }}
    >
      <Input
        label="Название организации"
        required
        value={name}
        onChange={(e) => setName(e.target.value)}
      />
      <FormField
        label="Описание"
        value={description}
        onChange={(e) => setDescription(e.target.value)}
        placeholder="Чем занимается компания"
      />
      <Input
        label="Логотип"
        placeholder="https://company.ru/logo.png"
        type="url"
        pattern="https://.+"
        value={logo}
        onChange={(e) => setLogo(e.target.value)}
      />
      {save.error && <Alert>{save.error.message}</Alert>}
      <Button
        className="justify-self-start"
        type="submit"
        loading={save.isPending}
      >
        {organization ? "Сохранить изменения" : "Создать организацию"}
      </Button>
    </form>
  );
}

function Onboarding({ session }: { session: WorkspaceSession }) {
  const [token, setToken] = useState(() => inviteCode(location.hash));
  const [mode, setMode] = useState(token ? "accept" : "create");
  const accept = useMutation({
    mutationFn: () => post("/accept", { token: inviteCode(token) }),
    onSuccess: () => restart(),
  });
  const logout = useMutation({
    mutationFn: () => post("/logout"),
    onSuccess: () => restart(location.href),
  });
  return (
    <main className="people-onboard">
      <div className="spread">
        <Brand />
        <Button
          variant="quiet"
          loading={logout.isPending}
          onClick={() => logout.mutate()}
        >
          <LogOut size={17} /> Выйти
        </Button>
      </div>
      {logout.error && <Alert>{logout.error.message}</Alert>}
      <section className="panel">
        <PageHeader
          title="Рабочее пространство"
          subtitle={session.user.login}
        />
        <Tabs
          label="Выбор организации"
          items={[
            { id: "create", label: "Новая организация" },
            { id: "accept", label: "По приглашению" },
          ]}
          selected={mode}
          onChange={setMode}
        />
        {mode === "create" ? (
          <>
            <p className="text-sm text-muted mb-5">
              Вы станете владельцем организации и сможете пригласить команду.
            </p>
            <OrganizationForm />
          </>
        ) : (
          <form
            className="grid gap-4"
            onSubmit={(e) => {
              e.preventDefault();
              if (!accept.isPending) accept.mutate();
            }}
          >
            <Input
              label="Ссылка или код приглашения"
              required
              value={token}
              onChange={(e) => setToken(e.target.value)}
              autoComplete="off"
            />
            {accept.error && <Alert>{accept.error.message}</Alert>}
            <Button type="submit" loading={accept.isPending}>
              Принять приглашение
            </Button>
          </form>
        )}
      </section>
      {!!session.org && (
        <a
          className="link inline-block mt-5"
          href="/app/"
          onClick={(e) => {
            e.preventDefault();
            restart();
          }}
        >
          Вернуться в организацию
        </a>
      )}
    </main>
  );
}

function Profile({ session }: { session: WorkspaceSession }) {
  const [name, setName] = useState(session.user.name);
  const [password, setPassword] = useState("");
  const [newPassword, setNewPassword] = useState("");
  const save = useMutation({
    mutationFn: () =>
      post("/profile", { name: name.trim(), password, newPassword }),
    onSuccess: () => restart(location.href),
  });
  return (
    <div className="people-settings">
      <PageHeader title="Профиль" />
      <form
        className="panel"
        onSubmit={(e) => {
          e.preventDefault();
          if (!save.isPending) save.mutate();
        }}
      >
        <div className="person">
          <Avatar name={session.user.name} />
          <div>
            <strong>{session.user.login}</strong>
            <small>{roleNames[session.user.role]}</small>
          </div>
        </div>
        <Input
          label="Имя и фамилия"
          autoComplete="name"
          value={name}
          onChange={(e) => setName(e.target.value)}
          required
        />
        <h2 className="mt-3">Смена пароля</h2>
        <p className="text-muted text-sm">
          Чтобы сохранить текущий пароль, оставьте оба поля пустыми.
        </p>
        <Input
          label="Текущий пароль"
          type="password"
          autoComplete="current-password"
          required={!!newPassword}
          value={password}
          onChange={(e) => setPassword(e.target.value)}
        />
        <Input
          label="Новый пароль"
          type="password"
          autoComplete="new-password"
          required={!!password}
          minLength={10}
          maxLength={128}
          value={newPassword}
          onChange={(e) => setNewPassword(e.target.value)}
          placeholder="От 10 до 128 символов"
        />
        {save.error && <Alert>{save.error.message}</Alert>}
        <Button
          className="justify-self-start"
          type="submit"
          loading={save.isPending}
        >
          Сохранить изменения
        </Button>
      </form>
      <Link to="/onboarding" className="link">
        Создать организацию или присоединиться к другой
      </Link>
    </div>
  );
}

function Settings({ session }: { session: WorkspaceSession }) {
  const org = session.organizations.find((o) => o.id === session.org);
  const directory = useResource<Directory>(
    "/directory",
    session.user.role === "owner",
  );
  const [id, setId] = useState(0);
  const [confirm, setConfirm] = useState(false);
  const transfer = useMutation({
    mutationFn: () => post("/transfer", { id }),
    onSuccess: () => restart(),
  });
  if (!org || session.user.role !== "owner")
    return <EmptyState title="Настройки доступны владельцу организации" />;
  const candidates =
    directory.data?.members.filter(
      (m) => m.active && m.id !== session.user.id,
    ) ?? [];
  const next = candidates.find((m) => m.id === id);
  return (
    <div className="people-settings">
      <PageHeader title="Настройки организации" subtitle={org.name} />
      <section className="panel">
        <OrganizationForm organization={org} />
      </section>
      <section className="panel">
        <h2>Передача владения</h2>
        {directory.isPending ? (
          <Skeleton />
        ) : directory.error ? (
          <ErrorState error={directory.error} retry={directory.refetch} />
        ) : !candidates.length ? (
          <p className="text-muted">
            Сначала пригласите в организацию другого пользователя.
          </p>
        ) : (
          <>
            <Select
              label="Новый владелец"
              value={id}
              onChange={(e) => setId(Number(e.target.value))}
            >
              <option value={0}>Выберите участника</option>
              {candidates.map((m) => (
                <option key={m.id} value={m.id}>
                  {m.name} · {m.email}
                </option>
              ))}
            </Select>
            <Button
              variant="secondary"
              className="justify-self-start"
              disabled={!next}
              onClick={() => setConfirm(true)}
            >
              Передать владение
            </Button>
          </>
        )}
      </section>
      {confirm && next && (
        <ConfirmationDialog
          title="Передать владение?"
          confirm="Подтвердить передачу"
          loading={transfer.isPending}
          error={transfer.error}
          onConfirm={() => transfer.mutate()}
          onClose={() => {
            transfer.reset();
            setConfirm(false);
          }}
        >
          <p>
            {next.name} ({next.email}) получит полные права в организации «
            {org.name}». Вы утратите права владельца.
          </p>
        </ConfirmationDialog>
      )}
    </div>
  );
}

interface Events {
  notifications: {
    id: number;
    message: string;
    created: string;
    read: boolean;
  }[];
  audit: {
    id: number;
    actor: string;
    action: string;
    object: number;
    created: string;
  }[];
}

function Notifications({ session }: { session: WorkspaceSession }) {
  const events = useResource<Events>("/events");
  const canAudit = ["owner", "admin"].includes(session.user.role);
  const [tab, setTab] = useState("all");
  const [notice, setNotice] = useState("");
  const read = useMutation({
    mutationFn: (id: number) => post("/read", { id }),
    onSuccess: async (_, id) => {
      await invalidate("/events");
      if (!id) setNotice("Все уведомления отмечены прочитанными");
    },
  });
  if (events.isPending) return <Skeleton />;
  if (events.error)
    return <ErrorState error={events.error} retry={events.refetch} />;
  const notifications = events.data.notifications ?? [];
  const unread = notifications.filter((n) => !n.read);
  const visible = tab === "unread" ? unread : notifications;
  const org = session.organizations.find((o) => o.id === session.org);
  return (
    <>
      <PageHeader
        title="Уведомления"
        subtitle={org?.name}
        action={
          tab !== "audit" &&
          unread.length > 0 && (
            <Button
              variant="secondary"
              loading={read.isPending}
              onClick={() => read.mutate(0)}
            >
              <CheckCheck size={17} />
              Прочитать все
            </Button>
          )
        }
      />
      <div className="mb-5">
        <Tabs
          label="События"
          selected={tab}
          onChange={setTab}
          items={[
            { id: "all", label: "Все" },
            { id: "unread", label: "Непрочитанные · " + unread.length },
            ...(canAudit ? [{ id: "audit", label: "Журнал действий" }] : []),
          ]}
        />
      </div>
      {read.error && <Alert>{read.error.message}</Alert>}
      <section className="people-panel">
        {tab === "audit" && canAudit ? (
          <DataTable
            caption="Журнал действий"
            empty="Событий пока нет"
            rows={events.data.audit ?? []}
            columns={["Кто", "Действие", "Объект", "Когда"]}
            cells={(event) => [
              event.actor,
              event.action,
              event.object ? "№ " + event.object : "Организация",
              new Date(event.created).toLocaleString("ru-RU"),
            ]}
          />
        ) : visible.length === 0 ? (
          <EmptyState
            title={tab === "unread" ? "Всё прочитано" : "Уведомлений пока нет"}
          />
        ) : (
          visible.map((n) => (
            <article
              key={n.id}
              className={"people-notice" + (n.read ? "" : " unread")}
            >
              <Bell size={18} aria-hidden />
              <div>
                <p>{n.message}</p>
                <small>{new Date(n.created).toLocaleString("ru-RU")}</small>
              </div>
              {!n.read && (
                <Button
                  variant="quiet"
                  disabled={read.isPending}
                  onClick={() => read.mutate(n.id)}
                >
                  Отметить прочитанным
                </Button>
              )}
            </article>
          ))
        )}
      </section>
      {notice && <Toast message={notice} onClose={() => setNotice("")} />}
    </>
  );
}

export function People({
  session,
  page,
}: {
  session: WorkspaceSession;
  page: string;
}) {
  switch (page) {
    case "onboarding":
      return <Onboarding session={session} />;
    case "profile":
      return <Profile session={session} />;
    case "settings":
      return <Settings session={session} />;
    case "notifications":
      return <Notifications session={session} />;
    default:
      return <DirectoryPage session={session} page={page} />;
  }
}
