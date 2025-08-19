CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TYPE level AS ENUM ('a1', 'a2', 'b1', 'b2', 'c1', 'c2');

CREATE TYPE access AS ENUM ('owner', 'editor', 'viewer');

CREATE TYPE word_type AS ENUM (
    'noun',
    'verb',
    'adjective',
    'adverb',
    'conjunction',
    'idiom',
    'collocation',
    'phrasal verb',
    'expression'
);

CREATE TABLE classrooms (
    uuid UUID NOT NULL DEFAULT gen_random_uuid () PRIMARY KEY,
    name VARCHAR(50) NOT NULL,
    level level NOT NULL DEFAULT 'a1',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE classroom_participants (
    classroom_uuid UUID NOT NULL REFERENCES classrooms (uuid) ON DELETE CASCADE,
    participant_uuid UUID NOT NULL,
    PRIMARY KEY (classroom_uuid, participant_uuid),
    access_type access NOT NULL DEFAULT 'editor',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE classroom_invitations (
    invitation_uuid UUID NOT NULL DEFAULT gen_random_uuid () PRIMARY KEY,
    classroom_uuid UUID NOT NULL REFERENCES classrooms (uuid) ON DELETE CASCADE,
    sender_uuid UUID NOT NULL,
    receiver_uuid UUID NOT NULL,
    access_type access NOT NULL DEFAULT 'editor',
    telegram_chat_id BIGINT NULL UNIQUE,
    telegram_message_id INTEGER NULL UNIQUE,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (classroom_uuid, sender_uuid, receiver_uuid),
    CHECK (access_type IN ('editor', 'viewer'))
);

CREATE TABLE modules (
    uuid UUID NOT NULL DEFAULT gen_random_uuid () PRIMARY KEY,
    classroom_uuid UUID NOT NULL REFERENCES classrooms (uuid) ON DELETE CASCADE,
    name VARCHAR(50) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (classroom_uuid, name)
);

CREATE TABLE words (
    uuid UUID NOT NULL DEFAULT gen_random_uuid () PRIMARY KEY,
    module_uuid UUID NOT NULL REFERENCES modules (uuid) ON DELETE CASCADE,
    word VARCHAR(60) NOT NULL,
    example VARCHAR(500),
    definition VARCHAR(300),
    type word_type DEFAULT 'noun' NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);
