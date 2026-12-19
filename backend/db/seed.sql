-- GalsenAI Data Explorer — local development seed.
--
-- Safe to run repeatedly: every insert uses a deterministic id or natural key
-- with ON CONFLICT DO NOTHING, so existing local edits are never overwritten.
--
-- Local accounts (development only — never reuse these passwords anywhere else):
--   admin@galsenai.sn     / galsenai-local-admin      (role: admin)
--   moderator@galsenai.sn / galsenai-local-moderator  (role: moderator)
--   reviewer@galsenai.sn  / galsenai-local-reviewer   (role: user)
--   reviewer2@galsenai.sn / galsenai-local-reviewer   (role: user)
--
-- Password hashes are Argon2id (v=19, m=65536 KiB, t=3, p=2), generated with
-- golang.org/x/crypto/argon2. See docs/data-model.md for details.

BEGIN;

-- ---------------------------------------------------------------------------
-- Languages
-- ---------------------------------------------------------------------------
INSERT INTO languages (code, name) VALUES
    ('wo',  'Wolof'),
    ('ff',  'Fulfulde'),
    ('srr', 'Serer'),
    ('mnk', 'Mandinka'),
    ('snk', 'Soninke'),
    ('dyo', 'Jola-Fonyi'),
    ('fr',  'French'),
    ('en',  'English')
ON CONFLICT (code) DO NOTHING;

-- ---------------------------------------------------------------------------
-- Users
-- ---------------------------------------------------------------------------
INSERT INTO users (
    id, email, password_hash, display_name, bio, hf_username, role,
    email_verified, email_verified_at, created_at
) VALUES
    (
        '11111111-1111-4111-8111-111111111111',
        'admin@galsenai.sn',
        '$argon2id$v=19$m=65536,t=3,p=2$WL8FPtHCpRQHx99VpwOl8w$0jbp1bkrmKuCx+BY/HuVsSE6V2ZBykoTQE6A4h6EqXY',
        'Aminata Diop',
        'Catalog maintainer at GalsenAI.',
        'aminata-diop',
        'admin',
        true,
        now() - interval '120 days',
        now() - interval '120 days'
    ),
    (
        '22222222-2222-4222-8222-222222222222',
        'moderator@galsenai.sn',
        '$argon2id$v=19$m=65536,t=3,p=2$WL8FPtHCpRQHx99VpwOl8w$P1Q3ppRKjccZlCNUU+BlzBlZ8ZEUps1seV4DxhuAO2I',
        'Mamadou Sarr',
        'Reviews dataset proposals and community reports.',
        'mamadou-sarr',
        'moderator',
        true,
        now() - interval '90 days',
        now() - interval '90 days'
    ),
    (
        '33333333-3333-4333-8333-333333333333',
        'reviewer@galsenai.sn',
        '$argon2id$v=19$m=65536,t=3,p=2$WL8FPtHCpRQHx99VpwOl8w$iH6gitdm4DfXsj19wuFeNhNH4FWaTRUYBWK+UL4nglk',
        'Fatou Ndiaye',
        'Wolof speaker reviewing speech and translation rows.',
        'fatou-ndiaye',
        'user',
        true,
        now() - interval '45 days',
        now() - interval '45 days'
    ),
    (
        '44444444-4444-4444-8444-444444444444',
        'reviewer2@galsenai.sn',
        '$argon2id$v=19$m=65536,t=3,p=2$WL8FPtHCpRQHx99VpwOl8w$iH6gitdm4DfXsj19wuFeNhNH4FWaTRUYBWK+UL4nglk',
        'Ousmane Ba',
        'Fulfulde and Wolof reviewer.',
        'ousmane-ba',
        'user',
        true,
        now() - interval '30 days',
        now() - interval '30 days'
    )
ON CONFLICT (id) DO NOTHING;

