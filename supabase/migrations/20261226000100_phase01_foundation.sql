-- Phase 1 foundation for Supabase PostgreSQL. No authentication or money
-- movement is implemented. Auth owns password hashes and credentials.
begin;

create table public.users (
  id uuid primary key references auth.users(id) on delete cascade,
  status text not null default 'pending' check (status in ('pending','active','suspended','closed')),
  created_at timestamptz not null default now()
);
create table public.user_profiles (
  user_id uuid primary key references public.users(id) on delete cascade,
  display_name text check (char_length(display_name) between 1 and 120),
  locale text not null default 'en-IN',
  timezone text not null default 'Asia/Kolkata',
  updated_at timestamptz not null default now()
);
create table public.user_sessions (
  id uuid primary key default gen_random_uuid(),
  user_id uuid not null references public.users(id) on delete cascade,
  auth_session_id uuid unique,
  created_at timestamptz not null default now(),
  expires_at timestamptz not null,
  revoked_at timestamptz,
  check (expires_at > created_at)
);
create index user_sessions_user_idx on public.user_sessions(user_id);
-- Reserved metadata only. Supabase Auth will issue and validate links in Phase 2.
-- If a custom flow is approved later, only digests (never plaintext tokens) may be persisted.
create table public.email_verification_tokens (
  id uuid primary key default gen_random_uuid(),
  user_id uuid not null references public.users(id) on delete cascade,
  token_digest bytea not null unique check (octet_length(token_digest)=32),
  created_at timestamptz not null default now(),
  expires_at timestamptz not null check (expires_at > created_at),
  consumed_at timestamptz check (consumed_at is null or consumed_at >= created_at)
);
create index email_verification_user_idx on public.email_verification_tokens(user_id);
create table public.password_reset_tokens (
  id uuid primary key default gen_random_uuid(),
  user_id uuid not null references public.users(id) on delete cascade,
  token_digest bytea not null unique check (octet_length(token_digest)=32),
  created_at timestamptz not null default now(),
  expires_at timestamptz not null check (expires_at > created_at),
  consumed_at timestamptz check (consumed_at is null or consumed_at >= created_at)
);
create index password_reset_user_idx on public.password_reset_tokens(user_id);

create table public.roles (
  id bigint generated always as identity primary key,
  code text not null unique check (code ~ '^[a-z][a-z0-9_]{1,63}$'),
  description text not null
);
create table public.permissions (
  id bigint generated always as identity primary key,
  code text not null unique check (code ~ '^[a-z][a-z0-9_.]{1,95}$'),
  description text not null
);
create table public.role_permissions (
  role_id bigint not null references public.roles(id) on delete cascade,
  permission_id bigint not null references public.permissions(id) on delete cascade,
  primary key(role_id,permission_id)
);
create index role_permissions_permission_idx on public.role_permissions(permission_id);
create table public.user_roles (
  user_id uuid not null references public.users(id) on delete cascade,
  role_id bigint not null references public.roles(id) on delete restrict,
  created_at timestamptz not null default now(),
  primary key(user_id,role_id)
);
create index user_roles_role_idx on public.user_roles(role_id);
create table public.admin_users (
  user_id uuid primary key references public.users(id) on delete restrict,
  enabled boolean not null default false,
  mfa_required boolean not null default true check (mfa_required),
  created_at timestamptz not null default now(),
  -- Phase 1 has no valid administrator authentication.
  constraint admin_phase01_disabled check (not enabled)
);
create table public.system_settings (
  key text primary key check (key ~ '^[a-z][a-z0-9_]{1,63}$'),
  value jsonb not null,
  updated_at timestamptz not null default now()
);
create table public.audit_logs (
  id bigint generated always as identity primary key,
  actor_id uuid references public.users(id) on delete restrict,
  action text not null check (char_length(action) between 1 and 128),
  resource_type text not null,
  resource_id text,
  request_id text,
  created_at timestamptz not null default now()
);
create index audit_logs_created_idx on public.audit_logs(created_at desc);
create index audit_logs_actor_idx on public.audit_logs(actor_id);
create function public.qbit_reject_audit_mutation()
returns trigger language plpgsql set search_path = pg_catalog as $$
begin
  raise exception 'audit logs are append only';
