-- Drop indexes
DROP INDEX IF EXISTS idx_activities_person;
DROP INDEX IF EXISTS idx_resources_class_instance;
DROP INDEX IF EXISTS idx_resources_subject;
DROP INDEX IF EXISTS idx_quiz_submissions_student;
DROP INDEX IF EXISTS idx_quiz_submissions_quiz;
DROP INDEX IF EXISTS idx_assignment_submissions_student;
DROP INDEX IF EXISTS idx_assignment_submissions_assignment;
DROP INDEX IF EXISTS idx_quizzes_subject;
DROP INDEX IF EXISTS idx_assignments_subject;
DROP INDEX IF EXISTS idx_subjects_teacher;
DROP INDEX IF EXISTS idx_subjects_class_instance;
DROP INDEX IF EXISTS idx_teachers_user;
DROP INDEX IF EXISTS idx_students_user;
DROP INDEX IF EXISTS idx_students_class_instance;
DROP INDEX IF EXISTS idx_class_instances_term;
DROP INDEX IF EXISTS idx_class_instances_class;
DROP INDEX IF EXISTS idx_terms_academic_year;
DROP INDEX IF EXISTS idx_users_role;
DROP INDEX IF EXISTS idx_users_custom_id;
DROP INDEX IF EXISTS idx_users_email;

-- Drop tables in reverse order of creation (respecting foreign key dependencies)
DROP TABLE IF EXISTS resources;
DROP TABLE IF EXISTS quiz_submissions;
DROP TABLE IF EXISTS assignment_submissions;
DROP TABLE IF EXISTS activities;
DROP TABLE IF EXISTS quizzes;
DROP TABLE IF EXISTS assignments;
DROP TABLE IF EXISTS subjects;
DROP TABLE IF EXISTS guardian_students;
DROP TABLE IF EXISTS guardians;
DROP TABLE IF EXISTS students;
DROP TABLE IF EXISTS class_instances;
DROP TABLE IF EXISTS teachers;
DROP TABLE IF EXISTS classes;
DROP TABLE IF EXISTS terms;
DROP TABLE IF EXISTS academic_years;
DROP TABLE IF EXISTS users;

-- Drop enums
DROP TYPE IF EXISTS resource_type;
DROP TYPE IF EXISTS submission_status;
DROP TYPE IF EXISTS question_type;
DROP TYPE IF EXISTS assignment_status;
DROP TYPE IF EXISTS gender_type;
DROP TYPE IF EXISTS status_type;
DROP TYPE IF EXISTS user_role;
