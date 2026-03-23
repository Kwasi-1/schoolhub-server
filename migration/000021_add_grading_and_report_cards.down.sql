-- Drop indexes
DROP INDEX IF EXISTS idx_report_cards_term;
DROP INDEX IF EXISTS idx_report_cards_student;
DROP INDEX IF EXISTS idx_subject_grades_term;
DROP INDEX IF EXISTS idx_subject_grades_student;
DROP INDEX IF EXISTS idx_manual_grades_student;
DROP INDEX IF EXISTS idx_manual_grades_component;
DROP INDEX IF EXISTS idx_grading_components_structure;
DROP INDEX IF EXISTS idx_grading_structures_subject;
DROP INDEX IF EXISTS idx_grading_structures_ci;

-- Drop tables
DROP TABLE IF EXISTS report_cards;
DROP TABLE IF EXISTS subject_grades;
DROP TABLE IF EXISTS manual_grades;
DROP TABLE IF EXISTS grading_components;
DROP TABLE IF EXISTS grading_structures;

-- Drop enums
DROP TYPE IF EXISTS report_card_status;
DROP TYPE IF EXISTS grading_component_type;