-- ---------------------------------------------------------------------------
-- Catalog datasets
-- ---------------------------------------------------------------------------
INSERT INTO datasets (
    id, namespace, name, description, task_categories, languages, modalities,
    license, size_category, size_bytes, downloads, likes, featured, hidden,
    source, review_kind, review_config, auto_review_kind, auto_review_config,
    readme_markdown, tags, revision, last_modified, catalog_updated_at,
    last_synced_at, created_at
) VALUES
    (
        'a0000000-0000-4000-8000-000000000001',
        'galsenai',
        'wolof_tts',
        'Studio-quality Wolof speech clips paired with transcripts for text-to-speech and audio transcription review.',
        ARRAY['text-to-speech'],
        ARRAY['wo'],
        ARRAY['audio', 'text'],
        'cc-by-4.0',
        '10k_100k',
        412000000,
        1840,
        96,
        true,
        false,
        'galsenai',
        'audio_transcription',
        '{"kind":"audio_transcription","audio_column":"audio","prompt_column":null,"response_column":"transcription","label_column":null}'::jsonb,
        'audio_transcription',
        '{"kind":"audio_transcription","audio_column":"audio","prompt_column":null,"response_column":"transcription","label_column":null}'::jsonb,
        '# Wolof TTS corpus

Studio recordings of Wolof sentences with transcripts, released under CC BY 4.0.',
        ARRAY['wolof', 'tts', 'speech'],
        '9f3c2a1b7d4e6f80a1b2c3d4e5f60718',
        now() - interval '2 days',
        now() - interval '6 hours',
        now() - interval '6 hours',
        now() - interval '40 days'
    ),
    (
        'a0000000-0000-4000-8000-000000000002',
        'galsenai',
        'wolof-asr',
        'Read-speech Wolof audio with verbatim transcriptions, collected across urban and rural regions of Senegal.',
        ARRAY['automatic-speech-recognition'],
        ARRAY['wo'],
        ARRAY['audio', 'text'],
        'apache-2.0',
        '100k_1m',
        2450000000,
        3210,
        142,
        true,
        false,
        'galsenai',
        'audio_transcription',
        '{"kind":"audio_transcription","audio_column":"audio","prompt_column":null,"response_column":"transcription","label_column":null}'::jsonb,
        'audio_transcription',
        '{"kind":"audio_transcription","audio_column":"audio","prompt_column":null,"response_column":"transcription","label_column":null}'::jsonb,
        '# Wolof ASR corpus

Large read-speech corpus for Wolof automatic speech recognition.',
        ARRAY['wolof', 'asr', 'speech'],
        '4b8e1c2d3f4a5b6c7d8e9f0011223344',
        now() - interval '1 day',
        now() - interval '6 hours',
        now() - interval '6 hours',
        now() - interval '38 days'
    ),
    (
        'a0000000-0000-4000-8000-000000000003',
        'galsenai',
        'french-wolof-translation',
        'Parallel French–Wolof sentence pairs for machine translation, drawn from public administration and news text.',
        ARRAY['translation'],
        ARRAY['fr', 'wo'],
        ARRAY['text'],
        'cc-by-sa-4.0',
        '10k_100k',
        68000000,
        1290,
        71,
        true,
        false,
        'galsenai',
        'translation',
        '{"kind":"translation","audio_column":null,"prompt_column":"source","response_column":"target","label_column":null}'::jsonb,
        'translation',
        '{"kind":"translation","audio_column":null,"prompt_column":"source","response_column":"target","label_column":null}'::jsonb,
        '# French–Wolof translation pairs

Parallel sentences aligned at the document level and reviewed for terminology.',
        ARRAY['wolof', 'french', 'translation'],
        '7c1d2e3f4a5b6c7d8e9f001122334455',
        now() - interval '4 days',
        now() - interval '6 hours',
        now() - interval '6 hours',
        now() - interval '35 days'
    ),
    (
        'a0000000-0000-4000-8000-000000000004',
        'galsenai',
        'fulfulde-speech-corpus',
        'Fulfulde (Pulaar) speech recordings with orthography-aligned transcripts from community radio broadcasts.',
        ARRAY['automatic-speech-recognition'],
        ARRAY['ff'],
        ARRAY['audio', 'text'],
        'cc-by-4.0',
        '1k_10k',
        94000000,
        540,
        34,
        true,
        false,
        'galsenai',
        'audio_transcription',
        '{"kind":"audio_transcription","audio_column":"audio","prompt_column":null,"response_column":"transcription","label_column":null}'::jsonb,
        'audio_transcription',
        '{"kind":"audio_transcription","audio_column":"audio","prompt_column":null,"response_column":"transcription","label_column":null}'::jsonb,
        '# Fulfulde speech corpus

Community radio recordings transcribed by native speakers.',
        ARRAY['fulfulde', 'pulaar', 'speech'],
        '2a3b4c5d6e7f8091a2b3c4d5e6f70819',
        now() - interval '7 days',
        now() - interval '6 hours',
        now() - interval '6 hours',
        now() - interval '28 days'
    ),
    (
        'a0000000-0000-4000-8000-000000000005',
        'galsenai',
        'serer-text-corpus',
        'Serer news and oral-history transcriptions for language modelling and classification research.',
        ARRAY['text-classification', 'text-generation'],
        ARRAY['srr'],
        ARRAY['text'],
        'mit',
        '1k_10k',
        12000000,
        210,
        18,
        false,
        false,
        'galsenai',
        'none',
        '{"kind":"none","audio_column":null,"prompt_column":null,"response_column":null,"label_column":null}'::jsonb,
        'none',
        '{"kind":"none","audio_column":null,"prompt_column":null,"response_column":null,"label_column":null}'::jsonb,
        '# Serer text corpus

Plain-text Serer documents with topic labels.',
        ARRAY['serer', 'text'],
        '5e6f708192a3b4c5d6e7f8091a2b3c4d',
        now() - interval '9 days',
        now() - interval '6 hours',
        now() - interval '6 hours',
        now() - interval '22 days'
    ),
    (
        'a0000000-0000-4000-8000-000000000006',
        'community',
        'diola-news-headlines',
        'Short Jola-Fonyi news headlines collected from community bulletins, proposed by a local contributor.',
        ARRAY['text-classification'],
        ARRAY['dyo'],
        ARRAY['text'],
        'cc-by-4.0',
        'lt_1k',
        850000,
        95,
        9,
        false,
        false,
        'community',
        'none',
        '{"kind":"none","audio_column":null,"prompt_column":null,"response_column":null,"label_column":null}'::jsonb,
        'none',
        '{"kind":"none","audio_column":null,"prompt_column":null,"response_column":null,"label_column":null}'::jsonb,
        '# Jola-Fonyi news headlines

Community-contributed headlines with topic labels.',
        ARRAY['jola', 'diola', 'news'],
        '1f2e3d4c5b6a798897a6b5c4d3e2f101',
        now() - interval '12 days',
        now() - interval '6 hours',
        now() - interval '6 hours',
        now() - interval '14 days'
    )
