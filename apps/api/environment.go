package main

import (
	"fmt"
	"net/url"
	"os"
	"strings"
	"time"
)

func validateEnvironment() error {
	for _, key := range []string{"DATABASE_URL", "WEB_ORIGIN"} {
		u, e := url.Parse(os.Getenv(key))
		if e != nil || u.Host == "" {
			return fmt.Errorf("%s must be a valid URL", key)
		}
		if key == "DATABASE_URL" && u.Scheme != "postgres" && u.Scheme != "postgresql" {
			return fmt.Errorf("DATABASE_URL must use PostgreSQL")
		}
		if key == "WEB_ORIGIN" && u.Scheme != "http" && u.Scheme != "https" {
			return fmt.Errorf("WEB_ORIGIN must use HTTP or HTTPS")
		}
	}
	if zone := os.Getenv("CITY_TIMEZONE"); zone != "" {
		if _, err := time.LoadLocation(zone); err != nil {
			return fmt.Errorf("invalid CITY_TIMEZONE: %w", err)
		}
	}
	key := os.Getenv("STRIPE_SECRET_KEY")
	if key != "" && !strings.HasPrefix(key, "sk_test_") && !strings.HasPrefix(key, "rk_test_") {
		return fmt.Errorf("Stripe requires a test-mode key until marketplace payouts are configured")
	}
	if os.Getenv("COOKIE_SECURE") == "true" && !strings.HasPrefix(os.Getenv("WEB_ORIGIN"), "https://") {
		return fmt.Errorf("secure cookies require an HTTPS origin")
	}
	return nil
}
