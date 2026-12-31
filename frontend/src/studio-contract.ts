// All paths under /api/v1/studio. Use these camelCase names.
export interface StudioQuestion {
  type: "single" | "multiple" | "boolean";
  text: string;
  options: string[]; // 2..10 distinct strings. boolean must have exactly 2
  correct: number[]; // zero-based indexes, absent on learner-facing responses
  explanation: string; // absent on learner-facing responses
  points: number; // 1..100
}
export interface StudioQuiz {
  questions: StudioQuestion[];
  threshold: number; // 1..100 percent
  attempts: number; // 1..50
  retry: boolean; // false = max one attempt
  shuffleQuestions: boolean;
  shuffleOptions: boolean;
  showExplanations: boolean;
}
export interface StudioLesson {
  title: string;
  content: string;
  documents: number[];
}
export interface StudioModule {
  title: string;
  lessons: StudioLesson[];
  quiz: StudioQuiz;
}
export interface StudioDraft {
  title: string;
  description: string;
  category: string;
  duration: number; // minutes
  color: string; // #rrggbb
  modules: StudioModule[]; // at least one module with lesson. module quiz optional (empty questions)
  exam: StudioQuiz; // at least one question
}
export interface StudioCourse {
  id: number;
  version: number;
  revision: number;
  author: string;
  authorId: number;
  status: "draft" | "published" | "archived";
  draft: StudioDraft;
  publishedTitle: string;
  editable: boolean;
}
export interface StudioAssignment {
  id: number;
  courseId: number;
  version: number;
  title: string;
  userId: number;
  name: string;
  department: number;
  assigned: string;
  deadline: string;
  required: boolean;
  comment: string;
  status: "assigned" | "progress" | "completed" | "overdue" | "exhausted";
  passed: number;
  total: number;
  scores: number[];
  best: number | null;
  first: number | null; // final scores in percent
}
export interface StudioStudy {
  assignment: StudioAssignment;
  modules: {
    title: string;
    lessons: StudioLesson[];
    open: boolean;
    passed: boolean;
    read: boolean;
    scores: number[];
    quiz: StudioTest;
  }[];
  exam: StudioTest;
}
export interface StudioTest {
  threshold: number;
  attempts: number;
  remaining: number;
  submission: string;
  questions: Pick<StudioQuestion, "type" | "text" | "options" | "points">[]; // empty if locked or passed
}
export interface StudioResult {
  score: number;
  passed: boolean;
  explanations: string[];
} // percent, comments in displayed order when enabled
export interface StudioAnalytics {
  employees: number;
  departments: number;
  published: number;
  assignments: number;
  completed: number;
  completionRate: number;
  averageScore: number | null;
  overdue: number;
  byDepartment: {
    id: number;
    name: string;
    assignments: number;
    progress: number;
  }[];
  byCourse: {
    id: number;
    title: string;
    assignments: number;
    completionRate: number;
  }[];
}
// GET /courses -> StudioCourse[] all workspace courses, only editable courses expose draft questions w/ keys; for other mentors return published metadata, modules = []
// POST /courses {id:number,revision:number,draft:StudioDraft} -> StudioCourse. id=revision=0 creates a draft.
// POST /courses/{id}/publish | /archive | /duplicate {revision:number} -> StudioCourse. publish persists last saved draft. status=published when version>0 and not archived; draft is separate. archive reversible by publish.
// GET /assignments -> StudioAssignment[] scoped to user or manager
// POST /assignments {courseId:number,userIds:number[],department:number,assigned:string,deadline:string,required:boolean,comment:string} -> {created:number} (department=0 unset, any combo, assigned<=today, deadline='' or YYYY-MM-DD)
// GET /assignments/{id} -> StudioStudy (own employee only). module numbers 1-based. quiz 0 = final exam.
// POST /assignments/{id}/read {module:number} -> 204; auto-pass if no quiz
// POST /assignments/{id}/quiz {module:number,submission:string,answers:number[][]} -> StudioResult. Answers in shuffled DISPLAY ORDER, zero-based
// GET /analytics -> StudioAnalytics ; GET /export -> CSV attachment.
