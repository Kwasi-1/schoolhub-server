-- Add timer_limit to student_practice_sessions
ALTER TABLE student_practice_sessions ADD COLUMN IF NOT EXISTS timer_limit INTEGER DEFAULT 0;
