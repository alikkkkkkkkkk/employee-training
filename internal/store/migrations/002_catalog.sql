CREATE TABLE courses (
    id INTEGER PRIMARY KEY,
    title TEXT NOT NULL,
    description TEXT NOT NULL
);
CREATE TABLE modules (
    course_id INTEGER NOT NULL REFERENCES courses(id),
    number INTEGER NOT NULL CHECK(number BETWEEN 1 AND 3),
    title TEXT NOT NULL,
    material TEXT NOT NULL CHECK(json_valid(material)),
    PRIMARY KEY(course_id, number)
);
CREATE TABLE questions (
    course_id INTEGER NOT NULL REFERENCES courses(id),
    -- Zero denotes the final exam. Each module has its own quiz.
    quiz INTEGER NOT NULL CHECK(quiz BETWEEN 0 AND 3),
    position INTEGER NOT NULL CHECK(position BETWEEN 1 AND CASE WHEN quiz=0 THEN 10 ELSE 5 END),
    prompt TEXT NOT NULL,
    options TEXT NOT NULL CHECK(json_array_length(options)=3),
    correct INTEGER NOT NULL CHECK(correct BETWEEN 0 AND 2),
    PRIMARY KEY(course_id, quiz, position)
);
ALTER TABLE assignments RENAME TO old_assignments;
ALTER TABLE module_progress RENAME TO old_module_progress;
ALTER TABLE final_attempts RENAME TO old_final_attempts;
CREATE TABLE assignments (
    employee_id INTEGER NOT NULL REFERENCES users(id),
    course_id INTEGER NOT NULL REFERENCES courses(id),
    PRIMARY KEY(employee_id, course_id)
);
CREATE TABLE module_progress (
    employee_id INTEGER NOT NULL,
    course_id INTEGER NOT NULL,
    module INTEGER NOT NULL,
    last_score INTEGER CHECK(last_score BETWEEN 0 AND 5),
    PRIMARY KEY(employee_id, course_id, module),
    FOREIGN KEY(employee_id, course_id) REFERENCES assignments(employee_id, course_id),
    FOREIGN KEY(course_id, module) REFERENCES modules(course_id, number)
);
CREATE TABLE final_attempts (
    employee_id INTEGER NOT NULL,
    course_id INTEGER NOT NULL,
    attempt INTEGER NOT NULL CHECK(attempt BETWEEN 1 AND 3),
    submission TEXT NOT NULL,
    score INTEGER NOT NULL CHECK(score BETWEEN 0 AND 10),
    PRIMARY KEY(employee_id, course_id, attempt),
    UNIQUE(employee_id, course_id, submission),
    FOREIGN KEY(employee_id, course_id) REFERENCES assignments(employee_id, course_id)
);
