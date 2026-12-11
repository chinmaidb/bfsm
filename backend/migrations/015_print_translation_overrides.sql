CREATE TABLE print_translation_overrides (
    message_key TEXT PRIMARY KEY,
    kannada_text TEXT NOT NULL CHECK (char_length(kannada_text) <= 500),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_by UUID REFERENCES app_users(id) ON DELETE SET NULL
);
