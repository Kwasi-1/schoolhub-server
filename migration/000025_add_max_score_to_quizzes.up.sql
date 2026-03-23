-- Add max_score to quizzes table
ALTER TABLE quizzes ADD COLUMN max_score FLOAT DEFAULT 0;

-- Backfill max_score from questions JSONB (supporting both 'points' and 'marks' keys)
UPDATE quizzes SET max_score = (
    SELECT COALESCE(SUM(
        COALESCE(
            (q->>'points')::float,
            (q->>'marks')::float,
            0
        )
    ), 0)
    FROM jsonb_array_elements(CASE WHEN jsonb_typeof(questions) = 'array' THEN questions ELSE '[]'::jsonb END) AS q
) WHERE questions IS NOT NULL;
