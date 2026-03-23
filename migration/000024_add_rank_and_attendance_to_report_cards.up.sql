-- Add rank and attendance summary to report_cards
ALTER TABLE report_cards ADD COLUMN rank INTEGER;
ALTER TABLE report_cards ADD COLUMN total_students INTEGER;
ALTER TABLE report_cards ADD COLUMN days_present INTEGER DEFAULT 0;
ALTER TABLE report_cards ADD COLUMN total_days INTEGER DEFAULT 0;
