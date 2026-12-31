import { useState } from "react";
import { MemoryRouter } from "react-router-dom";
import type { Meta, StoryObj } from "@storybook/react-vite";
import { Button } from "./ui";
import { AssignmentDialog, EmployeePicker } from "./studio-assignments";
import {
  CourseEditor,
  LessonEditor,
  QuestionEditor,
  newDraft,
  newQuestion,
  newQuiz,
} from "./studio-editor";
import type { StudioCourse } from "./studio-contract";
import "./studio.css";

const meta = {
  title: "Поток/Студия",
  decorators: [
    (Story) => (
      <MemoryRouter>
        <div className="studio">
          <Story />
        </div>
      </MemoryRouter>
    ),
  ],
} satisfies Meta;
export default meta;
type Story = StoryObj<typeof meta>;
const lesson = {
  title: "Правила переписки",
  content:
    "# Тема письма\nУкажите **цель** письма.\n- Опишите проект\n- Назовите срок\n! Будьте кратки.",
  documents: [1],
};
const documents = [
  { id: 1, name: "Памятка.txt", createdAt: "2026-01-01", size: 500, chunks: 1 },
];
const draft = {
  ...newDraft(),
  title: "Работа с клиентами",
  modules: [{ title: "Первые шаги", lessons: [lesson], quiz: newQuiz() }],
};
const course: StudioCourse = {
  id: 1,
  version: 1,
  revision: 1,
  author: "Иван Соколов",
  authorId: 3,
  draft,
  status: "published",
  publishedTitle: draft.title,
  editable: true,
};
const members = ["Олег Иванов", "Елена Смирнова"].map((name, i) => ({
  name,
  id: i + 1,
  email: "employee" + i + "@example.org",
  role: "employee",
  active: true,
  department: 1,
  mentor: 3,
}));
const directory = {
  members,
  departments: [
    { id: 1, name: "Поддержка", description: "", lead: 3, archived: false },
  ],
  invitations: [],
};

export const Course: Story = {
  name: "CourseEditor",
  render: function Course() {
    const [value, set] = useState(draft);
    return <CourseEditor value={value} onChange={set} documents={documents} />;
  },
};
export const Lesson: Story = {
  name: "LessonEditor",
  render: function Lesson() {
    const [value, set] = useState(lesson);
    return <LessonEditor value={value} onChange={set} documents={documents} />;
  },
};
export const Question: Story = {
  name: "QuestionEditor",
  render: function Question() {
    const [value, set] = useState(newQuestion);
    return <QuestionEditor value={value} onChange={set} />;
  },
};
export const Recipients: Story = {
  name: "EmployeePicker",
  render: function Recipients() {
    const [value, set] = useState<number[]>([]);
    return <EmployeePicker value={value} onChange={set} members={members} />;
  },
};
export const Dialog: Story = {
  name: "AssignmentDialog",
  render: function Dialog() {
    const [open, set] = useState(true);
    return (
      <>
        <Button onClick={() => set(true)}>Назначить курс</Button>
        {open && (
          <AssignmentDialog
            courses={[course]}
            directory={directory}
            close={() => set(false)}
            submit={() => set(false)}
          />
        )}
      </>
    );
  },
};
