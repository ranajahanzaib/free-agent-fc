CREATE TABLE organizations (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 owner uuid NOT NULL UNIQUE REFERENCES users,
 name text NOT NULL,
 created_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE organization_memberships (
 organization_id uuid NOT NULL REFERENCES organizations ON DELETE CASCADE,
 user_id uuid NOT NULL REFERENCES users ON DELETE CASCADE,
 role text NOT NULL CHECK(role IN ('owner','admin','organizer')),
 PRIMARY KEY(organization_id,user_id)
);
INSERT INTO organizations(owner,name)
 SELECT id,split_part(email,'@',1)||' workspace' FROM users WHERE role IN ('organizer','admin');
INSERT INTO organization_memberships SELECT id,owner,'owner' FROM organizations;
CREATE FUNCTION provision_organization() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF NEW.role IN ('organizer','admin') THEN
  INSERT INTO organizations(owner,name) VALUES(NEW.id,split_part(NEW.email,'@',1)||' workspace') ON CONFLICT(owner) DO NOTHING;
  INSERT INTO organization_memberships(organization_id,user_id,role)
   SELECT id,NEW.id,'owner' FROM organizations WHERE owner=NEW.id ON CONFLICT DO NOTHING;
 END IF;
 RETURN NEW;
END $$;
CREATE TRIGGER user_organization AFTER INSERT OR UPDATE OF role ON users
 FOR EACH ROW EXECUTE FUNCTION provision_organization();
CREATE FUNCTION can_manage_owner(actor text,target text) RETURNS boolean LANGUAGE sql STABLE AS $$
 SELECT actor=target OR EXISTS(
  SELECT 1 FROM organization_memberships m JOIN organizations o ON o.id=m.organization_id
  WHERE m.user_id::text=actor AND o.owner::text=target AND m.role IN ('owner','admin','organizer')
 )
$$;
