-- Create Exam Types
CREATE TABLE IF NOT EXISTS exam_types (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(50) UNIQUE NOT NULL, -- e.g. 'BECE', 'WASSCE'
    description TEXT,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Create Past Question Years
CREATE TABLE IF NOT EXISTS past_question_years (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    year INTEGER NOT NULL,
    exam_type_id UUID NOT NULL REFERENCES exam_types(id) ON DELETE CASCADE,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(year, exam_type_id)
);

-- Create Past Question Subjects (Global Subjects)
CREATE TABLE IF NOT EXISTS past_question_subjects (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(255) NOT NULL,
    exam_type_id UUID NOT NULL REFERENCES exam_types(id) ON DELETE CASCADE,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(name, exam_type_id)
);

-- Create Past Question Topics
CREATE TABLE IF NOT EXISTS past_question_topics (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(255) NOT NULL,
    subject_id UUID NOT NULL REFERENCES past_question_subjects(id) ON DELETE CASCADE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(name, subject_id)
);

-- Create Past Questions Bank
CREATE TABLE IF NOT EXISTS past_questions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    question_text TEXT NOT NULL,
    question_type question_type NOT NULL, -- reusing existing enum
    options JSONB, -- Array of strings for MCQ
    correct_options JSONB, -- Array of strings for MCQ/TrueFalse
    points INTEGER DEFAULT 1,
    image_url TEXT,
    explanation TEXT,
    topic_id UUID REFERENCES past_question_topics(id) ON DELETE SET NULL,
    year_id UUID REFERENCES past_question_years(id) ON DELETE SET NULL,
    subject_id UUID NOT NULL REFERENCES past_question_subjects(id) ON DELETE CASCADE,
    exam_type_id UUID NOT NULL REFERENCES exam_types(id) ON DELETE CASCADE,
    created_by UUID REFERENCES users(id), -- Super Admin ID
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- School Settings for Past Questions
CREATE TABLE IF NOT EXISTS school_past_question_settings (
    school_id UUID NOT NULL REFERENCES schools(id) ON DELETE CASCADE,
    exam_type_id UUID NOT NULL REFERENCES exam_types(id) ON DELETE CASCADE,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (school_id, exam_type_id)
);

-- Student Practice Sessions
CREATE TABLE IF NOT EXISTS student_practice_sessions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    student_id UUID NOT NULL REFERENCES students(id) ON DELETE CASCADE,
    exam_type_id UUID NOT NULL REFERENCES exam_types(id),
    subject_id UUID NOT NULL REFERENCES past_question_subjects(id),
    start_time TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    end_time TIMESTAMP WITH TIME ZONE,
    total_questions INTEGER NOT NULL,
    score FLOAT DEFAULT 0,
    status submission_status DEFAULT 'submitted', -- reusing existing enum
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Student Practice Answers
CREATE TABLE IF NOT EXISTS student_practice_answers (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    session_id UUID NOT NULL REFERENCES student_practice_sessions(id) ON DELETE CASCADE,
    question_id UUID NOT NULL REFERENCES past_questions(id),
    student_answer JSONB, -- The answer provided by student
    is_correct BOOLEAN DEFAULT false,
    score_awarded FLOAT DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Indexes for performance
CREATE INDEX IF NOT EXISTS idx_past_questions_subject_year ON past_questions(subject_id, year_id);
CREATE INDEX IF NOT EXISTS idx_past_questions_topic ON past_questions(topic_id);
CREATE INDEX IF NOT EXISTS idx_student_practice_sessions_student ON student_practice_sessions(student_id);
CREATE INDEX IF NOT EXISTS idx_past_question_topics_subject ON past_question_topics(subject_id);

-- Seed Initial Exam Types
INSERT INTO exam_types (name, description) VALUES 
('BECE', 'Basic Education Certificate Examination'),
('WASSCE', 'West African Senior School Certificate Examination')
ON CONFLICT (name) DO nothing;

-- Seed Pricing for Past Questions Module (Example)
INSERT INTO module_pricing (item_name, interval, amount) VALUES
('past_questions', 'monthly', 50.00),
('past_questions', 'yearly', 500.00),
('past_questions', 'one_time', 1500.00)
ON CONFLICT (item_name, interval) DO nothing;
