import { useState } from "react";
import { Link } from "react-router-dom";
import {
  ArrowDown,
  ArrowUp,
  BookOpen,
  CircleHelp,
  FileText,
  GraduationCap,
  Plus,
  Settings,
  Trash2,
} from "lucide-react";
import type { DocumentInfo } from "./api";
import { Alert, Button, Checkbox, Input, Select } from "./ui";
import { Markdown, MarkdownEditor } from "./studio-markdown";
import type {
  StudioDraft,
  StudioQuestion,
  StudioQuiz,
  StudioLesson,
} from "./studio-contract";

export const newQuiz = (): StudioQuiz => ({
  threshold: 80,
  attempts: 3,
  retry: true,
  shuffleQuestions: false,
  shuffleOptions: false,
  showExplanations: true,
  questions: [],
});
export const newDraft = (): StudioDraft => ({
  title: "",
  description: "",
  category: "",
  duration: 30,
  color: "#374ed9",
  modules: [],
  exam: newQuiz(),
});
export const newQuestion = (): StudioQuestion => ({
  type: "single",
  text: "",
  options: ["", ""],
  correct: [],
  explanation: "",
  points: 1,
});
function toggle(set: number[], id: number) {
  return set.includes(id) ? set.filter((x) => x !== id) : [...set, id];
}

type Control<T> = { value: T; onChange: (value: T) => void };

function NumberInput({
  label,
  max,
  ...props
}: Control<number> & { label: string; max: number }) {
  return (
    <Input
      label={label}
      type="number"
      min={1}
      max={max}
      value={props.value || ""}
      onChange={(e) => props.onChange(Number(e.target.value))}
    />
  );
}

export function LessonEditor({
  value,
  onChange,
  documents,
}: { documents: DocumentInfo[] } & Control<StudioLesson>) {
  const [preview, setPreview] = useState(false);
  return (
    <div className="grid gap-4">
      <Input
        label="Название урока"
        value={value.title}
        onChange={(e) => onChange({ ...value, title: e.target.value })}
      />
      <div className="spread">
        <strong>Материал</strong>
        <Button variant="secondary" onClick={() => setPreview(!preview)}>
          {preview ? "Редактировать текст" : "Посмотреть урок"}
        </Button>
      </div>
      {preview ? (
        <Markdown text={value.content} />
      ) : (
        <MarkdownEditor
          value={value.content}
          onChange={(content) => onChange({ ...value, content })}
        />
      )}
      <details>
        <summary>Документы из базы знаний · {value.documents.length}</summary>
        <div className="grid gap-2 mt-3">
          {!documents.length && <p>Нет доступных документов</p>}
          {documents.map((doc) => (
            <Checkbox
              key={doc.id}
              checked={value.documents.includes(doc.id)}
              label={doc.name}
              onChange={() =>
                onChange({
                  ...value,
                  documents: toggle(value.documents, doc.id),
                })
              }
            />
          ))}
          {value.documents
            .filter((id) => !documents.some((d) => d.id === id))
            .map((id) => (
              <Button
                key={id}
                variant="secondary"
                onClick={() =>
                  onChange({ ...value, documents: toggle(value.documents, id) })
                }
              >
                Открепить недоступный документ № {id}
              </Button>
            ))}
        </div>
      </details>
    </div>
  );
}

