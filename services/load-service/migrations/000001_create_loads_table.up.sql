CREATE TABLE IF NOT EXISTS loads (
    id UUID PRIMARY KEY,

    origin_unit TEXT,
    origin_street TEXT,
    origin_barangay TEXT,
    origin_city TEXT,
    origin_province TEXT,
    origin_ZIP_code TEXT,
    origin_latitude DOUBLE PRECISION,
    origin_longitude DOUBLE PRECISION,

    destination_unit TEXT,
    destination_street TEXT,
    destination_barangay TEXT,
    destination_city TEXT,
    destination_province TEXT,
    destination_ZIP_code TEXT,
    destination_latitude DOUBLE PRECISION,
    destination_longitude DOUBLE PRECISION,

    weight INTEGER,
    price DOUBLE PRECISION,
    dimension DOUBLE PRECISION,
    pickup_time TIMESTAMPTZ,
    delivery_time TIMESTAMPTZ,

    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    is_active BOOLEAN DEFAULT TRUE
)