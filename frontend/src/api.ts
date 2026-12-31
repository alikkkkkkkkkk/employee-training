import { QueryClient, useQuery } from "@tanstack/react-query";

export interface User {
  id: number;
  name: string;
  login: string;
  role: "mentor" | "employee" | "admin" | "owner" | "";
}
export interface Session {
  user: User | null;
  csrf: string;
}
export interface Progress {
  passed: number;
  total: number;
  completed: boolean;
  attempts: number[];
  first: number | null;
  best: number | null;
  remaining: number;
  finalOpen: boolean;
}
export interface CourseModule {
  number: number;
  title: string;
  open: boolean;
  read: boolean;
  passed: boolean;
  score: number | null;
}
export interface Course {
  id: number;
  title: string;
  description: string;
  modules: CourseModule[];
  progress: Progress | null;
}
export interface Question {
  text: string;
  options: string[];
}
export interface Lesson extends CourseModule {
  material: string[];
  questions: Question[];
}
export interface Exam {
  progress: Progress;
  submission: string;
  questions: Question[];
}
export interface Result {
  passed: boolean;
  score: number;
}
export interface Employee extends User {
  courses: Course[];
}
export interface Stats {
  employees: number;
  assignments: number;
  averageProgress: number;
  completed: number;
  averageScore: number | null;
}
export interface DocumentInfo {
  id: number;
  name: string;
  size: number;
  createdAt: string;
  chunks: number;
}
export interface Fragment {
  documentId: number;
  name: string;
  source: string;
  text: string;
}

export const client = new QueryClient({
  defaultOptions: {
    queries: { retry: false, refetchOnWindowFocus: false, staleTime: 0 },
  },
});

async function request<T>(
  path: string,
  method: string,
  body?: unknown,
  signal?: AbortSignal,
): Promise<T> {
  const headers: Record<string, string> = {};
  if (method !== "GET") {
    const session = client.getQueryData<Session>(["/me"]);
    if (!session) throw new Error("Сессия истекла. Обновите страницу.");
    headers["X-CSRF-Token"] = session.csrf;
  }
  const multipart = body instanceof FormData;
  if (body !== undefined && !multipart)
    headers["Content-Type"] = "application/json";
  const response = await fetch("/api/v1" + path, {
    method,
    headers,
    body: multipart ? body : JSON.stringify(body),
    signal,
    credentials: "same-origin",
  }).catch((error) => {
    if (signal?.aborted) throw error;
    throw new Error(
      "Нет связи с сервером. Проверьте подключение и повторите попытку.",
    );
  });
  if (!response.ok) {
    if (response.status === 401 && path !== "/login" && path !== "/me") {
      client.clear();
      window.location.replace(import.meta.env.BASE_URL);
    }
    const data = await response.json().catch(() => null);
    throw new Error(
      data?.error?.message || "Запрос не выполнен. Попробуйте ещё раз.",
    );
  }
  if (response.status === 204) return undefined as T;
  return response.json();
}
export function useResource<T>(path: string, enabled = true) {
  return useQuery({
    queryKey: [path],
    enabled,
    queryFn: ({ signal }) => request<T>(path, "GET", undefined, signal),
    staleTime: path === "/me" ? Infinity : 0,
  });
}
export function post<T = void>(path: string, body?: unknown) {
  return request<T>(path, "POST", body);
}
export function removeDocument(id: number) {
  return request<void>("/documents/" + id, "DELETE");
}

export function invalidate(...prefixes: string[]) {
  return client.invalidateQueries({
    predicate: (query) =>
      prefixes.some((prefix) => String(query.queryKey[0]).startsWith(prefix)),
  });
}

export interface WorkspaceSession extends Session {
  user: User;
  org: number;
  organizations: {
    id: number;
    name: string;
    role: string;
    description: string;
    logo: string;
  }[];
}

export function restart(path = "/app/") {
  client.clear();
  history.replaceState(null, "", path);
  try {
    localStorage.setItem("potok-session", Date.now().toString());
  } finally {
    location.reload();
  }
}
