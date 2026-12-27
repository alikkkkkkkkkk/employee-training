import { useRef, useState } from "react";
import {
  Link,
  useNavigate,
  useParams,
  useSearchParams,
} from "react-router-dom";
import { useMutation } from "@tanstack/react-query";
import { FileText, Search, Trash2, Upload } from "lucide-react";
import {
  invalidate,
  post,
  removeDocument,
  useResource,
  type DocumentInfo,
  type Fragment,
} from "./api";
import {
  Alert,
  Button,
  EmptyState,
  ErrorState,
  Input,
  Modal,
  PageHeader,
  Skeleton,
  Table,
  Tabs,
  Toast,
} from "./ui";

function metadata(d: DocumentInfo) {
  return (
    Math.max(1, Math.ceil(d.size / 1024)) +
    " КБ · " +
    new Date(d.createdAt).toLocaleDateString("ru-RU")
  );
}

function Sources({
  items,
  numbered = false,
}: {
  items: Fragment[];
  numbered?: boolean;
}) {
  if (!items.length)
    return (
      <EmptyState title="Совпадений нет">
        Попробуйте другие ключевые слова.
      </EmptyState>
    );
  return (
    <div className="grid gap-3">
      {items.map((f, i) => (
        <article className="panel excerpt" key={i}>
          <Link className="link" to={"/knowledge/" + f.documentId}>
            {numbered ? "[" + (i + 1) + "] " : ""}
            {f.name} · {f.source}
          </Link>
          <p>{f.text}</p>
        </article>
      ))}
    </div>
  );
}

export function Knowledge({ mentor }: { mentor: boolean }) {
  const [params, setParams] = useSearchParams();
  const query = params.get("q") ?? "";
  const [term, setTerm] = useState(query),
    [mode, setMode] = useState("search");
  const file = useRef<HTMLInputElement>(null);
  const docs = useResource<DocumentInfo[]>("/documents");
  const assistant = useResource<{ enabled: boolean }>("/assistant");
  const search = useResource<Fragment[]>(
    "/search?q=" + encodeURIComponent(query),
    !!query,
  );
  const answer = useMutation({
    mutationFn: (question: string) =>
      post<{ answer: string; sources: Fragment[] }>("/assistant", { question }),
  });
  const [notice, setNotice] = useState("");
  const upload = useMutation({
    mutationFn: async (value: File) => {
      if (!/\.(pdf|txt)$/i.test(value.name))
        throw new Error("Выберите PDF или TXT.");
      if (value.size > 10 * 1024 * 1024)
        throw new Error("Максимальный размер файла — 10 МБ.");
      const body = new FormData();
      body.append("file", value);
      return post<DocumentInfo>("/documents", body);
    },
    onSuccess: async () => {
      setParams({});
      setTerm("");
      answer.reset();
      await invalidate("/documents", "/search");
      setNotice("Документ добавлен в базу знаний");
    },
  });
  const ask = assistant.data?.enabled && mode === "assistant";
  return (
    <>
      <PageHeader
        title="База знаний"
        subtitle="Рабочие инструкции и регламенты"
        action={
          mentor && (
            <>
              <input
                ref={file}
                type="file"
                accept=".txt,.pdf"
                aria-label="Выберите документ"
                hidden
                onChange={(event) => {
                  const item = event.target.files?.[0];
                  if (item) upload.mutate(item);
                  event.target.value = "";
                }}
              />
              <Button
                loading={upload.isPending}
                onClick={() => file.current?.click()}
              >
                <Upload size={17} />
                Загрузить документ
              </Button>
            </>
          )
        }
      />
      <div className="grid gap-5">
        {upload.error && <Alert>{upload.error.message}</Alert>}
        {assistant.data?.enabled && (
          <Tabs
            label="Режим поиска"
            selected={mode}
            onChange={(value) => {
              setMode(value);
              answer.reset();
              setParams({});
            }}
            items={[
              { id: "search", label: "Поиск" },
              { id: "assistant", label: "Вопрос по документам" },
            ]}
          />
        )}
        <form
          className="lookup"
          onSubmit={(event) => {
            event.preventDefault();
            if (!term.trim()) return;
            if (ask) answer.mutate(term.trim());
            else setParams({ q: term.trim() });
          }}
        >
          <Input
            type="search"
            label={ask ? "Вопрос" : "Поиск"}
            placeholder={ask ? "Задайте вопрос" : "Поиск по документам"}
            maxLength={150}
            value={term}
            onChange={(e) => setTerm(e.target.value)}
          />
          <Button
            type="submit"
            disabled={!term.trim()}
            loading={answer.isPending}
          >
            <Search size={17} />
            {ask ? "Спросить" : "Найти"}
          </Button>
        </form>
        {ask && answer.error && <Alert>{answer.error.message}</Alert>}
        {ask && answer.data && (
          <>
            <section className="panel excerpt">
              <h2>Ответ по документам</h2>
              <p>{answer.data.answer}</p>
            </section>
            <h2>Источники</h2>
            <Sources items={answer.data.sources} numbered />
          </>
        )}
        {!ask && query ? (
          <>
            <div className="spread">
              <h2>Результаты поиска «{query}»</h2>
              <Button
                variant="secondary"
                onClick={() => {
                  setTerm("");
                  setParams({});
                }}
              >
                Все документы
              </Button>
            </div>
            {search.error ? (
              <ErrorState error={search.error} retry={search.refetch} />
            ) : search.data ? (
              <Sources items={search.data} />
            ) : (
              <Skeleton />
            )}
          </>
        ) : (
          <section className="panel team-list">
            <div className="spread toolbar">
              <h2>Документы</h2>
              {mentor && (
                <small>PDF или TXT в кодировке UTF-8 · до 10 МБ</small>
              )}
            </div>
            {docs.error ? (
              <ErrorState error={docs.error} retry={docs.refetch} />
            ) : !docs.data ? (
              <Skeleton />
            ) : !docs.data.length ? (
              <EmptyState title="Документов пока нет">
                {mentor
                  ? "Загрузите файл с текстовым слоем."
                  : "Здесь появятся инструкции от наставника."}
              </EmptyState>
            ) : (
              <Table
                columns={["Название", "Размер и дата", "Фрагменты"]}
                caption="Документы базы знаний"
              >
                {docs.data.map((d) => (
                  <tr key={d.id}>
                    <td>
                      <Link className="person link" to={"/knowledge/" + d.id}>
                        <FileText size={18} />
                        {d.name}
                      </Link>
                    </td>
                    <td data-label="Размер и дата">{metadata(d)}</td>
                    <td data-label="Фрагменты">{d.chunks}</td>
                  </tr>
                ))}
              </Table>
            )}
          </section>
        )}
      </div>
      {notice && <Toast message={notice} onClose={() => setNotice("")} />}
    </>
  );
}

