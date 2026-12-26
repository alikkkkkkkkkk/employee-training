import type { Meta, StoryObj } from "@storybook/react-vite";
import { useState } from "react";
import { MemoryRouter } from "react-router-dom";
import { BookOpen, BookMarked, Package, Users } from "lucide-react";
import {
  Alert,
  Avatar,
  Badge,
  Button,
  Checkbox,
  CourseCard,
  EmptyState,
  ErrorState,
  Input,
  Modal,
  PageHeader,
  ProgressBar,
  QuizQuestion,
  RadioGroup,
  Select,
  Sidebar,
  Skeleton,
  StatCard,
  Table,
  Tabs,
  Toast,
} from "./ui";

const meta = {
  title: "Поток/Компоненты",
  decorators: [
    (Story) => (
      <MemoryRouter>
        <div className="grid gap-5 max-w-3xl">
          <Story />
        </div>
      </MemoryRouter>
    ),
  ],
} satisfies Meta;
export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {
  name: "Кнопки и состояния",
  render: () => (
    <div className="spread">
      <Button>Назначить курс</Button>
      <Button className="preview-hover">При наведении</Button>
      <Button disabled>Недоступно</Button>
      <Button loading>Сохранение</Button>
      <Button variant="secondary">Отмена</Button>
      <Button variant="danger">Удалить</Button>
    </div>
  ),
};
export const Form: Story = {
  name: "Поля формы",
  render: function Form() {
    const [choice, setChoice] = useState(0);
    return (
      <>
        <Input label="Логин" placeholder="Введите логин" />
        <Input label="Имя" error="Введите имя" />
        <Select label="Курс">
          <option>Приёмка товара</option>
          <option>Основы складского учёта</option>
        </Select>
        <Checkbox label="Материал прочитан" />
        <RadioGroup
          label="Формат файла"
          options={["Текст", "Документ PDF"]}
          value={choice}
          onChange={setChoice}
        />
      </>
    );
  },
};
export const Feedback: Story = {
  name: "Успех, ошибка и загрузка",
  render: () => (
    <>
      <Alert tone="success">Курс назначен</Alert>
      <Alert>Проверьте логин и пароль.</Alert>
      <Skeleton />
      <div className="spread">
        <Badge>Закрыт</Badge>
        <Badge tone="accent">В процессе</Badge>
        <Badge tone="success">Пройден</Badge>
        <Badge tone="warning">Открыт</Badge>
        <Avatar name="Иван Петров" />
      </div>
      <ProgressBar value={67} />
      <ProgressBar value={100} />
    </>
  ),
};
export const Empty: Story = {
  name: "Пустой список и ошибка",
  render: () => (
    <>
      <EmptyState title="Курсов пока нет">
        Здесь появятся назначения наставника.
      </EmptyState>
      <ErrorState error={new Error("Проверьте подключение к серверу.")} />
    </>
  ),
};
export const Dialog: Story = {
  name: "Диалог и уведомление",
  render: function Dialog() {
    const [open, setOpen] = useState(false),
      [done, setDone] = useState(false);
    return (
      <>
        <Button onClick={() => setOpen(true)}>Открыть диалог</Button>
        {open && (
          <Modal title="Назначить курс?" onClose={() => setOpen(false)}>
            <Button
              onClick={() => {
                setOpen(false);
                setDone(true);
              }}
            >
              Назначить
            </Button>
          </Modal>
        )}
        {done && (
          <Toast message="Курс назначен" onClose={() => setDone(false)} />
        )}
      </>
    );
  },
};
export const Navigation: Story = {
  name: "Навигация",
  render: function Navigation() {
    const [page, setPage] = useState("team");
    return (
      <>
        <div className="max-w-64">
          <Sidebar
            name="Иван Петров"
            role="Сотрудник"
            items={[
              { to: "/", label: "Моё обучение", icon: <BookOpen /> },
              { to: "/knowledge", label: "База знаний", icon: <BookMarked /> },
            ]}
            logout={() => setPage("logout")}
          />
        </div>
        <PageHeader title="Команда" subtitle="Обучение сотрудников" />
        <Tabs
          label="Статус"
          items={[
            { id: "team", label: "Все" },
            { id: "completed", label: "Завершили" },
          ]}
          selected={page}
          onChange={setPage}
        />
      </>
    );
  },
};
export const Data: Story = {
  name: "Статистика, курс и таблица",
  render: () => (
    <>
      <StatCard title="Сотрудники" value={12} icon={<Users />} />
      <CourseCard
        title="Приёмка товара"
        tone={1}
        icon={<Package />}
        status={<Badge tone="accent">В процессе</Badge>}
      >
        <ProgressBar value={67} />
      </CourseCard>
      <Table caption="Сотрудники" columns={["Сотрудник", "Прогресс"]}>
        <tr>
          <td>Иван Петров</td>
          <td>
            <ProgressBar value={33} />
          </td>
        </tr>
      </Table>
    </>
  ),
};
export const Question: Story = {
  name: "Вопрос теста",
  render: function Question() {
    const [choice, setChoice] = useState<number>();
    return (
      <QuizQuestion
        number={1}
        label="Когда осматривать упаковку?"
        options={["Перед размещением", "После размещения"]}
        value={choice}
        onChange={setChoice}
      />
    );
  },
};
