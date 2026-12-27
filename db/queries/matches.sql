-- name: ListUpcomingMatches :many
SELECT m.id,m.title,m.kickoff,m.minutes,m.cost,m.capacity,m.state,m.level,p.name AS pitch,p.city,p.surface,p.indoor,
 p.id AS pitch_id,p.lat,p.lng,(p.photo_key IS NOT NULL) AS has_photo,
 coalesce(pr.name,'Organizer')::text AS organizer,coalesce(m.registration_deadline,m.kickoff) AS deadline,
 m.approval_required,m.arrival_instructions,
 (SELECT count(*) FROM registrations r WHERE r.match_id=m.id AND r.status='confirmed') AS players
FROM matches m JOIN pitches p ON p.id=m.pitch_id LEFT JOIN profiles pr ON pr.user_id=m.organizer
WHERE m.kickoff>now() AND m.state<>'cancelled' ORDER BY m.kickoff LIMIT 100;

-- name: LockMatch :one
SELECT capacity,state FROM matches WHERE id=$1 AND kickoff>now() FOR UPDATE;
