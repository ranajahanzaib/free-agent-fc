-- Fictional demonstration records. Run only in a development database.
CREATE EXTENSION IF NOT EXISTS pgcrypto;
INSERT INTO users(email,password,role,verified)
SELECT email,crypt('DemoPassword123!',gen_salt('bf')),role,true FROM (VALUES
('player@demo.local','player'),('captain@demo.local','player'),('organizer@demo.local','organizer'),('league@demo.local','admin'),('referee@demo.local','player')) a(email,role)
ON CONFLICT(email) DO NOTHING;
INSERT INTO users(email,password,verified)
SELECT 'player'||n||'@demo.local',crypt('DemoPassword123!',gen_salt('bf')),true FROM generate_series(1,245)n ON CONFLICT(email) DO NOTHING;
INSERT INTO profiles(user_id,name,city,skill,adult,positions,keeper,referee,kit)
SELECT id,split_part(email,'@',1),coalesce(nullif(current_setting('freeagent.city',true),''),'London'),1+length(email)%5,true,ARRAY[(ARRAY['GK','DEF','MID','FWD'])[1+length(email)%4]],length(email)%4=0,role='organizer',true FROM users ON CONFLICT DO NOTHING;
INSERT INTO pitches(name,city,address,lat,lng,surface,indoor,hourly,organization_id)
SELECT name,coalesce(nullif(current_setting('freeagent.city',true),''),'London'),name||', '||coalesce(nullif(current_setting('freeagent.city',true),''),'London'),51.48+n*.005,-.16+n*.004,'3G artificial',false,9800,
 (SELECT o.id FROM organizations o JOIN users u ON u.id=o.owner WHERE u.email='organizer@demo.local')
 FROM unnest(ARRAY['Riverside Sports Ground','North Park Pitches','Hackney Marsh Field','Southbank 3G','Victoria Sports Park','Canal Side Pitch','Eastfield Arena','West Park Ground','Greenwich Fields','Clapham Sports Centre','Regent Pitch','Park Lane Ground']) WITH ORDINALITY a(name,n);
INSERT INTO matches(organizer,pitch_id,title,kickoff,minutes,cost)
SELECT (SELECT id FROM users WHERE email='organizer@demo.local'),(SELECT id FROM pitches ORDER BY name OFFSET ((n-1)%12) LIMIT 1),(ARRAY['Evening seven-a-side','Weekend kickabout','Community 7s','Competitive evening 7s'])[1+(n%4)],date_trunc('day',now())+(n+1)*interval '1 day'+interval '18 hours',90,1000 FROM generate_series(1,20)n;
UPDATE matches SET recurrence_id=md5(title)::uuid WHERE title IN ('Evening seven-a-side','Community 7s');
INSERT INTO registrations(match_id,user_id)
SELECT m.id,u.id FROM (SELECT id,row_number() OVER(ORDER BY kickoff) n FROM matches) m CROSS JOIN (SELECT id,row_number() OVER(ORDER BY email) n FROM users WHERE email LIKE 'player%@demo.local') u WHERE u.n<=5+(m.n%9);
INSERT INTO leagues(name,owner,starts) VALUES ('London Community League',(SELECT id FROM users WHERE email='league@demo.local'),current_date+14);

-- Historical participation and operational inventory.
WITH history AS (
 INSERT INTO matches(organizer,pitch_id,title,kickoff,minutes,cost,state)
 SELECT (SELECT id FROM users WHERE email='organizer@demo.local'),
 (SELECT id FROM pitches ORDER BY name OFFSET ((n-1)%12) LIMIT 1),
 'Community 7s history '||n,now()-n*interval '7 days',90,1000,'completed'
 FROM generate_series(1,8)n RETURNING id
)
INSERT INTO registrations(match_id,user_id,attendance,payment)
SELECT h.id,u.id,CASE WHEN (row_number() OVER(PARTITION BY h.id ORDER BY u.email))%17=0 THEN 'no_show'
 WHEN (row_number() OVER(PARTITION BY h.id ORDER BY u.email))%11=0 THEN 'late' ELSE 'attended' END,'test_paid'
FROM history h CROSS JOIN (SELECT id,email FROM users WHERE email LIKE 'player%@demo.local' ORDER BY email LIMIT 14) u;

