-- Non-destructive: existing accounts keep their rows and get empty names until they set them in account settings.
ALTER TABLE users
    ADD COLUMN first_name TEXT NOT NULL DEFAULT '',
    ADD COLUMN last_name  TEXT NOT NULL DEFAULT '';
