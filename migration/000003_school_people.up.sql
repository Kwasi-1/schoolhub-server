-- Section 1: Institutional Participant Profiles
CREATE TABLE IF NOT EXISTS teachers (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID UNIQUE NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS class_instances (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    class_id UUID NOT NULL REFERENCES classes(id) ON DELETE CASCADE,
    term_id UUID NOT NULL REFERENCES terms(id) ON DELETE CASCADE,
    instructor_id UUID REFERENCES teachers(id),
    custom_name VARCHAR(255),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(class_id, term_id)
);

CREATE TABLE IF NOT EXISTS students (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID UNIQUE NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    class_instance_id UUID NOT NULL REFERENCES class_instances(id),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS guardians (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID UNIQUE NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS guardian_students (
    guardian_id UUID REFERENCES guardians(id) ON DELETE CASCADE,
    student_id UUID REFERENCES students(id) ON DELETE CASCADE,
    relationship VARCHAR(50),
    PRIMARY KEY (guardian_id, student_id)
);

CREATE TABLE IF NOT EXISTS secretaries (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID UNIQUE NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS accountants (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID UNIQUE NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS it_support_staff (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID UNIQUE NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Section 2: Relational Integrity (Linking School Setup to People)
-- Late binding of foreign keys to resolve cross-migration dependencies

ALTER TABLE subjects ADD CONSTRAINT subjects_teacher_fk FOREIGN KEY (teacher_id) REFERENCES teachers(id) ON DELETE SET NULL;
ALTER TABLE subjects ADD CONSTRAINT subjects_class_instance_fk FOREIGN KEY (class_instance_id) REFERENCES class_instances(id) ON DELETE CASCADE;

ALTER TABLE grading_structures ADD CONSTRAINT grading_structures_class_instance_fk FOREIGN KEY (class_instance_id) REFERENCES class_instances(id) ON DELETE CASCADE;

ALTER TABLE subject_grades ADD CONSTRAINT subject_grades_student_fk FOREIGN KEY (student_id) REFERENCES students(id) ON DELETE CASCADE;

ALTER TABLE report_cards ADD CONSTRAINT report_cards_student_fk FOREIGN KEY (student_id) REFERENCES students(id) ON DELETE CASCADE;

ALTER TABLE attendance_sessions ADD CONSTRAINT attendance_sessions_class_instance_fk FOREIGN KEY (class_instance_id) REFERENCES class_instances(id) ON DELETE CASCADE;
ALTER TABLE attendance_sessions ADD CONSTRAINT attendance_sessions_instructor_fk FOREIGN KEY (instructor_id) REFERENCES teachers(id) ON DELETE CASCADE;

ALTER TABLE attendance_records ADD CONSTRAINT attendance_records_student_fk FOREIGN KEY (student_id) REFERENCES students(id) ON DELETE CASCADE;

ALTER TABLE student_fees ADD CONSTRAINT student_fees_student_fk FOREIGN KEY (student_id) REFERENCES students(id) ON DELETE CASCADE;

ALTER TABLE payments ADD CONSTRAINT payments_student_fk FOREIGN KEY (student_id) REFERENCES students(id) ON DELETE CASCADE;

ALTER TABLE fee_adjustment_requests ADD CONSTRAINT fee_adjustment_requests_student_fk FOREIGN KEY (student_id) REFERENCES students(id) ON DELETE CASCADE;

-- People Profile Indexes
CREATE INDEX IF NOT EXISTS idx_teachers_user ON teachers(user_id);
CREATE INDEX IF NOT EXISTS idx_students_user ON students(user_id);
CREATE INDEX IF NOT EXISTS idx_students_class_instance ON students(class_instance_id);
CREATE INDEX IF NOT EXISTS idx_class_instances_teacher ON class_instances(instructor_id);
CREATE INDEX IF NOT EXISTS idx_secretaries_user ON secretaries(user_id);
CREATE INDEX IF NOT EXISTS idx_accountants_user ON accountants(user_id);
CREATE INDEX IF NOT EXISTS idx_it_support_staff_user ON it_support_staff(user_id);
