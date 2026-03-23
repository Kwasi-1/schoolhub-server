-- No easy way to remove values from enum without recreation, 
-- but we can leave them for backward compatibility or use a more complex migration.
-- For a simple down migration, we just acknowledge the change.
SELECT 1;
