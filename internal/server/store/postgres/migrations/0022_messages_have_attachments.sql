-- A message has any number of attachments: a person sends several files
-- with one (ADR 0035). One that no message has was never seen by anyone.
ALTER TABLE attachments ADD COLUMN message_id bigint REFERENCES messages;
UPDATE attachments a SET message_id = m.id FROM messages m WHERE m.attachment_id = a.id;
DELETE FROM attachments WHERE message_id IS NULL;
ALTER TABLE attachments ALTER COLUMN message_id SET NOT NULL;
CREATE INDEX attachments_message ON attachments (message_id);
ALTER TABLE messages DROP COLUMN attachment_id;
