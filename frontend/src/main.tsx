import { StrictMode, useEffect, useState } from "react";
import { createRoot } from "react-dom/client";
import { QueryClientProvider, useMutation } from "@tanstack/react-query";
import {
  BrowserRouter,
  Link,
  Route,
  Routes,
  useLocation,
  useNavigate,
} from "react-router-dom";
import { BookOpen, LibraryBig, Users, Eye, EyeOff } from "lucide-react";
import { client, post, useResource, type Session, type User } from "./api";
import {
  Alert,
  Brand,
  Button,
  EmptyState,
  ErrorState,
  Input,
  Sidebar,
  Skeleton,
} from "./ui";
import { CoursePage, EmployeeHome, ExamPage, LessonPage } from "./learning";
import { Team, Profile } from "./mentor";
import { Knowledge, DocumentPage } from "./knowledge";
import "./styles.css";
import "./app.css";

function Login() {
  const [login, setLogin] = useState(""),
    [password, setPassword] = useState(""),
    [reveal, setReveal] = useState(false);
  const [submitted, setSubmitted] = useState(false);
  const signIn = useMutation({
    mutationFn: () =>
      post<Session>("/login", { login: login.trim(), password }),
    onSuccess: (session) => {
      client.removeQueries({
        predicate: (query) => query.queryKey[0] !== "/me",
      });
      client.setQueryData(["/me"], session);
    },
  });
  function demo(role: "employee" | "mentor") {
    setLogin(role);
    setPassword(role === "employee" ? "Employee-demo-26" : "Mentor-demo-26");
    setSubmitted(false);
    signIn.reset();
  }
  return (
    <main className="login">
      <section className="login-art">
        <Brand />
        <div className="login-copy">
          <h1>Обучение команды</h1>
          <p>
            Курсы, проверка знаний и рабочие инструкции для сотрудников склада.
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
          noValidate
          onSubmit={(event) => {
            event.preventDefault();
            setSubmitted(true);
            if (login.trim() && password && !signIn.isPending) signIn.mutate();
          }}
        >
          <div>
            <h2>Вход в кабинет</h2>
            <p className="text-muted mt-2">Введите данные учебной записи</p>
          </div>
          <Input
            label="Логин"
            autoComplete="username"
            required
            value={login}
            placeholder="Введите логин"
            onChange={(e) => setLogin(e.target.value)}
            error={submitted && !login.trim() ? "Введите логин" : undefined}
          />
          <div className="password">
            <Input
              type={reveal ? "text" : "password"}
              label="Пароль"
              autoComplete="current-password"
              required
              placeholder="Введите пароль"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              error={submitted && !password ? "Введите пароль" : undefined}
            />
            <Button
              variant="quiet"
              aria-label={reveal ? "Скрыть пароль" : "Показать пароль"}
              onClick={() => setReveal(!reveal)}
            >
              {reveal ? <EyeOff size={18} /> : <Eye size={18} />}
            </Button>
          </div>
          {signIn.error && <Alert>{signIn.error.message}</Alert>}
          <Button type="submit" loading={signIn.isPending}>
            Войти
          </Button>
          {import.meta.env.DEV && (
            <div className="demo">
              <p>Заполнить для демонстрации</p>
              <div className="flex gap-2">
                <Button variant="secondary" onClick={() => demo("mentor")}>
                  Наставник
                </Button>
                <Button variant="secondary" onClick={() => demo("employee")}>
                  Сотрудник
                </Button>
              </div>
            </div>
          )}
        </form>
      </div>
    </main>
  );
}

function Workspace({ user }: { user: User }) {
  const mentor = user.role === "mentor",
    navigate = useNavigate();
  const { pathname } = useLocation();
  useEffect(() => {
    window.scrollTo(0, 0);
  }, [pathname]);
  const logout = useMutation({
    mutationFn: () => post("/logout"),
    onSuccess: async () => {
      await client.cancelQueries();
      client.removeQueries({
        predicate: (query) => query.queryKey[0] !== "/me",
      });
      client.setQueryData<Session>(["/me"], { user: null, csrf: "" });
      navigate("/", { replace: true });
      await client.invalidateQueries({ queryKey: ["/me"] });
    },
  });
  return (
    <div className="shell">
      <Sidebar
        name={user.name}
        role={mentor ? "Наставник" : "Сотрудник"}
        logout={() => {
          if (!logout.isPending) logout.mutate();
        }}
        items={[
          {
            label: mentor ? "Команда" : "Моё обучение",
            to: "/",
            icon: mentor ? <Users size={19} /> : <BookOpen size={19} />,
          },
          {
            label: "База знаний",
            to: "/knowledge",
            icon: <LibraryBig size={19} />,
          },
        ]}
      />
      <main className="workspace">
        {logout.error && <Alert>{logout.error.message}</Alert>}
        <Routes>
          <Route
            index
            element={mentor ? <Team /> : <EmployeeHome user={user} />}
          />
          {mentor ? (
            <Route path="employees/:employeeId" element={<Profile />} />
          ) : (
            <>
              <Route path="courses/:courseId" element={<CoursePage />} />
              <Route
                path="courses/:courseId/modules/:number"
                element={<LessonPage key={pathname} />}
              />
              <Route
                path="courses/:courseId/modules/:number/quiz"
                element={<LessonPage quiz key={pathname} />}
              />
              <Route
                path="courses/:courseId/final"
                element={<ExamPage key={pathname} />}
              />
            </>
          )}
          <Route path="knowledge" element={<Knowledge mentor={mentor} />} />
          <Route
            path="knowledge/:documentId"
            element={<DocumentPage mentor={mentor} />}
          />
          <Route
            path="*"
            element={
              <EmptyState title="Страница недоступна">
                <Link className="link" to="/">
                  На главную
                </Link>
              </EmptyState>
            }
          />
        </Routes>
      </main>
    </div>
  );
}
function App() {
  const session = useResource<Session>("/me");
  if (session.isPending) return <Skeleton />;
  if (session.error)
    return <ErrorState error={session.error} retry={session.refetch} />;
  if (!session.data.user) return session.data.csrf ? <Login /> : <Skeleton />;
  return <Workspace key={session.data.user.id} user={session.data.user} />;
}
createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <QueryClientProvider client={client}>
      <BrowserRouter basename="/app">
        <App />
      </BrowserRouter>
    </QueryClientProvider>
  </StrictMode>,
);
