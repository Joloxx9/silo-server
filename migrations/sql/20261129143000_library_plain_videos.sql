-- +goose Up
-- plain_videos turns a library into a list of plain videos: every file is its
-- own unmatched item titled from its file name, and no metadata provider is
-- asked about it. Off keeps the normal scanner and matcher path.
ALTER TABLE public.media_folders
    ADD COLUMN IF NOT EXISTS plain_videos boolean NOT NULL DEFAULT false;

-- +goose Down
ALTER TABLE public.media_folders DROP COLUMN IF EXISTS plain_videos;