ON CONFLICT (namespace, name) DO NOTHING;

-- ---------------------------------------------------------------------------
-- Configs, splits, files
-- ---------------------------------------------------------------------------
INSERT INTO dataset_configs (id, dataset_id, name, features) VALUES
    ('a1000000-0000-4000-8000-000000000001', 'a0000000-0000-4000-8000-000000000001', 'default',
     '[{"name":"audio","dtype":{"type":"Audio"}},{"name":"transcription","dtype":{"type":"Value","dtype":"string"}}]'::jsonb),
    ('a1000000-0000-4000-8000-000000000002', 'a0000000-0000-4000-8000-000000000002', 'default',
     '[{"name":"audio","dtype":{"type":"Audio"}},{"name":"transcription","dtype":{"type":"Value","dtype":"string"}}]'::jsonb),
    ('a1000000-0000-4000-8000-000000000003', 'a0000000-0000-4000-8000-000000000003', 'default',
     '[{"name":"source","dtype":{"type":"Value","dtype":"string"}},{"name":"target","dtype":{"type":"Value","dtype":"string"}}]'::jsonb),
    ('a1000000-0000-4000-8000-000000000004', 'a0000000-0000-4000-8000-000000000004', 'default',
     '[{"name":"audio","dtype":{"type":"Audio"}},{"name":"transcription","dtype":{"type":"Value","dtype":"string"}}]'::jsonb),
    ('a1000000-0000-4000-8000-000000000005', 'a0000000-0000-4000-8000-000000000005', 'default',
     '[{"name":"text","dtype":{"type":"Value","dtype":"string"}},{"name":"label","dtype":{"type":"ClassLabel","names":["society","culture","health"]}}]'::jsonb),
    ('a1000000-0000-4000-8000-000000000006', 'a0000000-0000-4000-8000-000000000006', 'default',
     '[{"name":"text","dtype":{"type":"Value","dtype":"string"}},{"name":"label","dtype":{"type":"ClassLabel","names":["politics","economy","culture"]}}]'::jsonb)
ON CONFLICT (dataset_id, name) DO NOTHING;

INSERT INTO dataset_splits (id, config_id, name, num_examples, num_bytes) VALUES
    ('a2000000-0000-4000-8000-000000000001', 'a1000000-0000-4000-8000-000000000001', 'train', 10000, 344000000),
    ('a2000000-0000-4000-8000-000000000002', 'a1000000-0000-4000-8000-000000000001', 'validation', 1000, 34000000),
    ('a2000000-0000-4000-8000-000000000003', 'a1000000-0000-4000-8000-000000000001', 'test', 1000, 34000000),
    ('a2000000-0000-4000-8000-000000000004', 'a1000000-0000-4000-8000-000000000002', 'train', 180000, 2205000000),
    ('a2000000-0000-4000-8000-000000000005', 'a1000000-0000-4000-8000-000000000002', 'validation', 10000, 122500000),
    ('a2000000-0000-4000-8000-000000000006', 'a1000000-0000-4000-8000-000000000002', 'test', 10000, 122500000),
    ('a2000000-0000-4000-8000-000000000007', 'a1000000-0000-4000-8000-000000000003', 'train', 20000, 56000000),
    ('a2000000-0000-4000-8000-000000000008', 'a1000000-0000-4000-8000-000000000003', 'validation', 2000, 5600000),
    ('a2000000-0000-4000-8000-000000000009', 'a1000000-0000-4000-8000-000000000003', 'test', 2000, 5600000),
    ('a2000000-0000-4000-8000-000000000010', 'a1000000-0000-4000-8000-000000000004', 'train', 4000, 75000000),
    ('a2000000-0000-4000-8000-000000000011', 'a1000000-0000-4000-8000-000000000004', 'validation', 500, 9500000),
    ('a2000000-0000-4000-8000-000000000012', 'a1000000-0000-4000-8000-000000000004', 'test', 500, 9500000),
    ('a2000000-0000-4000-8000-000000000013', 'a1000000-0000-4000-8000-000000000005', 'train', 3500, 10500000),
    ('a2000000-0000-4000-8000-000000000014', 'a1000000-0000-4000-8000-000000000005', 'validation', 500, 1500000),
    ('a2000000-0000-4000-8000-000000000015', 'a1000000-0000-4000-8000-000000000006', 'train', 600, 640000),
    ('a2000000-0000-4000-8000-000000000016', 'a1000000-0000-4000-8000-000000000006', 'test', 200, 210000)
ON CONFLICT (config_id, name) DO NOTHING;

