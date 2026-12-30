ALTER TABLE users ADD COLUMN saas INTEGER NOT NULL DEFAULT 0;
ALTER TABLE users ADD COLUMN revision INTEGER NOT NULL DEFAULT 0;
CREATE TABLE organizations (
 id INTEGER PRIMARY KEY, name TEXT NOT NULL, description TEXT NOT NULL DEFAULT '',
 logo TEXT NOT NULL DEFAULT '', created TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ','now'))
);
INSERT INTO organizations(id,name) VALUES(1,'Учебный кабинет');
ALTER TABLE documents ADD COLUMN org INTEGER REFERENCES organizations(id);
UPDATE documents SET org=1;
CREATE INDEX library ON documents(org,id);
CREATE TABLE members (
 org INTEGER NOT NULL REFERENCES organizations(id), user_id INTEGER NOT NULL REFERENCES users(id),
 role TEXT NOT NULL CHECK(role IN ('owner','admin','mentor','employee')),
 active INTEGER NOT NULL DEFAULT 1, department INTEGER, mentor INTEGER,
 PRIMARY KEY(org,user_id), CHECK(role!='owner' OR active=1),
 FOREIGN KEY(org,department) REFERENCES departments(org,id),
 FOREIGN KEY(org,mentor) REFERENCES members(org,user_id)
);
CREATE UNIQUE INDEX one_owner ON members(org) WHERE role='owner';
CREATE INDEX memberships ON members(user_id,active);
CREATE INDEX teams ON members(org,department,active);
CREATE INDEX mentees ON members(org,mentor);
CREATE TABLE departments (
 id INTEGER PRIMARY KEY, org INTEGER NOT NULL REFERENCES organizations(id),
 name TEXT NOT NULL, description TEXT NOT NULL, lead INTEGER, archived INTEGER NOT NULL DEFAULT 0,
 UNIQUE(org,id), UNIQUE(org,name), FOREIGN KEY(org,lead) REFERENCES members(org,user_id)
);
INSERT INTO members(org,user_id,role) SELECT 1,id,role FROM users;
CREATE TRIGGER legacy_member AFTER INSERT ON users WHEN NEW.saas=0 BEGIN
 INSERT INTO members(org,user_id,role) VALUES(1,NEW.id,NEW.role);
END;
CREATE TRIGGER library_scope BEFORE INSERT ON documents WHEN NEW.org IS NULL OR NOT EXISTS
 (SELECT 1 FROM members WHERE org=NEW.org AND user_id=NEW.created_by AND active=1)
 BEGIN SELECT RAISE(ABORT,'invalid library scope'); END;
CREATE TABLE invitations (
 id INTEGER PRIMARY KEY, org INTEGER NOT NULL REFERENCES organizations(id),
 email TEXT NOT NULL, role TEXT NOT NULL CHECK(role IN ('admin','mentor','employee')),
 department INTEGER, digest BLOB NOT NULL UNIQUE, expires INTEGER NOT NULL,
 status TEXT NOT NULL DEFAULT 'pending', FOREIGN KEY(org,department) REFERENCES departments(org,id)
);
CREATE INDEX invite_list ON invitations(org,status);
CREATE TABLE events (
 id INTEGER PRIMARY KEY, org INTEGER NOT NULL, actor INTEGER NOT NULL, action TEXT NOT NULL,
 object INTEGER NOT NULL, created TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ','now')),
 FOREIGN KEY(org,actor) REFERENCES members(org,user_id)
);
CREATE INDEX event_list ON events(org,id);
CREATE TABLE notifications (
 id INTEGER PRIMARY KEY, org INTEGER NOT NULL, user_id INTEGER NOT NULL,
 message TEXT NOT NULL, read INTEGER NOT NULL DEFAULT 0, created TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ','now')),
 FOREIGN KEY(org,user_id) REFERENCES members(org,user_id)
);
CREATE INDEX inbox ON notifications(org,user_id,id);
