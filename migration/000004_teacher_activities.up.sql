-- Quizzes Table
CREATE TABLE IF NOT EXISTS quizzes (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    title VARCHAR(255) NOT NULL,
    duration INTEGER NOT NULL,
    type question_type[],
    start_time TIMESTAMP WITH TIME ZONE NOT NULL,
    end_time TIMESTAMP WITH TIME ZONE NOT NULL,
    allow_retake BOOLEAN NOT NULL,
    auto_grade BOOLEAN NOT NULL,
    reveal_answers_after_quiz BOOLEAN NOT NULL,
    shuffle_questions BOOLEAN NOT NULL,
    number_of_questions INTEGER NOT NULL,
    status assignment_status DEFAULT 'draft',
    resubmission_limit INTEGER DEFAULT 1,
    linear BOOLEAN DEFAULT false,
    max_score FLOAT DEFAULT 0,
    questions JSONB,
    subject_id UUID NOT NULL REFERENCES subjects(id),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Assignments Table
CREATE TABLE IF NOT EXISTS assignments (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    title VARCHAR(255) NOT NULL,
    max_score FLOAT NOT NULL,
    due_date TIMESTAMP WITH TIME ZONE NOT NULL,
    status assignment_status DEFAULT 'draft',
    description TEXT NOT NULL,
    allow_late_submission BOOLEAN NOT NULL,
    visible_to_students BOOLEAN NOT NULL,
    resubmission_limit INTEGER DEFAULT 1,
    attachments JSONB,
    subject_id UUID NOT NULL REFERENCES subjects(id),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Manual Grades Table
CREATE TABLE IF NOT EXISTS manual_grades (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    grading_component_id UUID NOT NULL REFERENCES grading_components(id) ON DELETE CASCADE,
    student_id UUID NOT NULL REFERENCES students(id) ON DELETE CASCADE,
    score DECIMAL(12, 2) NOT NULL,
    teacher_id UUID NOT NULL REFERENCES teachers(id),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(grading_component_id, student_id)
);

-- Global Past Questions (Established by Instructional Staff)
CREATE TABLE IF NOT EXISTS exam_types (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(50) UNIQUE NOT NULL, -- e.g. 'BECE', 'WASSCE'
    description TEXT,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS past_question_years (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    year INTEGER NOT NULL,
    exam_type_id UUID NOT NULL REFERENCES exam_types(id) ON DELETE CASCADE,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(year, exam_type_id)
);

CREATE TABLE IF NOT EXISTS past_question_subjects (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(255) NOT NULL,
    exam_type_id UUID NOT NULL REFERENCES exam_types(id) ON DELETE CASCADE,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(name, exam_type_id)
);

CREATE TABLE IF NOT EXISTS past_question_topics (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(255) NOT NULL,
    subject_id UUID NOT NULL REFERENCES past_question_subjects(id) ON DELETE CASCADE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(name, subject_id)
);

CREATE TABLE IF NOT EXISTS past_questions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    question_text TEXT NOT NULL,
    question_number INTEGER,
    question_subpart VARCHAR(10),
    question_type question_type NOT NULL,
    options JSONB,
    correct_options JSONB,
    points INTEGER DEFAULT 1,
    image_url TEXT,
    explanation TEXT,
    topic_id UUID REFERENCES past_question_topics(id) ON DELETE SET NULL,
    year_id UUID REFERENCES past_question_years(id) ON DELETE SET NULL,
    subject_id UUID NOT NULL REFERENCES past_question_subjects(id) ON DELETE CASCADE,
    exam_type_id UUID NOT NULL REFERENCES exam_types(id) ON DELETE CASCADE,
    created_by UUID REFERENCES users(id),
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT unique_question_identity UNIQUE(exam_type_id, subject_id, year_id, question_number, question_subpart)
);

CREATE TABLE IF NOT EXISTS school_past_question_settings (
    school_id UUID NOT NULL REFERENCES schools(id) ON DELETE CASCADE,
    exam_type_id UUID NOT NULL REFERENCES exam_types(id) ON DELETE CASCADE,
    is_active BOOLEAN DEFAULT true,
    is_default BOOLEAN DEFAULT false,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (school_id, exam_type_id)
);

-- Indexes for Teacher Activities
CREATE INDEX IF NOT EXISTS idx_quizzes_subject ON quizzes(subject_id);
CREATE INDEX IF NOT EXISTS idx_assignments_subject ON assignments(subject_id);
CREATE INDEX IF NOT EXISTS idx_manual_grades_student ON manual_grades(student_id);
CREATE INDEX IF NOT EXISTS idx_past_questions_subject_year ON past_questions(subject_id, year_id);
