import { useEffect } from "react";
import { Link, Route, Routes, useLocation } from "react-router-dom";
import { useMutation } from "@tanstack/react-query";
import {
  Users,
  BookOpen,
  LibraryBig,
  Building2,
  Bell,
  Settings,
  ChartColumn,
  UserRound,
  ListChecks,
  LayoutDashboard,
  Plus,
} from "lucide-react";
import { post, restart, useResource, type WorkspaceSession } from "./api";
import {
  Sidebar,
  Select,
  Alert,
  PageHeader,
  StatCard,
  Skeleton,
  ErrorState,
} from "./ui";
import { People } from "./people";
import { Studio } from "./studio";
import type { StudioAnalytics } from "./studio-contract";
import { Knowledge, DocumentPage } from "./knowledge";
import "./workspace.css";

const roles: Record<string, string> = {
  owner: "Владелец",
  admin: "Администратор",
  mentor: "Наставник",
  employee: "Сотрудник",
};
export function OrganizationSwitcher({
  session,
  onSwitch,
  busy = false,
}: {
  session: WorkspaceSession;
  onSwitch: (id: number) => void;
  busy?: boolean;
}) {
  return (
    <div className="org-switch">
      <Select
        label="Организация"
        value={session.org}
        disabled={busy}
        onChange={(e) => onSwitch(Number(e.target.value))}
      >
        {session.organizations.map((o) => (
          <option key={o.id} value={o.id}>
            {o.name}
          </option>
        ))}
      </Select>
      <Link
        to="/onboarding"
        className="link inline-flex gap-1 items-center text-sm"
      >
        <Plus size={15} /> Добавить организацию
      </Link>
    </div>
  );
}

function Overview({ session }: { session: WorkspaceSession }) {
  const org = session.organizations.find((o) => o.id === session.org)!;
  const stats = useResource<StudioAnalytics>("/studio/analytics");
  const events = useResource<{
    audit: {
      id: number;
      object: number;
      actor: string;
      action: string;
      created: string;
    }[];
  }>("/events");
  if (stats.isPending) return <Skeleton />;
  if (stats.error)
    return <ErrorState error={stats.error} retry={stats.refetch} />;
  const d = stats.data;
  return (
    <>
      <PageHeader
        title={org.name}
        subtitle={org.description || "Обзор обучения команды"}
        action={
          org.logo && (
            <img
              src={org.logo}
              alt=""
              referrerPolicy="no-referrer"
              width={56}
            />
          )
        }
      />
      <div className="org-stats">
        <StatCard
          title="Сотрудники"
          value={d.employees}
          icon={<Users size={18} />}
          detail="Активны"
        />
        <StatCard
          title="Курсы"
          value={d.published}
          icon={<BookOpen size={18} />}
          detail="Опубликованы"
        />
        <StatCard
          title="Назначения"
          value={d.assignments}
          icon={<ListChecks size={18} />}
          detail={d.completed + " завершено"}
        />
        <StatCard
          title="Просрочено"
          value={d.overdue}
          icon={<Bell size={18} />}
          detail="Срок истёк"
        />
      </div>
      <section className="panel mt-6 grid gap-4">
        <h2>Работа с командой</h2>
        <div className="flex flex-wrap gap-3">
          {session.user.role !== "mentor" && (
            <Link className="button secondary" to="/departments">
              Отделы
            </Link>
          )}
          <Link className="button secondary" to="/employees">
            Сотрудники
          </Link>
          <Link className="button secondary" to="/studio">
            Каталог курсов
          </Link>
          <Link className="button primary" to="/assignments">
            Назначения
          </Link>
        </div>
      </section>
      {!!events.data?.audit.length && (
        <section className="panel mt-6 grid gap-4">
          <h2>Последние действия</h2>
          {events.data.audit.slice(0, 5).map((e) => (
            <div key={e.id} className="spread">
              <span>
                {e.action} №{e.object} · {e.actor}
              </span>
              <small>{new Date(e.created).toLocaleString("ru")}</small>
            </div>
          ))}
        </section>
      )}
    </>
  );
}
export function Company({ session }: { session: WorkspaceSession }) {
  const { pathname, hash } = useLocation();
  const role = session.user.role,
    staff = role !== "employee",
    admin = role === "admin" || role === "owner";
  const onboarding =
    !session.org || hash.startsWith("#invite=") || pathname === "/onboarding";
  const events = useResource<{ notifications: { read: boolean }[] }>(
    "/events",
    !onboarding,
  );
  const count = events.data?.notifications.filter((n) => !n.read).length;
  function leave(id: number) {
    if (
      !change.isPending &&
      window.dispatchEvent(new Event("workspace-leave", { cancelable: true }))
    )
      change.mutate(id);
  }
  const change = useMutation({
    mutationFn: (id: number) =>
      id ? post("/switch", { id }) : post("/logout"),
    onSuccess: () => restart(),
  });
  useEffect(() => {
    // Some browsers return a Promise, which React would treat as cleanup.
    window.scrollTo(0, 0);
  }, [pathname]);
  if (onboarding) return <People session={session} page="onboarding" />;
  const items = [
    ...(staff
      ? [
          { label: "Обзор", to: "/", icon: <LayoutDashboard /> },
          { label: "Курсы", to: "/studio", icon: <BookOpen /> },
          { label: "Сотрудники", to: "/employees", icon: <Users /> },
          ...(admin
            ? [{ label: "Отделы", to: "/departments", icon: <Building2 /> }]
            : []),
          { label: "Назначения", to: "/assignments", icon: <ListChecks /> },
          { label: "Аналитика", to: "/analytics", icon: <ChartColumn /> },
        ]
      : [{ label: "Моё обучение", to: "/learning", icon: <BookOpen /> }]),
    { label: "База знаний", to: "/knowledge", icon: <LibraryBig /> },
    {
      label: "Уведомления" + (count ? " · " + count : ""),
      to: "/notifications",
      icon: <Bell />,
    },
    ...(role === "owner"
      ? [{ label: "Настройки", to: "/settings", icon: <Settings /> }]
      : []),
    { label: "Профиль", to: "/profile", icon: <UserRound /> },
  ];
  return (
    <div className="shell org-shell">
      <Sidebar
        name={session.user.name}
        role={roles[role]}
        items={items}
        logout={() => leave(0)}
        switcher={
          <OrganizationSwitcher
            session={session}
            onSwitch={(id) => leave(id)}
            busy={change.isPending}
          />
        }
      />
      <main className="workspace">
        {change.error && <Alert>{change.error.message}</Alert>}
        <Routes>
          <Route
            index
            element={
              staff ? (
                <Overview session={session} />
              ) : (
                <Studio session={session} page="learning" />
              )
            }
          />
          {items
            .map(({ to }) => to.slice(1))
            .filter((page) => page && page !== "knowledge")
            .map((page) => (
              <Route
                key={page}
                path={page + "/*"}
                element={
                  ["learning", "assignments", "analytics", "studio"].includes(
                    page,
                  ) ? (
                    <Studio page={page} session={session} />
                  ) : (
                    <People page={page} session={session} />
                  )
                }
              />
            ))}
          <Route path="knowledge" element={<Knowledge mentor={staff} />} />
          <Route
            path="knowledge/:documentId"
            element={<DocumentPage mentor={staff} />}
          />
          <Route
            path="*"
            element={
              <Link className="link" to="/">
                Вернуться на главную
              </Link>
            }
          />
        </Routes>
      </main>
    </div>
  );
}
