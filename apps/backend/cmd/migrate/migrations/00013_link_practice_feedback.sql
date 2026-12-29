-- +goose Up
ALTER TABLE familyup.advisor_messages
    ADD COLUMN feedback_for uuid,
    ADD CONSTRAINT advisor_message_conversation_source UNIQUE (family_id, conversation_id, source_id),
    ADD CONSTRAINT advisor_feedback_not_self CHECK (source_id <> feedback_for),
    ADD CONSTRAINT advisor_feedback_same_conversation
        FOREIGN KEY (family_id, conversation_id, feedback_for)
        REFERENCES familyup.advisor_messages(family_id, conversation_id, source_id)
        ON DELETE SET NULL (feedback_for);

-- +goose Down
ALTER TABLE familyup.advisor_messages
    DROP COLUMN feedback_for,
    DROP CONSTRAINT advisor_message_conversation_source;
