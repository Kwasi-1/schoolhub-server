-- Remove unique index
DROP INDEX IF EXISTS unique_default_exam_type_per_school;

-- Remove is_default column
ALTER TABLE school_past_question_settings 
DROP COLUMN IF EXISTS is_default;
