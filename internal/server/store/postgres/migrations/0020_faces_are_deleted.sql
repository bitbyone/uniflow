-- A picture the person deletes leaves its personas with their emoji.
ALTER TABLE personas
    DROP CONSTRAINT personas_own_face_fkey,
    ADD CONSTRAINT personas_own_face_fkey FOREIGN KEY (own_face) REFERENCES faces (hash) ON DELETE SET NULL;
