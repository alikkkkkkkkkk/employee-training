import { useEffect, useState } from "react";
import { useMutation } from "@tanstack/react-query";
import {
  Link,
  useNavigate,
  useParams,
  useSearchParams,
} from "react-router-dom";
import { Archive, BookOpen, Copy, Plus } from "lucide-react";
import {
  client,
  invalidate,
  post,
  useResource,
  type DocumentInfo,
} from "./api";
import {
  Badge,
  Button,
  CourseCard,
  EmptyState,
  ErrorState,
  Input,
  Modal,
  PageHeader,
  Select,
  Skeleton,
  Toast,
  Alert,
} from "./ui";
import { CourseEditor, Preview, newDraft } from "./studio-editor";
import type { StudioCourse } from "./studio-contract";

const labels = {
  draft: "Черновик",
  published: "Опубликован",
  archived: "В архиве",
};
const path = "/studio/courses";

function useGuard(dirty: boolean) {
  useEffect(() => {
    if (!dirty) return;
    function unload(e: BeforeUnloadEvent) {
      // A completed session or workspace switch must never keep the old UI open.
      if (!client.getQueryData(["/me"])) return;
      e.preventDefault();
      e.returnValue = true;
    }
    function click(e: MouseEvent) {
      if (
        e.target instanceof Element &&
        e.target.closest("a[href]") &&
        !e.ctrlKey &&
        !e.metaKey &&
        !confirm("Изменения ещё не сохранены. Покинуть страницу?")
      ) {
        e.preventDefault();
        e.stopPropagation();
      }
    }
    const protectSession = (event: Event) => {
      if (!confirm("Черновик ещё не сохранён. Покинуть организацию?"))
        event.preventDefault();
    };
    window.addEventListener("workspace-leave", protectSession);
    window.addEventListener("beforeunload", unload);
    document.addEventListener("click", click, true);
    return () => {
      window.removeEventListener("workspace-leave", protectSession);
      window.removeEventListener("beforeunload", unload);
      document.removeEventListener("click", click, true);
    };
  }, [dirty]);
}

