ALTER TABLE api_keys
    ADD COLUMN IF NOT EXISTS note VARCHAR(200) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS color VARCHAR(16) NOT NULL DEFAULT '';

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'api_keys_note_length_check'
          AND conrelid = 'api_keys'::regclass
    ) THEN
        ALTER TABLE api_keys
            ADD CONSTRAINT api_keys_note_length_check
            CHECK (char_length(note) <= 200);
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'api_keys_color_format_check'
          AND conrelid = 'api_keys'::regclass
    ) THEN
        ALTER TABLE api_keys
            ADD CONSTRAINT api_keys_color_format_check
            CHECK (
                color = ''
                OR color IN (
                    'blue', 'green', 'purple', 'orange', 'pink', 'slate',
                    'red', 'amber', 'cyan', 'teal', 'indigo', 'yellow'
                )
                OR color ~ '^#[0-9A-Fa-f]{6}$'
            );
    END IF;
END $$;
