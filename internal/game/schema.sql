CREATE TABLE IF NOT EXISTS colonies (
 guild text PRIMARY KEY, channel text NOT NULL, locale text NOT NULL,
 next_spawn timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE IF NOT EXISTS cats (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 seed bigint NOT NULL, guild text NOT NULL, owner_id text,
 expires timestamptz NOT NULL DEFAULT now()+interval '3 minutes',
 hat int NOT NULL DEFAULT 0, trips int NOT NULL DEFAULT 0,
 pets int NOT NULL DEFAULT 0, away_until timestamptz, origin text
);
CREATE INDEX IF NOT EXISTS by_owner ON cats(owner_id,id);
CREATE INDEX IF NOT EXISTS away ON cats(away_until);
CREATE INDEX IF NOT EXISTS stray_expiring_cats ON cats(expires) WHERE owner_id IS NULL;
CREATE INDEX IF NOT EXISTS stray_top_pets ON cats(pets DESC,id) WHERE pets>0;
CREATE INDEX IF NOT EXISTS stray_next_spawn ON colonies(next_spawn);
CREATE TABLE IF NOT EXISTS attempts (
 cat bigint REFERENCES cats ON DELETE CASCADE, player text, PRIMARY KEY(cat,player)
);
CREATE TABLE IF NOT EXISTS visits (
 cat bigint REFERENCES cats ON DELETE CASCADE, trip int, guild text, player text,
 PRIMARY KEY(cat,trip,player)
);
ALTER TABLE cats ADD COLUMN IF NOT EXISTS mother bigint, ADD COLUMN IF NOT EXISTS father bigint,
 ADD COLUMN IF NOT EXISTS born timestamptz NOT NULL DEFAULT now(),
 ADD COLUMN IF NOT EXISTS breed_after timestamptz, ADD COLUMN IF NOT EXISTS special int NOT NULL DEFAULT 0,
 ADD COLUMN IF NOT EXISTS revision int NOT NULL DEFAULT 0, ADD COLUMN IF NOT EXISTS event int DEFAULT 0;
CREATE TABLE IF NOT EXISTS players(
 uid text PRIMARY KEY, fish bigint NOT NULL DEFAULT 0 CHECK(fish>=0),
 gems bigint NOT NULL DEFAULT 0 CHECK(gems>=0), daily_at timestamptz, streak int NOT NULL DEFAULT 0,
 title int NOT NULL DEFAULT 0, room int NOT NULL DEFAULT 0
);
CREATE TABLE IF NOT EXISTS ownership(
 id bigserial PRIMARY KEY, cat bigint REFERENCES cats ON DELETE CASCADE, uid text NOT NULL,
 acquired timestamptz DEFAULT now(), rev int, UNIQUE(cat,rev)
);
CREATE INDEX IF NOT EXISTS owned_by ON ownership(uid,cat);
INSERT INTO ownership(cat,uid,rev) SELECT id,owner_id,revision FROM cats WHERE owner_id IS NOT NULL ON CONFLICT DO NOTHING;
CREATE OR REPLACE FUNCTION stray_owner() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF NEW.owner_id IS NOT NULL AND (TG_OP='INSERT' OR OLD.owner_id IS DISTINCT FROM NEW.owner_id) THEN
 INSERT INTO ownership(cat,uid,rev) VALUES(NEW.id,NEW.owner_id,NEW.revision);
 INSERT INTO players(uid,fish) VALUES(NEW.owner_id,CASE WHEN NEW.revision=0 THEN 25 ELSE 0 END)
 ON CONFLICT(uid) DO UPDATE SET fish=players.fish+excluded.fish;
 END IF;
 RETURN NEW;
END $$;
DROP TRIGGER IF EXISTS stray_acquire ON cats;
CREATE TRIGGER stray_acquire AFTER INSERT OR UPDATE OF owner_id ON cats FOR EACH ROW EXECUTE FUNCTION stray_owner();
CREATE TABLE IF NOT EXISTS inventory(uid text, item int, qty int NOT NULL CHECK(qty>=0), PRIMARY KEY(uid,item));
CREATE TABLE IF NOT EXISTS awards(uid text, badge int, PRIMARY KEY(uid,badge));
CREATE TABLE IF NOT EXISTS likes(uid text, visitor text, PRIMARY KEY(uid,visitor));
CREATE TABLE IF NOT EXISTS offers(
 id bigserial PRIMARY KEY, kind text NOT NULL, sender text NOT NULL, recipient text NOT NULL,
 a bigint NOT NULL,b bigint NOT NULL,ra int NOT NULL, rb int NOT NULL, guild text NOT NULL, ends timestamptz DEFAULT now()+interval '1 day'
);
CREATE TABLE IF NOT EXISTS lots(
 id bigserial PRIMARY KEY, seller text NOT NULL, cat bigint, item int, price bigint NOT NULL CHECK(price>0),
 auction boolean NOT NULL, bidder text, ends timestamptz NOT NULL, closed boolean DEFAULT false,
 CHECK ((cat IS NULL)<>(item IS NULL))
);
CREATE UNIQUE INDEX IF NOT EXISTS listed_cat ON lots(cat) WHERE NOT closed;
CREATE INDEX IF NOT EXISTS stray_due_lots ON lots(ends) WHERE NOT closed;
CREATE TABLE IF NOT EXISTS stars(uid text, lot bigint REFERENCES lots ON DELETE CASCADE, PRIMARY KEY(uid,lot));
CREATE TABLE IF NOT EXISTS trips_out(id bigserial PRIMARY KEY, uid text, team bigint[] NOT NULL, zone int, ends timestamptz, claimed boolean DEFAULT false);
CREATE INDEX IF NOT EXISTS pending_trips ON trips_out(uid) WHERE NOT claimed;
CREATE TABLE IF NOT EXISTS photos(id bigserial PRIMARY KEY, uid text, seed bigint, hat int, scene int, buddy bigint, created timestamptz DEFAULT now());
CREATE TABLE IF NOT EXISTS friendships(a bigint,b bigint, score int DEFAULT 1, PRIMARY KEY(a,b));
CREATE TABLE IF NOT EXISTS mail(id bigserial PRIMARY KEY, sender text, recipient text, card int, amount int DEFAULT 0, deliver timestamptz DEFAULT now(), opened boolean DEFAULT false);
CREATE TABLE IF NOT EXISTS shelters(guild text PRIMARY KEY, points int DEFAULT 0);
CREATE TABLE IF NOT EXISTS votes(guild text, week date, uid text, cat bigint, PRIMARY KEY(guild,week,uid));
CREATE TABLE IF NOT EXISTS rescues(guild text, slot bigint, uid text, PRIMARY KEY(guild,slot,uid));
CREATE TABLE IF NOT EXISTS legends(num int PRIMARY KEY, holder text, until_at timestamptz);
CREATE TABLE IF NOT EXISTS legend_log(id bigserial PRIMARY KEY, num int, uid text, taken timestamptz DEFAULT now());
CREATE TABLE IF NOT EXISTS feed(id bigserial PRIMARY KEY, kind int, ref bigint, amount bigint, created timestamptz DEFAULT now());
CREATE TABLE IF NOT EXISTS errands(uid text, day date, kind int, PRIMARY KEY(uid,day,kind));
