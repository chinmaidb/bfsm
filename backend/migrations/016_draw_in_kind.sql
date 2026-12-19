-- Support cash or in-kind awards and an optional proof/item image on draw results.

ALTER TABLE draw_results
    ADD COLUMN IF NOT EXISTS award_type TEXT NOT NULL DEFAULT 'cash'
        CHECK (award_type IN ('cash', 'in_kind')),
    ADD COLUMN IF NOT EXISTS award_amount_minor BIGINT
        CHECK (award_amount_minor IS NULL OR award_amount_minor >= 0),
    ADD COLUMN IF NOT EXISTS award_description TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS image_object_key TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS image_file_name TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS image_content_type TEXT NOT NULL DEFAULT '';