INSERT INTO dataset_files (id, dataset_id, path, size_bytes, lfs) VALUES
    ('a3000000-0000-4000-8000-000000000001', 'a0000000-0000-4000-8000-000000000001', 'data/train-00000-of-00001.parquet', 344000000, true),
    ('a3000000-0000-4000-8000-000000000002', 'a0000000-0000-4000-8000-000000000001', 'data/validation-00000-of-00001.parquet', 34000000, true),
    ('a3000000-0000-4000-8000-000000000003', 'a0000000-0000-4000-8000-000000000002', 'data/train-00000-of-00002.parquet', 1102500000, true),
    ('a3000000-0000-4000-8000-000000000004', 'a0000000-0000-4000-8000-000000000002', 'data/train-00001-of-00002.parquet', 1102500000, true),
    ('a3000000-0000-4000-8000-000000000005', 'a0000000-0000-4000-8000-000000000003', 'data/train-00000-of-00001.parquet', 56000000, true),
    ('a3000000-0000-4000-8000-000000000006', 'a0000000-0000-4000-8000-000000000004', 'data/train-00000-of-00001.parquet', 75000000, true),
    ('a3000000-0000-4000-8000-000000000007', 'a0000000-0000-4000-8000-000000000005', 'data/train-00000-of-00001.parquet', 10500000, true),
    ('a3000000-0000-4000-8000-000000000008', 'a0000000-0000-4000-8000-000000000006', 'data/train-00000-of-00001.parquet', 640000, true)
ON CONFLICT (dataset_id, path) DO NOTHING;

-- Illustrative rolled-up dataset quality for the seeded catalog. The detailed
-- review_votes below cover only a small excerpt of rows.
INSERT INTO dataset_quality (
    dataset_id, revision, reviewed_rows, total_rows, coverage, approval_rate,
    wilson_lower_bound, votes_good, votes_bad, votes_unsure, status
) VALUES
    (
        'a0000000-0000-4000-8000-000000000001', '9f3c2a1b7d4e6f80a1b2c3d4e5f60718',
        2800, 12000, 0.2333333333, 0.909876,
        0.8997, 2948, 292, 140, 'verified'
    ),
    (
        'a0000000-0000-4000-8000-000000000002', '4b8e1c2d3f4a5b6c7d8e9f0011223344',
        8200, 200000, 0.041, 0.918651,
        0.9128, 9260, 820, 180, 'verified'
    ),
    (
        'a0000000-0000-4000-8000-000000000003', '7c1d2e3f4a5b6c7d8e9f001122334455',
        2100, 24000, 0.0875, 0.475,
        0.4512, 760, 840, 400, 'needs_review'
    ),
    (
        'a0000000-0000-4000-8000-000000000004', '2a3b4c5d6e7f8091a2b3c4d5e6f70819',
        0, 5000, 0, NULL, NULL, 0, 0, 0, 'unrated'
    ),
    (
        'a0000000-0000-4000-8000-000000000005', '5e6f708192a3b4c5d6e7f8091a2b3c4d',
        640, 4000, 0.16, 0.476923,
        0.3915, 62, 68, 10, 'disputed'
    ),
    (
        'a0000000-0000-4000-8000-000000000006', '1f2e3d4c5b6a798897a6b5c4d3e2f101',
        0, 800, 0, NULL, NULL, 0, 0, 0, 'unrated'
    )
ON CONFLICT (dataset_id) DO NOTHING;

