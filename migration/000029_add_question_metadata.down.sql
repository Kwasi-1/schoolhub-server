ALTER TABLE past_questions DROP CONSTRAINT IF EXISTS unique_question_identity;
ALTER TABLE past_questions DROP COLUMN IF EXISTS question_number;
ALTER TABLE past_questions DROP COLUMN IF EXISTS question_subpart;
