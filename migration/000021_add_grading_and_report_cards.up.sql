-- Create Enum for Grading Component Type
CREATE TYPE grading_component_type AS ENUM ('examination', 'class_work', 'assignments', 'quizzes', 'in_app_assignments', 'in_app_quizzes');

-- Create Enum for Report Card Status
CREATE TYPE report_card_status AS ENUM ('draft', 'published');

-- Grading Structures Table
CREATE TABLE IF NOT EXISTS grading_structures (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    class_instance_id UUID NOT NULL REFERENCES class_instances(id) ON DELETE CASCADE,
    subject_id UUID NOT NULL REFERENCES subjects(id) ON DELETE CASCADE,
    is_locked BOOLEAN DEFAULT false,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(class_instance_id, subject_id)
);

-- Grading Components Table
CREATE TABLE IF NOT EXISTS grading_components (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    grading_structure_id UUID NOT NULL REFERENCES grading_structures(id) ON DELETE CASCADE,
    component_name VARCHAR(100) NOT NULL,
    type grading_component_type NOT NULL,
    weighting DECIMAL(5, 2) NOT NULL, -- percentage e.g., 50.00 for 50%
    max_score DECIMAL(12, 2) DEFAULT 100.00,
    is_manual BOOLEAN NOT NULL DEFAULT true,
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

-- Subject Grades Table (Finalized per subject)
CREATE TABLE IF NOT EXISTS subject_grades (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    student_id UUID NOT NULL REFERENCES students(id) ON DELETE CASCADE,
    subject_id UUID NOT NULL REFERENCES subjects(id) ON DELETE CASCADE,
    term_id UUID NOT NULL REFERENCES terms(id) ON DELETE CASCADE,
    total_score DECIMAL(5, 2) NOT NULL,
    grade VARCHAR(10),
    remarks TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(student_id, subject_id, term_id)
);

-- Report Cards Table
CREATE TABLE IF NOT EXISTS report_cards (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    student_id UUID NOT NULL REFERENCES students(id) ON DELETE CASCADE,
    term_id UUID NOT NULL REFERENCES terms(id) ON DELETE CASCADE,
    overall_average DECIMAL(5, 2),
    overall_grade VARCHAR(10),
    status report_card_status DEFAULT 'draft',
    admin_remarks TEXT,
    head_remarks TEXT,
    published_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(student_id, term_id)
);

-- Add report_cards to any necessary metadata or seed data notes
-- (Assuming pricing will be added via script or manual entry in module_pricing)

-- Create indexes
CREATE INDEX IF NOT EXISTS idx_grading_structures_ci ON grading_structures(class_instance_id);
CREATE INDEX IF NOT EXISTS idx_grading_structures_subject ON grading_structures(subject_id);
CREATE INDEX IF NOT EXISTS idx_grading_components_structure ON grading_components(grading_structure_id);
CREATE INDEX IF NOT EXISTS idx_manual_grades_component ON manual_grades(grading_component_id);
CREATE INDEX IF NOT EXISTS idx_manual_grades_student ON manual_grades(student_id);
CREATE INDEX IF NOT EXISTS idx_subject_grades_student ON subject_grades(student_id);
CREATE INDEX IF NOT EXISTS idx_subject_grades_term ON subject_grades(term_id);
CREATE INDEX IF NOT EXISTS idx_report_cards_student ON report_cards(student_id);
CREATE INDEX IF NOT EXISTS idx_report_cards_term ON report_cards(term_id);
