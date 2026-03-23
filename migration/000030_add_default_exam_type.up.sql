-- Add is_default column to school_past_question_settings
ALTER TABLE school_past_question_settings 
ADD COLUMN IF NOT EXISTS is_default BOOLEAN DEFAULT false;

-- Add partial unique index to ensure only one default per school
CREATE UNIQUE INDEX IF NOT EXISTS unique_default_exam_type_per_school 
ON school_past_question_settings (school_id) 
WHERE is_default = true;