-- ---------------------------------------------------------------------------
-- Review votes and materialized row quality
-- ---------------------------------------------------------------------------
INSERT INTO review_votes (
    id, user_id, dataset_id, config, split, row_idx, revision, row_hash,
    verdict, issue_tags, comment, created_at
) VALUES
    -- wolof_tts / default / train row 0: 4 good -> verified
    ('d1000000-0000-4000-8000-000000000001', '33333333-3333-4333-8333-333333333333', 'a0000000-0000-4000-8000-000000000001', 'default', 'train', 0, '9f3c2a1b7d4e6f80a1b2c3d4e5f60718', 'aa11bb22cc33dd44ee55ff6600112233445566778899aabbccddeeff00112233', 'good', '{}', 'Clear pronunciation and exact transcript.', now() - interval '5 days'),
    ('d1000000-0000-4000-8000-000000000002', '44444444-4444-4444-8444-444444444444', 'a0000000-0000-4000-8000-000000000001', 'default', 'train', 0, '9f3c2a1b7d4e6f80a1b2c3d4e5f60718', 'aa11bb22cc33dd44ee55ff6600112233445566778899aabbccddeeff00112233', 'good', '{}', NULL, now() - interval '5 days'),
    ('d1000000-0000-4000-8000-000000000003', '22222222-2222-4222-8222-222222222222', 'a0000000-0000-4000-8000-000000000001', 'default', 'train', 0, '9f3c2a1b7d4e6f80a1b2c3d4e5f60718', 'aa11bb22cc33dd44ee55ff6600112233445566778899aabbccddeeff00112233', 'good', '{}', NULL, now() - interval '4 days'),
    ('d1000000-0000-4000-8000-000000000004', '11111111-1111-4111-8111-111111111111', 'a0000000-0000-4000-8000-000000000001', 'default', 'train', 0, '9f3c2a1b7d4e6f80a1b2c3d4e5f60718', 'aa11bb22cc33dd44ee55ff6600112233445566778899aabbccddeeff00112233', 'good', '{}', NULL, now() - interval '4 days'),
    -- wolof_tts row 1: good 1, bad 2 -> needs_review
    ('d1000000-0000-4000-8000-000000000005', '33333333-3333-4333-8333-333333333333', 'a0000000-0000-4000-8000-000000000001', 'default', 'train', 1, '9f3c2a1b7d4e6f80a1b2c3d4e5f60718', 'bb22cc33dd44ee55ff6600112233445566778899aabbccddeeff001122334455', 'bad', ARRAY['spelling'], 'Transcript drops the final consonant.', now() - interval '4 days'),
    ('d1000000-0000-4000-8000-000000000006', '44444444-4444-4444-8444-444444444444', 'a0000000-0000-4000-8000-000000000001', 'default', 'train', 1, '9f3c2a1b7d4e6f80a1b2c3d4e5f60718', 'bb22cc33dd44ee55ff6600112233445566778899aabbccddeeff001122334455', 'bad', ARRAY['cut_off'], 'Audio ends mid-word.', now() - interval '4 days'),
    ('d1000000-0000-4000-8000-000000000007', '22222222-2222-4222-8222-222222222222', 'a0000000-0000-4000-8000-000000000001', 'default', 'train', 1, '9f3c2a1b7d4e6f80a1b2c3d4e5f60718', 'bb22cc33dd44ee55ff6600112233445566778899aabbccddeeff001122334455', 'good', '{}', 'Intelligible despite the clipped ending.', now() - interval '3 days'),
    -- Voided vote: excluded from row_quality, dataset quality, and points.
    ('d1000000-0000-4000-8000-000000000008', '11111111-1111-4111-8111-111111111111', 'a0000000-0000-4000-8000-000000000001', 'default', 'train', 1, '9f3c2a1b7d4e6f80a1b2c3d4e5f60718', 'bb22cc33dd44ee55ff6600112233445566778899aabbccddeeff001122334455', 'bad', ARRAY['noise'], 'Background noise makes this hard to judge.', now() - interval '3 days'),
    -- wolof_tts row 2: good 1, bad 1, unsure 1 -> unrated
    ('d1000000-0000-4000-8000-000000000009', '33333333-3333-4333-8333-333333333333', 'a0000000-0000-4000-8000-000000000001', 'default', 'train', 2, '9f3c2a1b7d4e6f80a1b2c3d4e5f60718', 'cc33dd44ee55ff6600112233445566778899aabbccddeeff0011223344556677', 'good', '{}', NULL, now() - interval '2 days'),
    ('d1000000-0000-4000-8000-000000000010', '44444444-4444-4444-8444-444444444444', 'a0000000-0000-4000-8000-000000000001', 'default', 'train', 2, '9f3c2a1b7d4e6f80a1b2c3d4e5f60718', 'cc33dd44ee55ff6600112233445566778899aabbccddeeff0011223344556677', 'bad', ARRAY['bad_audio'], 'Heavy clipping throughout.', now() - interval '2 days'),
    ('d1000000-0000-4000-8000-000000000011', '22222222-2222-4222-8222-222222222222', 'a0000000-0000-4000-8000-000000000001', 'default', 'train', 2, '9f3c2a1b7d4e6f80a1b2c3d4e5f60718', 'cc33dd44ee55ff6600112233445566778899aabbccddeeff0011223344556677', 'unsure', '{}', 'Cannot tell whether the speaker said the right word.', now() - interval '1 day'),
    -- french-wolof-translation row 0: good 2, bad 2 -> disputed
    ('d1000000-0000-4000-8000-000000000012', '33333333-3333-4333-8333-333333333333', 'a0000000-0000-4000-8000-000000000003', 'default', 'train', 0, '7c1d2e3f4a5b6c7d8e9f001122334455', 'dd44ee55ff6600112233445566778899aabbccddeeff00112233445566778899', 'good', '{}', 'Faithful translation with natural Wolof phrasing.', now() - interval '3 days'),
    ('d1000000-0000-4000-8000-000000000013', '44444444-4444-4444-8444-444444444444', 'a0000000-0000-4000-8000-000000000003', 'default', 'train', 0, '7c1d2e3f4a5b6c7d8e9f001122334455', 'dd44ee55ff6600112233445566778899aabbccddeeff00112233445566778899', 'good', '{}', NULL, now() - interval '3 days'),
    ('d1000000-0000-4000-8000-000000000014', '22222222-2222-4222-8222-222222222222', 'a0000000-0000-4000-8000-000000000003', 'default', 'train', 0, '7c1d2e3f4a5b6c7d8e9f001122334455', 'dd44ee55ff6600112233445566778899aabbccddeeff00112233445566778899', 'bad', ARRAY['wrong_translation'], 'Source and target appear reversed.', now() - interval '2 days'),
    ('d1000000-0000-4000-8000-000000000015', '11111111-1111-4111-8111-111111111111', 'a0000000-0000-4000-8000-000000000003', 'default', 'train', 0, '7c1d2e3f4a5b6c7d8e9f001122334455', 'dd44ee55ff6600112233445566778899aabbccddeeff00112233445566778899', 'bad', ARRAY['wrong_language'], 'The target column is French, not Wolof.', now() - interval '2 days'),
    -- french-wolof-translation row 1: 3 good -> verified
    ('d1000000-0000-4000-8000-000000000016', '33333333-3333-4333-8333-333333333333', 'a0000000-0000-4000-8000-000000000003', 'default', 'train', 1, '7c1d2e3f4a5b6c7d8e9f001122334455', 'ee55ff6600112233445566778899aabbccddeeff00112233445566778899aabb', 'good', '{}', NULL, now() - interval '1 day'),
    ('d1000000-0000-4000-8000-000000000017', '44444444-4444-4444-8444-444444444444', 'a0000000-0000-4000-8000-000000000003', 'default', 'train', 1, '7c1d2e3f4a5b6c7d8e9f001122334455', 'ee55ff6600112233445566778899aabbccddeeff00112233445566778899aabb', 'good', '{}', NULL, now() - interval '1 day'),
    ('d1000000-0000-4000-8000-000000000018', '22222222-2222-4222-8222-222222222222', 'a0000000-0000-4000-8000-000000000003', 'default', 'train', 1, '7c1d2e3f4a5b6c7d8e9f001122334455', 'ee55ff6600112233445566778899aabbccddeeff00112233445566778899aabb', 'good', '{}', NULL, now() - interval '1 day')