end;
$$;
create trigger audit_logs_immutable before update or delete on public.audit_logs
for each row execute function public.qbit_reject_audit_mutation();
revoke all on function public.qbit_reject_audit_mutation() from public, anon, authenticated;

create table public.market_segments (
  code text primary key check (code in ('crypto','commodity')),
  name text not null
);
create table public.api_providers (
  code text primary key check (code in ('binance','upstox')),
  name text not null,
  read_only boolean not null default true check (read_only),
  enabled boolean not null default false check (not enabled)
);
create table public.instruments (
  symbol text primary key check (symbol ~ '^[A-Z][A-Z0-9]{1,19}$'),
  name text not null,
  segment_code text not null references public.market_segments(code),
  provider_code text not null references public.api_providers(code),
  currency char(3) not null check (currency in ('USD','INR')),
  active boolean not null default false,
  synthetic_only boolean not null default true check (synthetic_only),
  check ((segment_code='crypto' and provider_code='binance' and currency='USD') or
         (segment_code='commodity' and provider_code='upstox' and currency='INR'))
);
create index instruments_segment_idx on public.instruments(segment_code);
create index instruments_provider_idx on public.instruments(provider_code);
create table public.feature_flags (
  key text primary key check (key ~ '^[a-z][a-z0-9_]{1,63}$'),
  enabled boolean not null default false,
  updated_at timestamptz not null default now(),
  check (not enabled or key not in (
    'live_trading','real_deposits','real_withdrawals','external_order_routing',
    'options_trading','option_chain','binance_live','upstox_live','otp',
    'admin_access','paper_execution','ai'))
);

-- Supabase's exposed public schema is deny-by-default for all foundation tables.
-- No client mutations. Identity can only be inspected by the owner; catalog
-- metadata is safe for public read. No secrets or actual asset data are stored.
do $$
declare t text;
begin
 foreach t in array array['users','user_profiles','user_sessions','email_verification_tokens',
 'password_reset_tokens','roles','permissions','role_permissions','user_roles','admin_users',
 'system_settings','audit_logs','market_segments','instruments','api_providers','feature_flags']
 loop
  execute format('alter table public.%I enable row level security',t);
  execute format('revoke all on table public.%I from public, anon, authenticated',t);
 end loop;
end $$;
grant select on public.users, public.user_profiles to authenticated;
create policy users_read_own on public.users for select to authenticated using (id = (select auth.uid()));
create policy profiles_read_own on public.user_profiles for select to authenticated using (user_id = (select auth.uid()));
grant select on public.market_segments, public.instruments to anon, authenticated;
create policy segments_catalog_read on public.market_segments for select to anon, authenticated using (true);
create policy instruments_catalog_read on public.instruments for select to anon, authenticated using (synthetic_only);

-- Explicitly provision only the approved synthetic instrument definitions.
insert into public.market_segments(code,name) values ('crypto','Crypto'),('commodity','MCX commodities');
insert into public.api_providers(code,name) values ('binance','Binance'),('upstox','Upstox');
insert into public.instruments(symbol,name,segment_code,provider_code,currency) values
 ('BTC','Bitcoin','crypto','binance','USD'),('ETH','Ethereum','crypto','binance','USD'),
 ('SOL','Solana','crypto','binance','USD'),('XRP','XRP','crypto','binance','USD'),
 ('BNB','BNB','crypto','binance','USD'),('GOLD','Gold','commodity','upstox','INR'),
 ('SILVER','Silver','commodity','upstox','INR'),('CRUDEOIL','Crude Oil','commodity','upstox','INR'),
 ('NATURALGAS','Natural Gas','commodity','upstox','INR');
insert into public.feature_flags(key) values
 ('live_trading'),('real_deposits'),('real_withdrawals'),('external_order_routing'),
 ('options_trading'),('option_chain'),('binance_live'),('upstox_live'),('otp'),
 ('admin_access'),('paper_execution'),('ai');
insert into public.system_settings(key,value) values
 ('default_currency','"INR"'),('timezone','"Asia/Kolkata"'),
 ('paper_starting_balance','100000'),('market_data_mode','"synthetic"');
commit;