export function QuestionEditor({
  value: q,
  onChange,
}: Control<StudioQuestion>) {
  const multiple = q.type === "multiple",
    boolean = q.type === "boolean";
  function patch(fields: Partial<StudioQuestion>) {
    onChange({ ...q, ...fields });
  }
  return (
    <div className="grid gap-4">
      <div className="studio-fields">
        <Select
          label="Тип вопроса"
          value={q.type}
          onChange={(e) => {
            const type = e.target.value as StudioQuestion["type"];
            if (
              type === "boolean" &&
              q.options.some(Boolean) &&
              !confirm("Заменить варианты ответов на «Верно» и «Неверно»?")
            )
              return;
            patch({
              type,
              correct: [],
              options: type === "boolean" ? ["Верно", "Неверно"] : q.options,
            });
          }}
        >
          <option value="single">Один ответ</option>
          <option value="multiple">Несколько ответов</option>
          <option value="boolean">Верно или неверно</option>
        </Select>
        <NumberInput
          label="Баллы"
          max={100}
          value={q.points}
          onChange={(points) => patch({ points })}
        />
      </div>
      <Input
        label="Текст вопроса"
        value={q.text}
        onChange={(e) => patch({ text: e.target.value })}
      />
      <fieldset className="grid gap-2">
        <legend className="text-sm mb-2">
          {multiple ? "Отметьте все верные ответы" : "Отметьте верный ответ"}
        </legend>
        {q.options.map((option, i) => (
          <div className="studio-option" key={i}>
            <input
              type={multiple ? "checkbox" : "radio"}
              aria-label={"Верный вариант " + (i + 1)}
              checked={q.correct.includes(i)}
              onChange={() =>
                patch({ correct: multiple ? toggle(q.correct, i) : [i] })
              }
            />
            <input
              className="control"
              disabled={boolean}
              value={option}
              placeholder={"Вариант " + (i + 1)}
              aria-label={"Вариант " + (i + 1)}
              onChange={(e) =>
                patch({
                  options: q.options.map((val, j) =>
                    i === j ? e.target.value : val,
                  ),
                })
              }
            />
            {!boolean && q.options.length > 2 && (
              <Button
                variant="quiet"
                aria-label={"Удалить вариант " + (i + 1)}
                onClick={() =>
                  patch({
                    options: q.options.filter((_, j) => i !== j),
                    correct: q.correct
                      .filter((j) => i !== j)
                      .map((j) => (j > i ? j - 1 : j)),
                  })
                }
              >
                <Trash2 size={16} />
              </Button>
            )}
          </div>
        ))}
        {!boolean && q.options.length < 10 && (
          <button
            className="link text-sm justify-self-start"
            onClick={() => patch({ options: [...q.options, ""] })}
          >
            + Добавить вариант
          </button>
        )}
      </fieldset>
      <Input
        label="Пояснение после проверки"
        value={q.explanation}
        onChange={(e) => patch({ explanation: e.target.value })}
      />
    </div>
  );
}

function Order({
  index,
  count,
  move,
  remove,
}: {
  index: number;
  count: number;
  move: (to: number) => void;
  remove: () => void;
}) {
  return (
    <div className="flex items-center gap-1">
      <Button
        aria-label="Выше"
        variant="quiet"
        disabled={index === 0}
        onClick={() => move(index - 1)}
      >
        <ArrowUp size={17} />
      </Button>
      <Button
        aria-label="Ниже"
        variant="quiet"
        disabled={index === count - 1}
        onClick={() => move(index + 1)}
      >
        <ArrowDown size={17} />
      </Button>
      <Button
        aria-label="Удалить"
        variant="quiet"
        onClick={() => {
          if (confirm("Удалить выбранный элемент вместе с содержимым?"))
            remove();
        }}
      >
        <Trash2 size={17} />
      </Button>
    </div>
  );
}

function reorder<T>(list: T[], i: number, to: number) {
  const item = list.splice(i, 1)[0];
  list.splice(to, 0, item);
}

function TestEditor({ value: q, onChange }: Control<StudioQuiz>) {
  function patch(fields: Partial<StudioQuiz>) {
    onChange({ ...q, ...fields });
  }
  return (
    <div className="grid gap-5">
      <div className="studio-fields">
        <NumberInput
          label="Проходной процент"
          max={100}
          value={q.threshold}
          onChange={(threshold) => patch({ threshold })}
        />
        {q.retry && (
          <NumberInput
            label="Число попыток"
            max={50}
            value={q.attempts}
            onChange={(attempts) => patch({ attempts })}
          />
        )}
      </div>
      <div className="grid gap-2 text-sm">
        {(
          [
            ["retry", "Разрешить повторные попытки"],
            ["shuffleQuestions", "Перемешивать вопросы"],
            ["shuffleOptions", "Перемешивать ответы"],
            ["showExplanations", "Показывать пояснения"],
          ] as const
        ).map(([field, label]) => (
          <Checkbox
            key={field}
            label={label}
            checked={q[field]}
            onChange={() => patch({ [field]: !q[field] })}
          />
        ))}
      </div>
      {q.questions.map((question, i) => (
        <section className="studio-question" key={i}>
          <div className="spread mb-3">
            <strong>Вопрос {i + 1}</strong>
            <Order
              index={i}
              count={q.questions.length}
              move={(to) => {
                const questions = q.questions.slice();
                reorder(questions, i, to);
                patch({ questions });
              }}
              remove={() =>
                patch({ questions: q.questions.filter((_, j) => i !== j) })
              }
            />
          </div>
          <QuestionEditor
            value={question}
            onChange={(v) =>
              patch({ questions: q.questions.map((x, j) => (i === j ? v : x)) })
            }
          />
        </section>
      ))}
      <Button
        variant="secondary"
        onClick={() => patch({ questions: [...q.questions, newQuestion()] })}
      >
        <Plus size={16} />
        Добавить вопрос
      </Button>
    </div>
  );
}