function Editor({ initial }: { initial?: StudioCourse }) {
  const navigate = useNavigate();
  const documents = useResource<DocumentInfo[]>("/documents");
  const [draft, setDraft] = useState(() => initial?.draft ?? newDraft());
  const [saved, setSaved] = useState(() => ({
    id: initial?.id ?? 0,
    revision: initial?.revision ?? 0,
    draft,
  }));
  const [preview, setPreview] = useState(false);
  const [confirming, setConfirming] = useState(false);
  const dirty = saved.draft !== draft;
  useGuard(dirty);
  const save = useMutation({
    mutationFn: async (publish: boolean) => {
      let course = saved;
      if (dirty || !saved.id) {
        const updated = await post<StudioCourse>(path, { ...saved, draft });
        course = updated;
        if (!client.getQueryData(["/me"])) return;
        // The first save gives the draft a reloadable URL without remounting
        // the lesson editor or moving the cursor in a long text.
        client.setQueryData<StudioCourse[]>([path], (list = []) => [
          updated,
          ...list.filter((item) => item.id !== updated.id),
        ]);
        if (!saved.id && !publish)
          navigate("?draft=" + updated.id, { replace: true });
        setSaved({ id: course.id, revision: course.revision, draft });
      }
      if (publish)
        await post(path + "/" + course.id + "/publish", {
          revision: course.revision,
        });
    },
    onSuccess: async (_, publish) => {
      if (publish) {
        await invalidate("/studio", "/events");
        navigate("/studio", { replace: true });
      }
    },
    onSettled: (_, __, publish) => {
      if (publish) setConfirming(false);
    },
  });
  // Only one save may be in flight. If the editor changes during a save, the
  // next render schedules the newer draft with the returned revision.
  const { mutate, isPending, isError } = save;
  useEffect(() => {
    if (!dirty || isPending || isError || confirming) return;
    const timer = setTimeout(() => mutate(false), 1400);
    return () => clearTimeout(timer);
  }, [dirty, isPending, isError, confirming, mutate, draft]);
  const version = (initial?.version ?? 0) + 1;
  return (
    <>
      <Link className="crumb" to="/studio">
        ← Курсы
      </Link>
      <PageHeader
        title={
          preview ? "Предпросмотр" : initial ? "Редактор курса" : "Новый курс"
        }
        subtitle={
          <span role="status">
            Версия {version} ·{" "}
            {isPending
              ? "Сохранение…"
              : isError && dirty
                ? "Ошибка сохранения"
                : dirty
                  ? "Есть изменения"
                  : saved.id
                    ? "Черновик сохранён"
                    : "Черновик"}
          </span>
        }
        action={
          <div className="flex flex-wrap gap-2">
            <Button variant="secondary" onClick={() => setPreview(!preview)}>
              {preview ? "К редактору" : "Предпросмотр"}
            </Button>
            <Button
              variant="secondary"
              disabled={!dirty || isPending}
              onClick={() => mutate(false)}
            >
              Сохранить
            </Button>
            <Button disabled={isPending} onClick={() => setConfirming(true)}>
              Опубликовать
            </Button>
          </div>
        }
      />
      {save.error && (
        <div className="mb-4">
          <Alert>{save.error.message}</Alert>
        </div>
      )}
      {documents.error && <Alert>Не удалось загрузить список документов</Alert>}
      <div hidden={preview}>
        <CourseEditor
          documents={documents.data ?? []}
          value={draft}
          onChange={(next) => {
            if (save.isError) save.reset();
            setDraft(next);
          }}
        />
      </div>
      {preview && <Preview draft={draft} documents={documents.data ?? []} />}
      {confirming && (
        <Modal
          title={"Опубликовать версию " + version + "?"}
          onClose={() => {
            if (!isPending) setConfirming(false);
          }}
        >
          <p>
            Новые назначения получат эту версию. У сотрудников с прежними
            назначениями сохранятся материалы и результаты.
          </p>
          <Button
            className="mt-5"
            loading={isPending}
            onClick={() => mutate(true)}
          >
            Подтвердить публикацию
          </Button>
        </Modal>
      )}
    </>
  );
}

