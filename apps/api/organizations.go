package main

import "net/http"

func canManageOwner(actor, owner string) bool {
	if actor == "" || owner == "" {
		return false
	}
	var allowed bool
	return db.QueryRow("SELECT can_manage_owner($1,$2)", actor, owner).Scan(&allowed) == nil && allowed
}

func organizationRoutes(m *http.ServeMux) {
	m.HandleFunc("/v1/organization", func(w http.ResponseWriter, r *http.Request) {
		id := uid(r)
		if id == "" {
			fail(w, 401, "Sign in required")
			return
		}
		if r.Method == "GET" {
			rows(w, `SELECT o.id::text,o.name,m.role,u.email FROM organization_memberships m
    JOIN organizations o ON o.id=m.organization_id JOIN users u ON u.id=m.user_id
    WHERE o.owner::text=$1 OR m.user_id::text=$1 ORDER BY o.name,u.email`, id)
			return
		}
		if r.Method != "POST" {
			fail(w, 405, "Method not allowed")
			return
		}
		var b struct{ Email, Role, Action, Organization string }
		if !body(r, &b) {
			fail(w, 400, "Invalid request")
			return
		}
		tx, e := db.Begin()
		if e != nil {
			fail(w, 500, "Transaction failed")
			return
		}
		defer tx.Rollback()
		var org string
		if tx.QueryRow("SELECT id::text FROM organizations WHERE id::text=$1 AND owner::text=$2 FOR UPDATE", b.Organization, id).Scan(&org) != nil {
			fail(w, 403, "Organization owner required")
			return
		}
		switch b.Action {
		case "add":
			if b.Role != "organizer" && b.Role != "admin" {
				fail(w, 400, "Invalid membership role")
				return
			}
			res, err := tx.Exec(`INSERT INTO organization_memberships(organization_id,user_id,role)
    SELECT $1,id,$3 FROM users WHERE lower(email)=lower($2) AND role IN ('organizer','admin') AND id::text<>$4
    ON CONFLICT(organization_id,user_id) DO UPDATE SET role=excluded.role`, org, b.Email, b.Role, id)
			if err != nil {
				fail(w, 400, "Membership failed")
				return
			}
			n, _ := res.RowsAffected()
			if n == 0 {
				fail(w, 404, "Approved workspace account not found")
				return
			}
		case "remove":
			if _, e = tx.Exec(`DELETE FROM organization_memberships WHERE organization_id=$1 AND user_id=(SELECT id FROM users WHERE lower(email)=lower($2)) AND role<>'owner'`, org, b.Email); e != nil {
				fail(w, 400, "Membership removal failed")
				return
			}
		default:
			fail(w, 400, "Unknown action")
			return
		}
		if _, e = tx.Exec("INSERT INTO audit(actor,action,detail) VALUES($1,'organization.membership',$2)", id, mustJSON(b)); e != nil || tx.Commit() != nil {
			fail(w, 500, "Commit failed")
			return
		}
		send(w, true)
	})
}
