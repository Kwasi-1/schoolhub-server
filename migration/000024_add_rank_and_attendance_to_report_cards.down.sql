-- Remove rank and attendance summary from report_cards
ALTER TABLE report_cards DROP COLUMN rank;
ALTER TABLE report_cards DROP COLUMN total_students;
ALTER TABLE report_cards DROP COLUMN days_present;
ALTER TABLE report_cards DROP COLUMN total_days;
