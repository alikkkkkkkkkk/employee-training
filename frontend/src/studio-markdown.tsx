import { useRef, type ReactNode } from "react";
import { Bold, Heading, Italic, Link2, List, Quote, Info } from "lucide-react";
import { Button } from "./ui";

// A small, deliberately restricted Markdown dialect. Never inject HTML,
// external media, or links to local resources supplied by course authors.
function inline(line: string) {
  const result: ReactNode[] = [];
  let last = 0;
  for (const match of line.matchAll(
    /\*\*([^*]+)\*\*|_([^_]+)_|\[([^\]]{1,200})\]\((https?:\/\/[^\s)]+)\)/gi,
  )) {
    const [full, bold, italic, label, url] = match,
      key = match.index!;
    result.push(line.slice(last, key));
    result.push(
      bold ? (
        <strong key={key}>{bold}</strong>
      ) : italic ? (
        <em key={key}>{italic}</em>
      ) : (
        <a
          key={key}
          href={url}
          className="link"
          target="_blank"
          rel="noopener noreferrer"
        >
          {label}
        </a>
      ),
    );
    last = key + full.length;
  }
  return [...result, line.slice(last)];
}

export function Markdown({ text }: { text: string }) {
  const blocks: ReactNode[] = [];
  const lines = text.split(/\r?\n/);
  for (let i = 0; i < lines.length; i++) {
    const line = lines[i];
    if (/^[-*] /.test(line)) {
      const items = [];
      do {
        items.push(<li key={i}>{inline(lines[i].slice(2))}</li>);
      } while (++i < lines.length && /^[-*] /.test(lines[i]));
      blocks.push(<ul key={i - 1}>{items}</ul>);
      i--;
    } else if (line.startsWith("# "))
      blocks.push(<h3 key={i}>{inline(line.slice(2))}</h3>);
    else if (line.startsWith("> "))
      blocks.push(<blockquote key={i}>{inline(line.slice(2))}</blockquote>);
    else if (line.startsWith("! "))
      blocks.push(
        <aside key={i}>
          <Info size={18} />
          <span>{inline(line.slice(2))}</span>
        </aside>,
      );
    else if (line.trim()) blocks.push(<p key={i}>{inline(line)}</p>);
  }
  return <div className="studio-markdown">{blocks}</div>;
}

export function MarkdownEditor({
  value,
  onChange,
}: {
  value: string;
  onChange: (text: string) => void;
}) {
  const ref = useRef<HTMLTextAreaElement>(null);
  function insert(prefix: string, example: string, suffix: string) {
    const input = ref.current!;
    const { selectionStart: start, selectionEnd: end } = input;
    const before = value.slice(0, start);
    const left =
      before +
      (!suffix && start && before.at(-1) !== "\n" ? "\n" : "") +
      prefix;
    const selection = value.slice(start, end) || example;
    onChange(left + selection + suffix + value.slice(end));
    input.focus();
    requestAnimationFrame(() =>
      input.setSelectionRange(left.length, left.length + selection.length),
    );
  }
  return (
    <div>
      <div
        role="toolbar"
        aria-label="Форматирование"
        className="flex flex-wrap gap-1 mb-2"
      >
        {(
          [
            [Heading, "Заголовок", "# ", "Заголовок", ""],
            [Bold, "Жирный", "**", "Текст", "**"],
            [Italic, "Курсив", "_", "Текст", "_"],
            [List, "Список", "- ", "Пункт", ""],
            [Quote, "Цитата", "> ", "Цитата", ""],
            [Info, "Подсказка", "! ", "Важно", ""],
            [Link2, "Ссылка", "[", "Название", "](https://example.org)"],
          ] as const
        ).map(([Icon, title, start, text, end]) => (
          <Button
            variant="quiet"
            key={title}
            aria-label={title}
            title={title}
            onClick={() => insert(start, text, end)}
          >
            <Icon size={18} />
          </Button>
        ))}
      </div>
      <label className="field">
        Текст урока
        <textarea
          ref={ref}
          className="control"
          rows={10}
          value={value}
          onChange={(e) => onChange(e.target.value)}
          placeholder="Сформулируйте цель урока и опишите шаги. Для нового абзаца нажмите Enter."
        />
      </label>
    </div>
  );
}
