-- Add new intervals to the enum
ALTER TYPE subscription_interval ADD VALUE '5_months';
ALTER TYPE subscription_interval ADD VALUE '2_years';

-- Add max_modules to module_pricing
ALTER TABLE module_pricing ADD COLUMN IF NOT EXISTS max_modules INT DEFAULT 0;

-- Clear old pricing data
TRUNCATE TABLE module_pricing;
