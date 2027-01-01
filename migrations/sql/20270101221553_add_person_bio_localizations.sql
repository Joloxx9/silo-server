-- +goose Up
-- One biography per person and language other than English, which people.bio
-- is stored in. Filled when a viewer opens the person: with the provider's own
-- text, or an AI translation of people.bio. base_hash names the people.bio the
-- row was made for, so a changed biography is looked up again. An empty bio is
-- a lookup in progress or one that found nothing; retry_at is when the next
-- may start. Derived; left out of backups.
CREATE TABLE public.person_bio_localizations (
    person_id  bigint      NOT NULL REFERENCES public.people (id) ON DELETE CASCADE,
    language   text        NOT NULL,
    bio        text        NOT NULL DEFAULT '',
    source     text        NOT NULL DEFAULT '' CHECK (source IN ('', 'provider', 'ai')),
    base_hash  text        NOT NULL,
    retry_at   timestamptz NOT NULL,
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (person_id, language)
);

-- +goose Down
DROP TABLE IF EXISTS public.person_bio_localizations;