export function Catalog() {
  const { id } = useParams();
  const [params] = useSearchParams();
  const courseId = id === "new" ? params.get("draft") : id;
  const courses = useResource<StudioCourse[]>(path, id !== "new" || !!courseId);
  const [query, search] = useState("");
  const [status, filter] = useState("");
  const [notice, setNotice] = useState("");
  const [archive, setArchive] = useState<StudioCourse>();
  const action = useMutation({
    mutationFn: ({
      item,
      op,
    }: {
      item: StudioCourse;
      op: "duplicate" | "archive";
    }) =>
      post<StudioCourse>(path + "/" + item.id + "/" + op, {
        revision: item.revision,
      }),
    onSuccess: async (_, args) => {
      setArchive(undefined);
      setNotice(
        args.op === "duplicate"
          ? "Копия сохранена в черновиках"
          : "Курс в архиве",
      );
      search("");
      filter("");
      await invalidate("/studio", "/events");
    },
  });
  if (id === "new" && !courseId) return <Editor key="new" />;
  if (courses.isPending || (courses.isFetching && !courses.data))
    return <Skeleton />;
  if (courses.error)
    return <ErrorState error={courses.error} retry={courses.refetch} />;
  if (id) {
    const initial = courses.data.find(
      (c) => c.id === Number(courseId) && c.editable,
    );
    return initial ? (
      <Editor key={id} initial={initial} />
    ) : (
      <EmptyState title="Курс недоступен">
        <Link to="/studio" className="link">
          К каталогу
        </Link>
      </EmptyState>
    );
  }
  const list = courses.data.filter(
    (c) =>
      (!status || status === c.status) &&
      [c.draft.title, c.publishedTitle, c.draft.category, c.author]
        .join(" ")
        .toLowerCase()
        .includes(query.trim().toLowerCase()),
  );
  return (
    <>
      <PageHeader
        title="Курсы"
        subtitle="Материалы команды и черновики"
        action={
          <Link className="button primary" to="/studio/new">
            <Plus size={18} />
            Создать курс
          </Link>
        }
      />
      <div className="studio-fields mb-5">
        <Input
          label="Поиск"
          type="search"
          value={query}
          placeholder="Название, категория или автор"
          onChange={(e) => search(e.target.value)}
        />
        <Select
          label="Статус"
          value={status}
          onChange={(e) => filter(e.target.value)}
        >
          <option value="">Все курсы</option>
          {Object.entries(labels).map(([v, label]) => (
            <option key={v} value={v}>
              {label}
            </option>
          ))}
        </Select>
      </div>
      {action.error && !archive && <Alert>{action.error.message}</Alert>}
      {list.length ? (
        <div className="course-grid">
          {list.map((c) => (
            <CourseCard
              key={c.id}
              title={c.draft.title || "Без названия"}
              icon={<BookOpen color={c.draft.color} size={25} />}
              tone={c.id}
              status={
                <Badge tone={c.status === "published" ? "success" : "neutral"}>
                  {labels[c.status]}
                  {c.version ? " · v" + c.version : ""}
                </Badge>
              }
            >
              <small>
                {[
                  c.draft.category,
                  c.draft.duration ? c.draft.duration + " мин" : "",
                  c.author,
                ]
                  .filter(Boolean)
                  .join(" · ")}
              </small>
              {c.draft.description && (
                <p className="line-clamp-3 text-sm text-muted">
                  {c.draft.description}
                </p>
              )}
              {c.publishedTitle && c.publishedTitle !== c.draft.title && (
                <small>Опубликовано как «{c.publishedTitle}»</small>
              )}
              <div className="flex flex-wrap items-center gap-2 mt-auto">
                {c.editable && (
                  <Link className="button secondary" to={"/studio/" + c.id}>
                    Редактировать
                  </Link>
                )}
                {c.status === "published" && (
                  <Link
                    className="button primary"
                    to={"/assignments?course=" + c.id}
                  >
                    Назначить
                  </Link>
                )}
                {c.editable && (
                  <>
                    <Button
                      variant="quiet"
                      title="Дублировать"
                      aria-label="Дублировать"
                      disabled={action.isPending}
                      onClick={() =>
                        action.mutate({ item: c, op: "duplicate" })
                      }
                    >
                      <Copy size={17} />
                    </Button>
                    {c.status !== "archived" && (
                      <Button
                        variant="quiet"
                        title="В архив"
                        aria-label="В архив"
                        onClick={() => {
                          action.reset();
                          setArchive(c);
                        }}
                      >
                        <Archive size={17} />
                      </Button>
                    )}
                  </>
                )}
              </div>
            </CourseCard>
          ))}
        </div>
      ) : (
        <EmptyState
          title={courses.data.length ? "Ничего не найдено" : "Курсов пока нет"}
        >
          {courses.data.length
            ? "Измените запрос или фильтр."
            : "Создайте первый курс, добавьте материалы и итоговый экзамен."}
        </EmptyState>
      )}
      {notice && <Toast message={notice} onClose={() => setNotice("")} />}
      {archive && (
        <Modal
          title="Переместить курс в архив?"
          onClose={() => setArchive(undefined)}
        >
          <p>
            «{archive.draft.title}» станет недоступен для новых назначений.
            Учебная история сохранится.
          </p>
          {action.error && <Alert>{action.error.message}</Alert>}
          <Button
            variant="danger"
            className="mt-4"
            loading={action.isPending}
            onClick={() => action.mutate({ item: archive, op: "archive" })}
          >
            В архив
          </Button>
        </Modal>
      )}
    </>
  );
}
