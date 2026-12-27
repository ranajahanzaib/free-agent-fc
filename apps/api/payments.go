package main

import (
	"encoding/json"
	"io"
	"net/http"
	"os"

	stripe "github.com/stripe/stripe-go/v82"
	"github.com/stripe/stripe-go/v82/checkout/session"
	"github.com/stripe/stripe-go/v82/webhook"
)

func paymentRoutes(m *http.ServeMux) {
	stripe.Key = os.Getenv("STRIPE_SECRET_KEY")
	refundRoutes(m)
	m.HandleFunc("/v1/receipt", func(w http.ResponseWriter, r *http.Request) {
		id := uid(r)
		if id == "" {
			fail(w, 401, "Sign in required")
			return
		}
		rows(w, `SELECT p.id::text,m.title,p.amount,p.currency,p.created_at,p.test_simulated,
		 coalesce((SELECT sum(f.amount) FROM refunds f WHERE f.payment_id=p.id AND f.status='succeeded'),0)::bigint AS refunded
		 FROM payments p JOIN matches m ON m.id=p.match_id WHERE p.match_id::text=$1 AND p.user_id::text=$2`, r.URL.Query().Get("match"), id)
	})
	m.HandleFunc("/v1/checkout", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			fail(w, 405, "Method not allowed")
			return
		}
		id := uid(r)
		if id == "" {
			fail(w, 401, "Sign in required")
			return
		}
		var b struct{ Match string }
		if !body(r, &b) {
			fail(w, 400, "Invalid request")
			return
		}
		var cost int
		var title string
		if db.QueryRow("SELECT coalesce(r.charge,m.cost),m.title FROM matches m JOIN registrations r ON r.match_id=m.id WHERE m.id::text=$1 AND r.user_id::text=$2 AND r.status='confirmed' AND r.payment='unpaid' AND m.state IN ('open','closed','assigned','payment_pending') AND coalesce(m.payment_deadline,m.kickoff)>now()", b.Match, id).Scan(&cost, &title) != nil {
			fail(w, 409, "No payable registration")
			return
		}
		if cost == 0 {
			fail(w, 400, "No payment required")
			return
		}
		key := os.Getenv("STRIPE_SECRET_KEY")
		if key == "" {
			fail(w, 503, "Stripe test credentials are not configured")
			return
		}
		origin := os.Getenv("WEB_ORIGIN")
		params := &stripe.CheckoutSessionParams{Mode: stripe.String("payment"), SuccessURL: stripe.String(origin + "/?view=Payments"), CancelURL: stripe.String(origin + "/?view=Payments"), LineItems: []*stripe.CheckoutSessionLineItemParams{{Quantity: stripe.Int64(1), PriceData: &stripe.CheckoutSessionLineItemPriceDataParams{Currency: stripe.String("gbp"), UnitAmount: stripe.Int64(int64(cost)), ProductData: &stripe.CheckoutSessionLineItemPriceDataProductDataParams{Name: stripe.String(title)}}}}}
		var email string
		if db.QueryRow("SELECT email FROM users WHERE id::text=$1", id).Scan(&email) != nil {
			fail(w, 401, "Account unavailable")
			return
		}
		params.CustomerEmail = stripe.String(email)
		params.AddMetadata("match", b.Match)
		params.AddMetadata("user", id)
		params.SetIdempotencyKey("checkout-" + b.Match + "-" + id)
		s, e := session.New(params)
		if e != nil {
			fail(w, 502, "Checkout unavailable")
			return
		}
		if _, e = db.Exec("UPDATE registrations SET checkout=$1 WHERE match_id::text=$2 AND user_id::text=$3", s.ID, b.Match, id); e != nil {
			fail(w, 500, "Unable to save checkout")
			return
		}
		send(w, map[string]string{"url": s.URL})
	})
	m.HandleFunc("/v1/stripe-webhook", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			fail(w, 405, "Method not allowed")
			return
		}
		raw, e := io.ReadAll(http.MaxBytesReader(w, r.Body, 65536))
		if e != nil {
			fail(w, 400, "Invalid body")
			return
		}
		secret := os.Getenv("STRIPE_WEBHOOK_SECRET")
		if secret == "" {
			fail(w, 503, "Webhook not configured")
			return
		}
		event, e := webhook.ConstructEvent(raw, r.Header.Get("Stripe-Signature"), secret)
		if e != nil {
			fail(w, 400, "Invalid signature")
			return
		}
		if event.Type == "refund.updated" || event.Type == "refund.failed" {
			var refund stripe.Refund
			if json.Unmarshal(event.Data.Raw, &refund) != nil {
				fail(w, 400, "Invalid refund")
				return
			}
			status := "submitted"
			if string(refund.Status) == "succeeded" {
				status = "succeeded"
			} else if string(refund.Status) == "failed" || string(refund.Status) == "canceled" {
				status = "failed"
			}
			if _, err := db.Exec("UPDATE refunds SET status=$1 WHERE provider_id=$2", status, refund.ID); err != nil {
				fail(w, 500, "Refund update failed")
				return
			}
		}
		if event.Type == "checkout.session.completed" {
			var s stripe.CheckoutSession
			if json.Unmarshal(event.Data.Raw, &s) != nil {
				fail(w, 400, "Invalid session")
				return
			}
			if s.PaymentStatus == "paid" && s.PaymentIntent != nil && s.Currency == "gbp" && !s.Livemode {
				tx, err := db.Begin()
				if err != nil {
					fail(w, 500, "Payment transaction failed")
					return
				}
				defer tx.Rollback()
				res, err := tx.Exec(`UPDATE registrations SET payment='paid' WHERE match_id::text=$1 AND user_id::text=$2 AND checkout=$3
                  AND EXISTS(SELECT 1 FROM matches WHERE id=registrations.match_id AND coalesce(registrations.charge,cost)=$4)`,
					s.Metadata["match"], s.Metadata["user"], s.ID, s.AmountTotal)
				if err != nil {
					fail(w, 500, "Payment update failed")
					return
				}
				n, _ := res.RowsAffected()
				if n > 0 {
					_, err = tx.Exec(`INSERT INTO payments(match_id,user_id,amount,intent) VALUES($1,$2,$3,$4)
                   ON CONFLICT(match_id,user_id) DO NOTHING`, s.Metadata["match"], s.Metadata["user"], s.AmountTotal, s.PaymentIntent.ID)
					if err != nil {
						fail(w, 500, "Payment ledger failed")
						return
					}
				}
				if tx.Commit() != nil {
					fail(w, 500, "Payment commit failed")
					return
				}
			}
		}
		send(w, true)
	})
}
