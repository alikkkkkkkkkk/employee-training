import { StrictMode, useEffect } from "react";
import { createRoot } from "react-dom/client";
import { QueryClientProvider, useMutation } from "@tanstack/react-query";
import {
  BrowserRouter,
  Link,
  Route,
  Routes,
  useLocation,
} from "react-router-dom";
import { BookOpen, LibraryBig, Users } from "lucide-react";
import {
  client,
  post,
  useResource,
  type Session,
  type User,
  type WorkspaceSession,
  restart,
} from "./api";
import { Alert, EmptyState, ErrorState, Sidebar, Skeleton } from "./ui";
import { CoursePage, EmployeeHome, ExamPage, LessonPage } from "./learning";
import { Team, Profile } from "./mentor";
import { Knowledge, DocumentPage } from "./knowledge";
import "./styles.css";
import "./app.css";

import { ErrorBoundary } from "./ErrorBoundary";
import { Access } from "./people";
import { Company } from "./workspace";

function Workspace({ user }: { user: User }) {
  const mentor = user.role === "mentor";
  const { pathname } = useLocation();
  useEffect(() => {
    window.scrollTo(0, 0);
  }, [pathname]);
  const logout = useMutation({
    mutationFn: () => post("/logout"),
    onSuccess: () => restart(),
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
  useEffect(() => {
    function sessionChanged(event: StorageEvent) {
      if (event.key === "potok-session") {
        client.clear();
        location.replace("/app/?session=" + event.newValue);
      }
    }
    function pageShown(event: PageTransitionEvent) {
      if (event.persisted) location.reload();
    }
    window.addEventListener("storage", sessionChanged);
    window.addEventListener("pageshow", pageShown);
    return () => {
      window.removeEventListener("storage", sessionChanged);
      window.removeEventListener("pageshow", pageShown);
    };
  }, []);
  const session = useResource<Session>("/me");
  if (session.isPending) return <Skeleton />;
  if (session.error)
    return <ErrorState error={session.error} retry={session.refetch} />;
  if (!session.data.user) return session.data.csrf ? <Access /> : <Skeleton />;
  if ("organizations" in session.data)
    return <Company session={session.data as WorkspaceSession} />;
  return <Workspace key={session.data.user.id} user={session.data.user} />;
}
createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <ErrorBoundary>
      <QueryClientProvider client={client}>
        <BrowserRouter basename="/app">
          <App />
        </BrowserRouter>
      </QueryClientProvider>
    </ErrorBoundary>
  </StrictMode>,
);
