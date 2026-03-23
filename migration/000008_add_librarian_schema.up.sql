-- Migration: Add Librarian Module Schema

-- Add 'librarian' to user_role enum
ALTER TYPE user_role ADD VALUE IF NOT EXISTS 'librarian';

-- Create Library Categories Table
CREATE TABLE IF NOT EXISTS library_categories (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    school_id UUID NOT NULL REFERENCES schools(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(school_id, name)
);

-- Index for library_categories
CREATE INDEX IF NOT EXISTS idx_library_categories_school ON library_categories(school_id);

-- Create library_resource_type enum
DO $$ 
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'library_resource_type') THEN
        CREATE TYPE library_resource_type AS ENUM ('book', 'pdf', 'ebook', 'past_question', 'reference_material', 'other');
    END IF;
END $$;

-- Create library_resource_status enum
DO $$ 
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'library_resource_status') THEN
        CREATE TYPE library_resource_status AS ENUM ('available', 'borrowed', 'reserved', 'archived', 'lost', 'damaged');
    END IF;
END $$;

-- Create Library Resources Table
CREATE TABLE IF NOT EXISTS library_resources (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    school_id UUID NOT NULL REFERENCES schools(id) ON DELETE CASCADE,
    title VARCHAR(255) NOT NULL,
    author VARCHAR(255),
    isbn VARCHAR(50),
    description TEXT,
    category_id UUID REFERENCES library_categories(id) ON DELETE SET NULL,
    type library_resource_type NOT NULL DEFAULT 'book',
    status library_resource_status NOT NULL DEFAULT 'available',
    quantity INTEGER NOT NULL DEFAULT 1,
    available_quantity INTEGER NOT NULL DEFAULT 1,
    url TEXT, -- For digital resources
    cover_image TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Indexes for library_resources
CREATE INDEX IF NOT EXISTS idx_library_resources_school ON library_resources(school_id);
CREATE INDEX IF NOT EXISTS idx_library_resources_category ON library_resources(category_id);
CREATE INDEX IF NOT EXISTS idx_library_resources_type ON library_resources(type);
CREATE INDEX IF NOT EXISTS idx_library_resources_status ON library_resources(status);

-- Create borrowing_status enum
DO $$ 
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'borrowing_status') THEN
        CREATE TYPE borrowing_status AS ENUM ('active', 'returned', 'overdue', 'lost');
    END IF;
END $$;

-- Create Library Borrowings Table
CREATE TABLE IF NOT EXISTS library_borrowings (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    school_id UUID NOT NULL REFERENCES schools(id) ON DELETE CASCADE,
    resource_id UUID NOT NULL REFERENCES library_resources(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    borrowed_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    due_date TIMESTAMP WITH TIME ZONE NOT NULL,
    returned_at TIMESTAMP WITH TIME ZONE,
    status borrowing_status NOT NULL DEFAULT 'active',
    notes TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Indexes for library_borrowings
CREATE INDEX IF NOT EXISTS idx_library_borrowings_school ON library_borrowings(school_id);
CREATE INDEX IF NOT EXISTS idx_library_borrowings_resource ON library_borrowings(resource_id);
CREATE INDEX IF NOT EXISTS idx_library_borrowings_user ON library_borrowings(user_id);
CREATE INDEX IF NOT EXISTS idx_library_borrowings_status ON library_borrowings(status);

-- Create library_audit_logs table
CREATE TABLE IF NOT EXISTS library_audit_logs (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    school_id UUID NOT NULL REFERENCES schools(id) ON DELETE CASCADE,
    librarian_id UUID NOT NULL REFERENCES users(id),
    action VARCHAR(100) NOT NULL, -- e.g., 'add_resource', 'borrow_item', 'return_item', 'update_resource'
    resource_id UUID REFERENCES library_resources(id) ON DELETE SET NULL,
    details TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Indexes for library_audit_logs
CREATE INDEX IF NOT EXISTS idx_library_audit_logs_school ON library_audit_logs(school_id);
CREATE INDEX IF NOT EXISTS idx_library_audit_logs_librarian ON library_audit_logs(librarian_id);
CREATE INDEX IF NOT EXISTS idx_library_audit_logs_resource ON library_audit_logs(resource_id);
