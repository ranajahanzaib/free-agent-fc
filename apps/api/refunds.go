package main

import (
	"net/http"
	"os"

	stripe "github.com/stripe/stripe-go/v82"
	"github.com/stripe/stripe-go/v82/refund"
)

func refundRoutes(m *http.ServeMux) {
	m.HandleFunc("/v1/reconciliation", func(w http.ResponseWriter, r *http.Request) {
		id := uid(r)
		role := roleOf(id)
		if role != "organizer" && role != "admin" {
			fail(w, 403, "Organizer required")
			return
		}
		rows(w, `SELECT p.id::text,p.match_id::text AS match,p.user_id::text AS user,u.name,m.title,p.amount,p.test_simulated,
   coalesce((SELECT sum(f.amount) FROM refunds f WHERE f.payment_id=p.id AND f.status IN ('succeeded','submitted','pending')),0)::bigint AS refunded
   FROM payments p JOIN matches m ON m.id=p.match_id JOIN profiles u ON u.user_id=p.user_id
   WHERE can_manage_owner($1,m.organizer::text) ORDER BY p.created_at DESC`, id)
	})

	m.HandleFunc("/v1/refund", func(w http.ResponseWriter, r *http.Request) {
		id := uid(r)
		role := roleOf(id)
		if r.Method != "POST" || (role != "organizer" && role != "admin") {
			fail(w, 403, "Organizer required")
			return
		}
		var b struct {
			Match, User, Key, Reason string
			Amount                   int64
		}
		if !body(r, &b) || b.Amount <= 0 || len(b.Key) < 16 || len(b.Key) > 100 || len(b.Reason) < 3 {
			fail(w, 400, "Amount, reason and request key required")
			return
		}
		tx, e := db.Begin()
		if e != nil {
			fail(w, 500, "Transaction failed")
			return
		}
		defer tx.Rollback()
		var payment, intent string
		var amount int64
		var simulated bool
		if tx.QueryRow(`SELECT p.id::text,coalesce(p.intent,''),p.amount,p.test_simulated FROM payments p JOIN matches m ON m.id=p.match_id
    WHERE p.match_id::text=$1 AND p.user_id::text=$2 AND can_manage_owner($3,m.organizer::text) FOR UPDATE OF p`, b.Match, b.User, id).Scan(&payment, &intent, &amount, &simulated) != nil {
			fail(w, 404, "Payment unavailable")
			return
		}
		var refundID, status, existingPayment string
		var existingAmount int64
		err := tx.QueryRow("SELECT id::text,status,payment_id::text,amount FROM refunds WHERE request_key=$1", b.Key).Scan(&refundID, &status, &existingPayment, &existingAmount)
		if err == nil && (existingPayment != payment || existingAmount != b.Amount) {
			fail(w, 409, "Request key already used")
			return
		}
		if err != nil {
			var reserved int64
			if tx.QueryRow("SELECT coalesce(sum(amount),0) FROM refunds WHERE payment_id=$1 AND status<>'failed'", payment).Scan(&reserved) != nil || b.Amount > amount-reserved {
				fail(w, 409, "Refund exceeds remaining payment")
				return
			}
			if tx.QueryRow("INSERT INTO refunds(payment_id,request_key,amount,status,reason) VALUES($1,$2,$3,'pending',$4) RETURNING id::text,status", payment, b.Key, b.Amount, b.Reason).Scan(&refundID, &status) != nil {
				fail(w, 409, "Refund request unavailable")
				return
			}
		}
		if tx.Commit() != nil {
			fail(w, 500, "Commit failed")
			return
		}
		if status == "succeeded" || status == "submitted" {
			send(w, map[string]string{"id": refundID, "status": status})
			return
		}
		provider := ""
		next := "succeeded"
		if !simulated {
			key := os.Getenv("STRIPE_SECRET_KEY")
			if key == "" || intent == "" {
				fail(w, 503, "Stripe unavailable; retry with the same request key")
				return
			}
			params := &stripe.RefundParams{PaymentIntent: stripe.String(intent), Amount: stripe.Int64(b.Amount)}
			params.SetIdempotencyKey("refund-" + refundID)
			result, err := refund.New(params)
			if err != nil {
				fail(w, 502, "Refund pending; retry with the same request key")
				return
			}
			provider = result.ID
			if string(result.Status) != "succeeded" {
				next = "submitted"
			}
		}
		var providerValue any
		if provider != "" {
			providerValue = provider
		}
		if _, e = db.Exec("UPDATE refunds SET status=$1,provider_id=$2 WHERE id=$3", next, providerValue, refundID); e != nil {
			fail(w, 500, "Refund status unavailable")
			return
		}
		db.Exec("INSERT INTO audit(actor,action,detail) VALUES($1,'refund.requested',$2)", id, mustJSON(b))
		send(w, map[string]string{"id": refundID, "status": next})
	})
}