ON CONFLICT (user_id, dataset_id, config, split, row_idx, revision) DO NOTHING;

UPDATE review_votes
SET voided_at = now() - interval '1 day',
    void_reason = 'Superseded after moderator check',
    voided_by = '22222222-2222-4222-8222-222222222222'
WHERE id = 'd1000000-0000-4000-8000-000000000008'
  AND voided_at IS NULL;

INSERT INTO row_quality (
    dataset_id, config, split, row_idx, revision, good, bad, unsure
) VALUES
    ('a0000000-0000-4000-8000-000000000001', 'default', 'train', 0, '9f3c2a1b7d4e6f80a1b2c3d4e5f60718', 4, 0, 0),
    ('a0000000-0000-4000-8000-000000000001', 'default', 'train', 1, '9f3c2a1b7d4e6f80a1b2c3d4e5f60718', 1, 2, 0),
    ('a0000000-0000-4000-8000-000000000001', 'default', 'train', 2, '9f3c2a1b7d4e6f80a1b2c3d4e5f60718', 1, 1, 1),
    ('a0000000-0000-4000-8000-000000000003', 'default', 'train', 0, '7c1d2e3f4a5b6c7d8e9f001122334455', 2, 2, 0),
    ('a0000000-0000-4000-8000-000000000003', 'default', 'train', 1, '7c1d2e3f4a5b6c7d8e9f001122334455', 3, 0, 0)
ON CONFLICT (dataset_id, config, split, row_idx, revision) DO NOTHING;

-- ---------------------------------------------------------------------------
-- Submissions and moderation timeline
-- ---------------------------------------------------------------------------
INSERT INTO submissions (
    id, submitter_id, hf_url, hf_repo, title, description, languages,
    task_categories, modalities, license, size_category, contact_email,
    consent, consent_at, status, reviewer_note, reviewed_by, reviewed_at,
    published_dataset_id, created_at, updated_at
) VALUES
    (
        'e0000000-0000-4000-8000-000000000001',
        '33333333-3333-4333-8333-333333333333',
        'https://huggingface.co/datasets/galsenai/mandinka-asr',
        'galsenai/mandinka-asr',
        'Mandinka speech recognition corpus',
        'Read-speech Mandinka recordings with transcriptions, gathered with community radio partners in Casamance.',
        ARRAY['mnk'], ARRAY['automatic-speech-recognition'], ARRAY['audio'],
        'cc-by-4.0', '1k_10k', 'reviewer@galsenai.sn',
        true, now() - interval '2 days', 'pending', NULL, NULL, NULL, NULL,
        now() - interval '2 days', now() - interval '2 days'
    ),
    (
        'e0000000-0000-4000-8000-000000000002',
        '44444444-4444-4444-8444-444444444444',
        'https://huggingface.co/datasets/galsenai/serer-text-corpus',
        'galsenai/serer-text-corpus',
        'Serer text corpus for classification',
        'Serer news and oral-history transcriptions with topic labels, released under the MIT license.',
        ARRAY['srr'], ARRAY['text-classification'], ARRAY['text'],
        'mit', '1k_10k', 'reviewer2@galsenai.sn',
        true, now() - interval '12 days', 'approved',
        'Metadata verified against the Hugging Face snapshot.',
        '11111111-1111-4111-8111-111111111111', now() - interval '5 days',
        'a0000000-0000-4000-8000-000000000005',
        now() - interval '12 days', now() - interval '5 days'
    ),
    (
        'e0000000-0000-4000-8000-000000000003',
        '33333333-3333-4333-8333-333333333333',
        'https://huggingface.co/datasets/community/soninke-lexicon',
        'community/soninke-lexicon',
        'Soninke lexicon and example sentences',
        'A community-compiled Soninke lexicon with example sentences for language learning applications.',
        ARRAY['snk'], ARRAY['text-classification', 'translation'], ARRAY['text'],
        'cc-by-4.0', '1k_10k', 'reviewer@galsenai.sn',
        true, now() - interval '4 days', 'changes_requested',
        'Please add an explicit open license file and confirm the source of the example sentences.',
        '22222222-2222-4222-8222-222222222222', now() - interval '3 days', NULL,
        now() - interval '4 days', now() - interval '3 days'
    ),
    (
        'e0000000-0000-4000-8000-000000000004',
        '44444444-4444-4444-8444-444444444444',
        'https://huggingface.co/datasets/community/unlicensed-clips',
        'community/unlicensed-clips',
        'Unlicensed radio clips',
        'A small collection of radio clips without a stated license or speaker consent documentation.',
        ARRAY['wo'], ARRAY['automatic-speech-recognition'], ARRAY['audio'],
        'unknown', 'lt_1k', 'reviewer2@galsenai.sn',
        true, now() - interval '10 days', 'rejected',
        'No open license or consent documentation was provided; resubmit if that changes.',
        '22222222-2222-4222-8222-222222222222', now() - interval '9 days', NULL,
        now() - interval '10 days', now() - interval '9 days'
    )
