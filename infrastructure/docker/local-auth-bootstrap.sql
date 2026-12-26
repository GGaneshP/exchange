-- LOCAL POSTGRES FALLBACK ONLY. Do not apply to Supabase.
-- Minimal auth shape for verifying the migration; not an auth implementation.
create role anon nologin;
create role authenticated nologin;
create schema auth;
create table auth.users (id uuid primary key);
create function auth.uid() returns uuid language sql stable
as $$ select nullif(current_setting('request.jwt.claim.sub',true),'')::uuid $$;
grant usage on schema auth to anon, authenticated;
grant execute on function auth.uid() to anon, authenticated;
-- Disposable test doubles for the Auth columns read by Phase 2.
alter table auth.users add column email text, add column email_confirmed_at timestamptz,
 add column deleted_at timestamptz, add column banned_until timestamptz,
 add column raw_user_meta_data jsonb, add column encrypted_password text;
create table auth.sessions(id uuid primary key,user_id uuid references auth.users,created_at timestamptz default now(),not_after timestamptz,factor_id uuid, aal text);
create table auth.mfa_factors(id uuid primary key,user_id uuid,status text,factor_type text);
create function auth.jwt() returns jsonb language sql stable as $$ select current_setting('request.jwt.claims',true)::jsonb $$;