export function DocumentPage({ mentor }: { mentor: boolean }) {
  const { documentId } = useParams(),
    navigate = useNavigate();
  const doc = useResource<DocumentInfo & { fragments: Fragment[] }>(
    "/documents/" + documentId,
  );
  const [confirm, setConfirm] = useState(false);
  const deletion = useMutation({
    mutationFn: () => removeDocument(Number(documentId)),
    onSuccess: () => {
      navigate("/knowledge", { replace: true });
      void invalidate("/documents", "/search");
    },
  });
  if (doc.error) return <ErrorState error={doc.error} retry={doc.refetch} />;
  if (!doc.data) return <Skeleton />;
  return (
    <div className="reading">
      <Link to="/knowledge" className="crumb">
        База знаний
      </Link>
      <PageHeader
        title={doc.data.name}
        subtitle={metadata(doc.data)}
        action={
          mentor && (
            <Button variant="secondary" onClick={() => setConfirm(true)}>
              <Trash2 size={17} />
              Удалить
            </Button>
          )
        }
      />
      <div className="grid gap-4">
        {doc.data.fragments.map((f, i) => (
          <article key={i} className="panel excerpt">
            <strong>{f.source}</strong>
            <p>{f.text}</p>
          </article>
        ))}
      </div>
      {confirm && (
        <Modal title="Удалить документ?" onClose={() => setConfirm(false)}>
          <p>
            Файл «{doc.data.name}» и его фрагменты будут удалены у всех
            сотрудников.
          </p>
          {deletion.error && <Alert>{deletion.error.message}</Alert>}
          <div className="flex justify-end gap-3 mt-4">
            <Button variant="secondary" onClick={() => setConfirm(false)}>
              Отмена
            </Button>
            <Button
              variant="danger"
              loading={deletion.isPending}
              onClick={() => deletion.mutate()}
            >
              Удалить документ
            </Button>
          </div>
        </Modal>
      )}
    </div>
  );
}
