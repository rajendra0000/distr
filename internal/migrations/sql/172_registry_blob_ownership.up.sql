-- Which organization has uploaded which blob. A manifest may only reference blobs its
-- organization possesses; before this table existed, any digest could be named and the
-- resulting ArtifactVersionPart row forged the association the blob read authorization
-- relies on (GHSA-82q6-p4x6-j844).
CREATE TABLE ArtifactBlob (
  organization_id UUID NOT NULL REFERENCES Organization (id) ON DELETE CASCADE,
  digest TEXT NOT NULL, --- "sha256:..."
  size BIGINT NOT NULL,
  created_at TIMESTAMP NOT NULL DEFAULT now(),
  PRIMARY KEY (organization_id, digest)
);

CREATE INDEX ArtifactBlob_digest ON ArtifactBlob (digest);

-- Every digest an organization's versions already reference counts as possessed, exactly as
-- the read authorization treated it before this table existed.
INSERT INTO ArtifactBlob (organization_id, digest, size)
  SELECT a.organization_id, avp.artifact_blob_digest, max(avp.artifact_blob_size)
  FROM ArtifactVersionPart avp
  JOIN ArtifactVersion av ON av.id = avp.artifact_version_id
  JOIN Artifact a ON a.id = av.artifact_id
  GROUP BY a.organization_id, avp.artifact_blob_digest;