type Selection = {
  section: "settings" | "module" | "lesson" | "quiz" | "exam";
  module: number;
  lesson: number;
};
const settings: Selection = { section: "settings", module: -1, lesson: -1 };
export function CourseEditor({
  value,
  onChange,
  documents,
}: Control<StudioDraft> & { documents: DocumentInfo[] }) {
  const [selected, select] = useState(settings);
  const { section, module: i, lesson: j } = selected;
  const mod = value.modules[i];
  function update(action: (d: StudioDraft) => void) {
    const draft = structuredClone(value);
    action(draft);
    onChange(draft);
  }
  function pick(section: Selection["section"], module = -1, lesson = -1) {
    select({ section, module, lesson });
  }
  function addLesson() {
    update((d) =>
      d.modules[i].lessons.push({ title: "", content: "", documents: [] }),
    );
    pick("lesson", i, mod.lessons.length);
  }
  return (
    <div className="studio-grid">
      <nav className="panel studio-tree" aria-label="Структура курса">
        <button
          aria-pressed={section === "settings"}
          onClick={() => select(settings)}
        >
          <Settings size={17} />О курсе
        </button>
        {value.modules.map((m, k) => (
          <div key={k}>
            <button
              aria-pressed={section === "module" && k === i}
              onClick={() => pick("module", k)}
            >
              <BookOpen size={17} />
              {k + 1}. {m.title || "Новый модуль"}
            </button>
            <div className="ml-3 border-l border-line pl-1">
              {m.lessons.map((l, n) => (
                <button
                  key={n}
                  aria-pressed={k === i && j === n}
                  onClick={() => pick("lesson", k, n)}
                >
                  <FileText size={16} />
                  {l.title || "Новый урок"}
                </button>
              ))}
              <button
                aria-pressed={k === i && section === "quiz"}
                onClick={() => pick("quiz", k)}
              >
                <CircleHelp size={16} />
                Тест модуля · {m.quiz.questions.length}
              </button>
            </div>
          </div>
        ))}
        <Button
          variant="secondary"
          onClick={() => {
            update((d) =>
              d.modules.push({ title: "", lessons: [], quiz: newQuiz() }),
            );
            pick("module", value.modules.length);
          }}
        >
          <Plus size={16} />
          Добавить модуль
        </Button>
        <button aria-pressed={section === "exam"} onClick={() => pick("exam")}>
          <GraduationCap size={18} />
          Итоговый экзамен
        </button>
      </nav>
      <section className="panel grid gap-5">
        <div className="spread">
          <h2>
            {
              {
                settings: "О курсе",
                exam: "Итоговый экзамен",
                module: "Модуль " + (i + 1),
                lesson: "Урок " + (i + 1) + "." + (j + 1),
                quiz: "Тест модуля " + (i + 1),
              }[section]
            }
          </h2>
          {section === "module" && (
            <Order
              index={i}
              count={value.modules.length}
              move={(to) => {
                update((d) => reorder(d.modules, i, to));
                pick("module", to);
              }}
              remove={() => {
                update((d) => d.modules.splice(i, 1));
                select(settings);
              }}
            />
          )}
          {section === "lesson" && (
            <Order
              index={j}
              count={mod.lessons.length}
              move={(to) => {
                update((d) => reorder(d.modules[i].lessons, j, to));
                pick("lesson", i, to);
              }}
              remove={() => {
                update((d) => d.modules[i].lessons.splice(j, 1));
                pick("module", i);
              }}
            />
          )}
        </div>
        {section === "settings" && (
          <>
            <Input
              label="Название курса"
              value={value.title}
              onChange={(e) => onChange({ ...value, title: e.target.value })}
            />
            <label className="field">
              Описание
              <textarea
                className="control"
                rows={4}
                value={value.description}
                onChange={(e) =>
                  onChange({ ...value, description: e.target.value })
                }
              />
            </label>
            <div className="studio-fields">
              <Input
                label="Категория"
                placeholder="Например, адаптация"
                value={value.category}
                onChange={(e) =>
                  onChange({ ...value, category: e.target.value })
                }
              />
              <NumberInput
                label="Длительность, мин"
                max={100000}
                value={value.duration}
                onChange={(duration) => onChange({ ...value, duration })}
              />
              <Input
                label="Цвет курса"
                type="color"
                value={value.color}
                onChange={(e) => onChange({ ...value, color: e.target.value })}
              />
            </div>
            <small>
              Для публикации добавьте хотя бы один модуль с уроком и вопрос
              итогового экзамена.
            </small>
          </>
        )}
        {section === "module" && (
          <>
            <Input
              label="Название модуля"
              value={mod.title}
              onChange={(e) =>
                update((d) => (d.modules[i].title = e.target.value))
              }
            />
            {mod.lessons.map((l, n) => (
              <button
                key={n}
                className="link text-left"
                onClick={() => pick("lesson", i, n)}
              >
                {n + 1}. {l.title || "Новый урок"}
              </button>
            ))}
            <div className="flex gap-2 flex-wrap">
              <Button variant="secondary" onClick={addLesson}>
                <Plus size={16} />
                Добавить урок
              </Button>
              <Button variant="secondary" onClick={() => pick("quiz", i)}>
                Настроить тест
              </Button>
            </div>
          </>
        )}
        {section === "lesson" && (
          <>
            {value.modules.length > 1 && (
              <Select
                label="Модуль урока"
                value={i}
                onChange={(e) => {
                  const to = Number(e.target.value);
                  update((d) =>
                    d.modules[to].lessons.push(
                      d.modules[i].lessons.splice(j, 1)[0],
                    ),
                  );
                  pick("lesson", to, value.modules[to].lessons.length);
                }}
              >
                {value.modules.map((m, k) => (
                  <option key={k} value={k}>
                    {k + 1}. {m.title}
                  </option>
                ))}
              </Select>
            )}
            <LessonEditor
              key={i + "-" + j}
              value={mod.lessons[j]}
              documents={documents}
              onChange={(lesson) =>
                update((d) => (d.modules[i].lessons[j] = lesson))
              }
            />
            <Button variant="secondary" onClick={addLesson}>
              Добавить ещё урок
            </Button>
          </>
        )}
        {section === "quiz" && (
          <>
            <Alert tone="accent">
              Если вопросов нет, модуль завершается после чтения.
            </Alert>
            <TestEditor
              value={mod.quiz}
              onChange={(quiz) => update((d) => (d.modules[i].quiz = quiz))}
            />
          </>
        )}
        {section === "exam" && (
          <TestEditor
            value={value.exam}
            onChange={(exam) => onChange({ ...value, exam })}
          />
        )}
      </section>
    </div>
  );
}

