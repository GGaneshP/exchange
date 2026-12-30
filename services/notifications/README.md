# Sandbox security notifications

Run `bash scripts/test_auth_local.sh` from the repository root. The isolated
test exports only event IDs and kinds from disposable PostgreSQL. It adds
synthetic suspension and alert fixtures if the flow did not generate them.
The consumer renders the five matching Qbit templates and sends them to a
fixed invalid address at the internal Mailpit service. Unknown kinds are
ignored. The test replays the same batch and checks message counts and
subjects. The in-memory receipt table only suppresses duplicates within
this run.

Supabase Auth separately renders verification, recovery and address-change
templates on the same private network. The test consumes their actual links.

This is a test consumer. External delivery remains off. A hosted worker would
need approved SMTP, a durable outbox, recipient resolution and delivery retries.
