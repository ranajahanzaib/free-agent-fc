ALTER TABLE pitches ADD COLUMN organization_id uuid REFERENCES organizations;
ALTER TABLE reservations ADD COLUMN external_reference text NOT NULL DEFAULT '';
CREATE INDEX pitches_organization ON pitches(organization_id);