UPDATE profiles SET referee=true WHERE user_id=(SELECT id FROM users WHERE email='referee@demo.local');
UPDATE profiles p SET available_for_games=true,availability=CASE WHEN n%3=0 THEN 'Weekends' WHEN n%3=1 THEN 'Weekday evenings' ELSE 'Flexible' END,
 skill=1+(n%5)::int,positions=ARRAY[(ARRAY['GK','DEF','MID','FWD'])[1+(n%4)::int]],
 keeper=n%4=0 FROM (SELECT user_id,row_number() OVER(ORDER BY name) n FROM profiles) x WHERE p.user_id=x.user_id;
INSERT INTO equipment(name,organization_id)
SELECT name,(SELECT o.id FROM organizations o JOIN users u ON u.id=o.owner WHERE u.email='organizer@demo.local')
FROM unnest(ARRAY['Football 1','Football 2','Bibs','Cones','Goalkeeper gloves','First-aid kit']) name;
INSERT INTO match_roles(match_id,kind,user_id,accepted)
SELECT m.id,'referee',(SELECT id FROM users WHERE email='referee@demo.local'),true FROM matches m WHERE m.state='open' ORDER BY m.kickoff LIMIT 4;
INSERT INTO divisions(league_id,name,starts,ends)
SELECT l.id,'Division '||n,current_date-14,current_date+42 FROM leagues l CROSS JOIN generate_series(1,4)n WHERE l.name='London Community League';
INSERT INTO league_teams(league_id,division_id,name,confirmed)
SELECT d.league_id,d.id,'Community '||d.name||' Team '||n,true FROM divisions d CROSS JOIN generate_series(1,4)n;
INSERT INTO team_roster(team_id,user_id)
SELECT t.id,u.id FROM (SELECT id,division_id,row_number() OVER(PARTITION BY division_id ORDER BY name) n FROM league_teams) t
JOIN (SELECT id,row_number() OVER(ORDER BY email) n FROM users WHERE email LIKE 'player%@demo.local') u ON u.n BETWEEN (t.n-1)*7+1 AND t.n*7;
WITH d AS (SELECT id,row_number() OVER(ORDER BY name) n FROM divisions)
INSERT INTO division_slots(division_id,pitch_id,starts,ends,referee_id)
SELECT d.id,p.id,
 date_trunc('day',now())+(CASE WHEN d.n=1 AND s.n<=2 THEN -s.n*3 ELSE s.n*3 END)*interval '1 day'+(14+d.n*2)*interval '1 hour',
 date_trunc('day',now())+(CASE WHEN d.n=1 AND s.n<=2 THEN -s.n*3 ELSE s.n*3 END)*interval '1 day'+(14+d.n*2)*interval '1 hour'+interval '90 minutes',
 (SELECT id FROM users WHERE email='referee@demo.local')
FROM d CROSS JOIN generate_series(1,6) s(n) CROSS JOIN LATERAL (SELECT id FROM pitches ORDER BY name OFFSET (d.n-1) LIMIT 1) p;
WITH d AS (SELECT id,league_id FROM divisions WHERE name='Division 1' LIMIT 1),
 teams AS (SELECT t.id,row_number() OVER(ORDER BY t.name) n FROM league_teams t JOIN d ON t.division_id=d.id),
 pairs(h,a,round) AS (VALUES (1,4,1),(2,3,1),(1,3,2),(2,4,2),(1,2,3),(3,4,3)),
 slots AS (SELECT s.id,row_number() OVER(ORDER BY s.starts) n FROM division_slots s JOIN d ON d.id=s.division_id),
 games AS (SELECT h.id home,a.id away,p.round,row_number() OVER(ORDER BY p.round,p.h) n FROM pairs p JOIN teams h ON h.n=p.h JOIN teams a ON a.n=p.a)
INSERT INTO fixtures(league_id,division_id,home,away,round,slot_id,published,home_score,away_score)
SELECT d.league_id,d.id,g.home,g.away,g.round,s.id,true,CASE WHEN g.n<=2 THEN 2 END,CASE WHEN g.n<=2 THEN 1 END
FROM d CROSS JOIN games g JOIN slots s ON s.n=g.n;
INSERT INTO payments(match_id,user_id,amount,test_simulated)
SELECT r.match_id,r.user_id,m.cost,true FROM registrations r JOIN matches m ON m.id=r.match_id WHERE r.payment='test_paid';