ON CONFLICT (id) DO NOTHING;

INSERT INTO submission_events (id, submission_id, from_status, to_status, actor_id, note, created_at) VALUES
    ('e1000000-0000-4000-8000-000000000001', 'e0000000-0000-4000-8000-000000000001', NULL, 'pending', '33333333-3333-4333-8333-333333333333', 'Submitted for review.', now() - interval '2 days'),
    ('e1000000-0000-4000-8000-000000000002', 'e0000000-0000-4000-8000-000000000002', NULL, 'pending', '44444444-4444-4444-8444-444444444444', 'Submitted for review.', now() - interval '12 days'),
    ('e1000000-0000-4000-8000-000000000003', 'e0000000-0000-4000-8000-000000000002', 'pending', 'changes_requested', '22222222-2222-4222-8222-222222222222', 'Please add the license file to the repository.', now() - interval '8 days'),
    ('e1000000-0000-4000-8000-000000000004', 'e0000000-0000-4000-8000-000000000002', 'changes_requested', 'approved', '11111111-1111-4111-8111-111111111111', 'Metadata verified against the Hugging Face snapshot.', now() - interval '5 days'),
    ('e1000000-0000-4000-8000-000000000005', 'e0000000-0000-4000-8000-000000000003', NULL, 'pending', '33333333-3333-4333-8333-333333333333', 'Submitted for review.', now() - interval '4 days'),
    ('e1000000-0000-4000-8000-000000000006', 'e0000000-0000-4000-8000-000000000003', 'pending', 'changes_requested', '22222222-2222-4222-8222-222222222222', 'Please add an explicit open license file and confirm the source of the example sentences.', now() - interval '3 days'),
    ('e1000000-0000-4000-8000-000000000007', 'e0000000-0000-4000-8000-000000000004', NULL, 'pending', '44444444-4444-4444-8444-444444444444', 'Submitted for review.', now() - interval '10 days'),
    ('e1000000-0000-4000-8000-000000000008', 'e0000000-0000-4000-8000-000000000004', 'pending', 'rejected', '22222222-2222-4222-8222-222222222222', 'No open license or consent documentation was provided; resubmit if that changes.', now() - interval '9 days')
ON CONFLICT (id) DO NOTHING;

-- ---------------------------------------------------------------------------
-- Moderation reports
-- ---------------------------------------------------------------------------
INSERT INTO review_reports (
    id, reporter_id, target_type, target_dataset_id, target_config, target_split,
    target_row_idx, target_row_revision, target_review_id, reason, details,
    status, created_at
) VALUES
    (
        'e2000000-0000-4000-8000-000000000001',
        '44444444-4444-4444-8444-444444444444',
        'row',
        'a0000000-0000-4000-8000-000000000003',
        'default',
        'train',
        0,
        '7c1d2e3f4a5b6c7d8e9f001122334455',
        NULL,
        'wrong_translation',
        'The source and target columns look swapped for this row.',
        'open',
        now() - interval '1 day'
    ),
    (
        'e2000000-0000-4000-8000-000000000002',
        '33333333-3333-4333-8333-333333333333',
        'review_comment',
        NULL, NULL, NULL, NULL, NULL,
        'd1000000-0000-4000-8000-000000000014',
        'other',
        'Reviewer comment was questioned by another contributor.',
        'open',
        now() - interval '2 days'
    )
ON CONFLICT (id) DO NOTHING;

UPDATE review_reports
SET status = 'resolved',
    resolution_note = 'Comment reviewed; no policy violation found.',
    resolved_by = '11111111-1111-4111-8111-111111111111',
    resolved_at = now() - interval '1 day'
WHERE id = 'e2000000-0000-4000-8000-000000000002'
  AND status = 'open';

-- ---------------------------------------------------------------------------
-- Contribution ledger
-- ---------------------------------------------------------------------------
-- +1 per counted review vote, derived from the seeded votes.
INSERT INTO contribution_events (
    user_id, event_key, reason, points, review_vote_id, created_at
)
SELECT
    rv.user_id,
    'review:' || rv.id::text,
    'review',
    1,
    rv.id,
    rv.created_at
FROM review_votes rv
WHERE rv.voided_at IS NULL
ON CONFLICT (user_id, event_key) DO NOTHING;

-- +2 bonus for the first review on each row revision.
INSERT INTO contribution_events (
    user_id, event_key, reason, points, review_vote_id, created_at
)
SELECT
    first_vote.user_id,
    'first_review:' || first_vote.dataset_id::text || ':' || first_vote.config || ':' ||
        first_vote.split || ':' || first_vote.row_idx::text || ':' || first_vote.revision,
    'first_review',
    2,
    first_vote.id,
    first_vote.created_at