export function Lesson({
  value,
  documents,
}: {
  value: StudioLesson;
  documents: DocumentInfo[];
}) {
  return (
    <article className="grid gap-4">
      <h2>{value.title}</h2>
      <Markdown text={value.content} />
      {value.documents.map((id) => {
        const doc = documents.find((d) => d.id === id);
        return doc ? (
          <Link
            className="link flex gap-2 items-center"
            key={id}
            to={"/knowledge/" + id}
          >
            <FileText size={17} />
            {doc.name}
          </Link>
        ) : (
          <small key={id}>Документ недоступен</small>
        );
      })}
    </article>
  );
}

export function Preview({
  draft,
  documents,
}: {
  draft: StudioDraft;
  documents: DocumentInfo[];
}) {
  function test(quiz: StudioQuiz) {
    return quiz.questions.map((q, i) => (
      <fieldset key={i} disabled className="radio-group">
        <legend>
          {i + 1}. {q.text}
        </legend>
        {q.options.map((o, k) => (
          <label key={k}>
            <input type={q.type === "multiple" ? "checkbox" : "radio"} />
            {o}
          </label>
        ))}
      </fieldset>
    ));
  }
  return (
    <article className="panel grid gap-6 reading">
      <h2>{draft.title}</h2>
      <p>{draft.description}</p>
      {draft.modules.map((m, i) => (
        <section key={i} className="grid gap-5">
          <h2>
            {i + 1}. {m.title}
          </h2>
          {m.lessons.map((lesson, j) => (
            <Lesson key={j} value={lesson} documents={documents} />
          ))}
          {test(m.quiz)}
        </section>
      ))}
      <h2>Итоговый экзамен</h2>
      {test(draft.exam)}
    </article>
  );
}
