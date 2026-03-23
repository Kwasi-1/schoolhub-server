-- Add question_number and question_subpart to past_questions
ALTER TABLE past_questions 
ADD COLUMN IF NOT EXISTS question_number INTEGER,
ADD COLUMN IF NOT EXISTS question_subpart VARCHAR(10);

-- Add unique constraint for (exam_type_id, subject_id, year_id, question_number, question_subpart)
-- Note: year_id can be NULL according to existing schema, but for unique constraint it's better if they are NOT NULL 
-- if we want to enforce strict uniqueness for exam years. 
-- However, I'll follow the user requirement.
ALTER TABLE past_questions
ADD CONSTRAINT unique_question_identity UNIQUE(exam_type_id, subject_id, year_id, question_number, question_subpart);
