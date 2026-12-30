#!/usr/bin/env bash
# Run from the repo root. No host ports, external SMTP, or hosted credentials.
set -euo pipefail
secret=$(openssl rand -hex 40)
network="qbit-auth-test-$$"
db="qbit-auth-db-$$"
mail="qbit-mail-$$"
auth="qbit-gt-$$"
docker network create --internal "$network" >/dev/null
cleanup(){
  docker rm -fv "templates-$$" "rest-$$" "$db" "$mail" "$auth" >/dev/null 2>&1 || true
  docker network rm "$network" >/dev/null
}
trap cleanup EXIT
docker run -d --network "$network" --network-alias qbit-auth-db --name "$db" \
  -e POSTGRES_HOST_AUTH_METHOD=trust -e POSTGRES_DB=qbit postgres:16-alpine >/dev/null
docker run -d --network "$network" --network-alias qbit-mail --name "$mail" axllent/mailpit:v1.24.1 >/dev/null
docker create --name "templates-$$" --network "$network" --network-alias templates \
  python:3.12-alpine python -m http.server 8080 --directory /templates >/dev/null
docker cp supabase/templates "templates-$$:/templates"
docker start "templates-$$" >/dev/null
psql_local(){ docker exec -i "$db" psql -h 127.0.0.1 -U postgres -d qbit -v ON_ERROR_STOP=1 "$@"; }
for attempt in {1..40}; do psql_local -c 'select 1' >/dev/null 2>&1 && break; sleep 1; done
psql_local -c 'create schema auth; create role authenticated; create role anon; alter database qbit set search_path to auth,public;' >/dev/null
docker run -d --network "$network" --network-alias qbit-gt --name "$auth" \
  -e NO_PROXY=templates -e no_proxy=templates \
  -e GOTRUE_API_HOST=0.0.0.0 -e GOTRUE_API_PORT=9999 -e API_EXTERNAL_URL=http://qbit-gt:9999 \
  -e GOTRUE_DB_DRIVER=postgres -e GOTRUE_DB_DATABASE_URL='postgres://postgres@qbit-auth-db:5432/qbit?sslmode=disable' \
  -e GOTRUE_SITE_URL=http://localhost:3000 -e GOTRUE_JWT_SECRET="$secret" \
  -e GOTRUE_JWT_AUD=authenticated -e GOTRUE_JWT_DEFAULT_GROUP_NAME=authenticated \
  -e GOTRUE_EXTERNAL_EMAIL_ENABLED=true -e GOTRUE_MAILER_SECURE_EMAIL_CHANGE_ENABLED=true -e GOTRUE_SMTP_HOST=qbit-mail -e GOTRUE_SMTP_PORT=1025 \
  -e GOTRUE_SMTP_ADMIN_EMAIL=dev@example.invalid -e GOTRUE_SMTP_MAX_FREQUENCY=1s \
  -e GOTRUE_MAILER_TEMPLATES_CONFIRMATION=http://templates:8080/verification.html \
  -e GOTRUE_MAILER_TEMPLATES_RECOVERY=http://templates:8080/reset.html \
  -e GOTRUE_MAILER_TEMPLATES_EMAIL_CHANGE=http://templates:8080/email-change.html \
  -e GOTRUE_MAILER_OTP_EXP=10 -e GOTRUE_RATE_LIMIT_EMAIL_SENT=40 -e GOTRUE_MAILER_AUTOCONFIRM=false supabase/gotrue:v2.177.0 >/dev/null
for attempt in {1..40}; do docker logs "$auth" 2>&1 | grep 'GoTrue API started' >/dev/null && break; sleep 1; done
(echo 'set search_path=public; grant usage on schema auth to authenticated;'; cat supabase/migrations/*.sql) | psql_local >/dev/null
# Disposable, network-isolated test database only. No fixture role in real migrations.
psql_local >/dev/null <<'SQL'
create function public.local_test_staff() returns trigger language plpgsql as $$
begin
 if (select count(*) from public.users)=2 then
  insert into public.admin_users(user_id,enabled) values(new.id,true);
  insert into public.user_roles(user_id,role_id) select new.id,id from public.roles where code='auditor';
 end if;
 return new;
end $$;
create trigger local_test after insert on public.users for each row execute function public.local_test_staff();
SQL
docker run -d --network "$network" --network-alias rest --name "rest-$$" -e PGRST_DB_URI=postgres://postgres@qbit-auth-db:5432/qbit -e PGRST_DB_ANON_ROLE=anon -e PGRST_JWT_SECRET="$secret" postgrest/postgrest:v12.2.12 >/dev/null
sleep 3
docker run --rm -i --network "$network" -e NO_PROXY=qbit-gt,qbit-mail,rest -e no_proxy=qbit-gt,qbit-mail,rest \
  python:3.12-alpine python - <tests/auth_local.py
test "$(psql_local -Atc 'select count(*) from auth.users where email_confirmed_at is not null')" = 2
test "$(psql_local -Atc 'select count(*) from public.wallet_provisioning')" = 2
test "$(psql_local -Atc "select count(*) from public.security_events where kind='password_changed'")" = 1
echo "Identity, password-change trigger and one wallet per account PASS"
test "$(psql_local -Atc "select count(*) from auth.sessions s join auth.mfa_factors f on f.id=s.factor_id where s.aal='aal2' and f.status='verified'")" = 1

# Only event IDs and kinds enter the isolated notification sink.
docker cp services/notifications/sandbox.py "templates-$$:/sandbox.py"
psql_local -Atc "with samples as (
  select distinct on (kind) id,kind from public.security_events order by kind,id
), fixtures as (
  select * from samples union all
  select id,kind from (values (-1,'status.suspended'),(-2,'security_alert')) f(id,kind)
  where not exists(select from samples s where s.kind=f.kind)
)
select row_to_json(f) from fixtures f" |
  docker exec -i -e NO_PROXY=qbit-mail -e no_proxy=qbit-mail "templates-$$" python /sandbox.py
