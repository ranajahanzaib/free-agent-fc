# Architecture and deployment

The Next.js application forwards browser requests and session cookies to the Go API through same-origin routes. PostgreSQL stores application state and the job queue. The worker claims jobs with row locks, retries failed delivery and produces local email previews when SMTP is absent. Discovery uses sqlc-generated queries.

## Transactions and access

Registration locks the match before checking capacity. Hard weekly availability is evaluated in the configured city timezone. Established reliability scores can trigger organizer review. New players remain eligible. Drafts retain their seed, constraints and evaluation, and publishing a replacement requires explicit confirmation.

Workspace owners can delegate access to approved organizers and administrators. Match management and financial records are scoped to the owner's workspace. Platform administrators can approve workspace-role requests. Public pitches and published league standings remain discoverable. Pitch contacts are restricted to workspace management.

Pitch reservations lock the pitch row. External booking confirmation is recorded separately. Fixture generation serializes scheduling across divisions and checks venue, referee and team conflicts. Manual moves use the same schedule lock. Attendance disputes exclude the contested record from reliability until reviewed.

## Deployment

1. Provision PostgreSQL with encrypted connections, backups and tested recovery procedures. Run `scripts/migrate.sh` with `DATABASE_URL` set before starting application replicas.
2. Build the API and web images using the supplied Dockerfiles. Run the API, web and worker with separate service identities. Keep the API and database on a private network.
3. Set `WEB_ORIGIN` to the exact public HTTPS origin, `API_URL` to the internal API address and `COOKIE_SECURE=true`. Terminate TLS at a trusted reverse proxy. Configure centralized rate limiting and request limits at that proxy.
4. Configure SMTP using `SMTP_ADDR`, `SMTP_FROM`, and optional `SMTP_USER` and `SMTP_PASSWORD`. Without SMTP, the worker writes private email previews to `EMAIL_PREVIEW_DIR`. Protect and remove previews because they contain verification and recovery tokens.
5. Configure private S3-compatible storage with `S3_BUCKET`, optional `S3_ENDPOINT`, `AWS_REGION` and standard AWS credentials. The API validates image format, dimensions and size. Verify uploads against the chosen service.
6. Configure Stripe test credentials and deliver signed events to the API's `/v1/stripe-webhook`. Verify checkout and refund events before use. Live keys are rejected until a supported marketplace payout architecture is configured.
7. Store secrets in a secret manager. Disable `DEMO_MODE` and never seed demonstration accounts in production.

Compose supplies local PostgreSQL, MinIO, the API, worker, web and Swagger UI. The default credentials are for local development only. Review image versions and pin deployment image digests for production.

## Operational boundaries

The in-process rate limiter is per API instance. Centralized abuse protection, service monitoring, backup operations and external venue integrations remain deployment responsibilities. Booking confirmation is entered by an authorized organizer. Existing pitches and equipment without an organization assignment need explicit ownership assigned before they can be managed. Stripe Connect payouts are intentionally unavailable. The OpenAPI document covers routes and selected request schemas. Some routes do not yet have detailed request schemas.

## Verification

Run `go test ./...`, `go vet ./...`, `pnpm lint`, `pnpm format:check`, `pnpm check` and `pnpm build`. Set `TEST_DATABASE_URL` to a disposable PostgreSQL database to enable integration tests. Tests create and remove isolated schemas.

Playwright exercises responsive layouts, accessibility, player and organizer lifecycles, and league publication. Set `TEST_BASE_URL` to a seeded development preview. Set `EMAIL_PREVIEW_DIR` to the worker's local preview directory to exercise new-account verification. Install browsers using `pnpm --filter web exec playwright install chromium`. Browser tests create records in the target database, so use a disposable instance.

To capture the showcase, start a fresh seeded local instance with `DEMO_MODE=true`, install Chromium and run `SHOWCASE_URL=http://localhost:3000 pnpm --filter web showcase`. The script uses the public demo organizer account and writes browser captures to [screenshots](screenshots/).

## Stack

The workspace uses Next.js App Router, strict TypeScript, Tailwind, a shared shadcn button, Lucide, TanStack Query, React Hook Form, Zod, Recharts, GSAP and MapLibre. Shared schemas and API requests live in `packages/config` and `packages/api-client`. SQL is generated with sqlc.

Dependency versions are recorded in `go.mod`, `pnpm-lock.yaml` and `.node-version`. The lint configuration uses compatible ESLint and TypeScript versions.
