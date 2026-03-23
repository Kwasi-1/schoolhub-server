-- Seed pricing for report_cards module
INSERT INTO module_pricing (item_name, interval, amount)
VALUES 
('report_cards', 'monthly', 25.00),
('report_cards', '3_months', 70.00),
('report_cards', '6_months', 135.00),
('report_cards', 'yearly', 250.00),
('report_cards', '3_years', 675.00),
('report_cards', '5_years', 1050.00),
('report_cards', '10_years', 1800.00),
('report_cards', 'one_time', 2500.00)
ON CONFLICT (item_name, interval) DO UPDATE SET amount = EXCLUDED.amount, updated_at = CURRENT_TIMESTAMP;