FROM (
    SELECT DISTINCT ON (rv.dataset_id, rv.config, rv.split, rv.row_idx, rv.revision)
        rv.id, rv.user_id, rv.dataset_id, rv.config, rv.split, rv.row_idx, rv.revision, rv.created_at
    FROM review_votes rv
    WHERE rv.voided_at IS NULL
    ORDER BY rv.dataset_id, rv.config, rv.split, rv.row_idx, rv.revision, rv.created_at ASC, rv.id ASC
) AS first_vote
ON CONFLICT (user_id, event_key) DO NOTHING;

-- +10 for the approved submission.
INSERT INTO contribution_events (
    id, user_id, event_key, reason, points, submission_id, created_at
) VALUES (
    'e3000000-0000-4000-8000-000000000001',
    '44444444-4444-4444-8444-444444444444',
    'submission:e0000000-0000-4000-8000-000000000002',
    'submission_approved',
    10,
    'e0000000-0000-4000-8000-000000000002',
    now() - interval '5 days'
)
ON CONFLICT (user_id, event_key) DO NOTHING;

-- ---------------------------------------------------------------------------
-- Bookmarks, downloads, audit log
-- ---------------------------------------------------------------------------
INSERT INTO bookmarks (user_id, dataset_id, created_at) VALUES
    ('33333333-3333-4333-8333-333333333333', 'a0000000-0000-4000-8000-000000000001', now() - interval '6 days'),
    ('33333333-3333-4333-8333-333333333333', 'a0000000-0000-4000-8000-000000000003', now() - interval '3 days'),
    ('44444444-4444-4444-8444-444444444444', 'a0000000-0000-4000-8000-000000000002', now() - interval '4 days'),
    ('11111111-1111-4111-8111-111111111111', 'a0000000-0000-4000-8000-000000000005', now() - interval '2 days')
ON CONFLICT (user_id, dataset_id) DO NOTHING;

INSERT INTO download_events (id, dataset_id, user_id, config, split, file_path, bytes, created_at) VALUES
    ('e4000000-0000-4000-8000-000000000001', 'a0000000-0000-4000-8000-000000000001', '33333333-3333-4333-8333-333333333333', 'default', 'train', 'data/train-00000-of-00001.parquet', 344000000, now() - interval '5 days'),
    ('e4000000-0000-4000-8000-000000000002', 'a0000000-0000-4000-8000-000000000001', NULL, 'default', 'test', 'data/test-00000-of-00001.parquet', 34000000, now() - interval '3 days'),
    ('e4000000-0000-4000-8000-000000000003', 'a0000000-0000-4000-8000-000000000002', '44444444-4444-4444-8444-444444444444', 'default', 'train', 'data/train-00000-of-00002.parquet', 1102500000, now() - interval '2 days'),
    ('e4000000-0000-4000-8000-000000000004', 'a0000000-0000-4000-8000-000000000003', NULL, 'default', 'train', 'data/train-00000-of-00001.parquet', 56000000, now() - interval '1 day')
ON CONFLICT (id) DO NOTHING;

INSERT INTO audit_log (id, actor_id, action, target_type, target_id, reason, before, after, request_id, created_at) VALUES
    (
        'e5000000-0000-4000-8000-000000000001',
        '11111111-1111-4111-8111-111111111111',
        'submission.approve',
        'submission',
        'e0000000-0000-4000-8000-000000000002',
        'Metadata verified against the Hugging Face snapshot.',
        '{"status":"changes_requested"}'::jsonb,
        '{"status":"approved","published_dataset_id":"a0000000-0000-4000-8000-000000000005"}'::jsonb,
        'seed-request-001',
        now() - interval '5 days'
    ),
    (
        'e5000000-0000-4000-8000-000000000002',
        '22222222-2222-4222-8222-222222222222',
        'submission.request_changes',
        'submission',
        'e0000000-0000-4000-8000-000000000003',
        'Please add an explicit open license file and confirm the source of the example sentences.',
        '{"status":"pending"}'::jsonb,
        '{"status":"changes_requested"}'::jsonb,
        'seed-request-002',
        now() - interval '3 days'
    ),
    (
        'e5000000-0000-4000-8000-000000000003',
        '22222222-2222-4222-8222-222222222222',
        'review_vote.void',
        'review_vote',
        'd1000000-0000-4000-8000-000000000008',
        'Superseded after moderator check',
        '{"voided_at":null}'::jsonb,
        '{"voided_at":"set","voided_by":"22222222-2222-4222-8222-222222222222"}'::jsonb,
        'seed-request-003',
        now() - interval '1 day'
    ),
    (
        'e5000000-0000-4000-8000-000000000004',
        '11111111-1111-4111-8111-111111111111',
        'dataset.feature',
        'dataset',
        'a0000000-0000-4000-8000-000000000001',
        'Featured on the landing page.',
        '{"featured":false}'::jsonb,
        '{"featured":true}'::jsonb,
        'seed-request-004',
        now() - interval '4 days'
    )
ON CONFLICT (id) DO NOTHING;

COMMIT;
