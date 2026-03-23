-- Enforce unique session for general attendance (NULL subject_id) per class and date
-- The existing UNIQUE(class_instance_id, subject_id, date) only works for non-NULL subjects
CREATE UNIQUE INDEX IF NOT EXISTS idx_attendance_sessions_general_unique 
ON attendance_sessions (class_instance_id, date) 
WHERE subject_id IS NULL;
