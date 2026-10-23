-- Library Categories
CREATE TABLE IF NOT EXISTS library_categories (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    school_id UUID NOT NULL REFERENCES schools(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(school_id, name)
);

-- Library Enums (Late initialization for specialized module)
DO $$ 
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'library_resource_type') THEN
        CREATE TYPE library_resource_type AS ENUM ('book', 'pdf', 'ebook', 'past_question', 'reference_material', 'other');
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'library_resource_status') THEN
        CREATE TYPE library_resource_status AS ENUM ('available', 'borrowed', 'reserved', 'archived', 'lost', 'damaged');
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'borrowing_status') THEN
        CREATE TYPE borrowing_status AS ENUM ('active', 'returned', 'overdue', 'lost');
    END IF;
END $$;

-- Library Resources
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
    url TEXT,
    cover_image TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Library Borrowings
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

-- Library Audit Logs
CREATE TABLE IF NOT EXISTS library_audit_logs (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    school_id UUID NOT NULL REFERENCES schools(id) ON DELETE CASCADE,
    librarian_id UUID NOT NULL REFERENCES users(id),
    action VARCHAR(100) NOT NULL,
    resource_id UUID REFERENCES library_resources(id) ON DELETE SET NULL,
    details TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Indexes for Library
CREATE INDEX IF NOT EXISTS idx_library_resources_school ON library_resources(school_id);
CREATE INDEX IF NOT EXISTS idx_library_borrowings_school ON library_borrowings(school_id);
CREATE INDEX IF NOT EXISTS idx_library_borrowings_user ON library_borrowings(user_id);
