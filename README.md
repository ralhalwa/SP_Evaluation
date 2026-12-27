# Piscine review

Use Node 22.12+ and Go 1.24 with CGO and a C compiler. Run npm ci in frontend on a new machine. Start with ./start.sh and visit http://127.0.0.1:8080. Sign in directly with a Reboot01 account whose default and allowed roles include admin. The server accepts credentials only for sign-in and stores the school token in memory for up to eight hours or until expiry or sign-out. No login credentials are needed in .env. Remove any legacy credentials from existing configuration. Timeline settings are optional.

Local use only. Protect backend/reviews.db and backups as private records. Reviews are local to each event and login and never change school enrollment. Run go test ./... from backend for simulated integration tests.

Verify GraphQL access, date formats, Degree wording and checkpoint counts before operational use. Year overrides persist until cleared. Age uses the start date. The retest floor of CP2 3 and CP3 4 is provisional. Optional Timeline endpoints assume JSON objects keyed by login with numeric comment counts and interviewPct, interviewed and evaluatorCount properties. Unavailable fields use a dash.
