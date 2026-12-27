ALTER TABLE equipment ADD COLUMN organization_id uuid REFERENCES organizations;
CREATE INDEX equipment_organization ON equipment(organization_id);
