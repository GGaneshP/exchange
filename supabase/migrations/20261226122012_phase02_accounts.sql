-- Auth is authoritative. No client can choose an actor, role, status or balance.
alter table public.users drop constraint users_status_check,
 add check(status in ('pending','active','restricted','suspended','closed')),
 add column revoked_before timestamptz;
alter table public.admin_users drop constraint admin_phase01_disabled;
alter table public.user_profiles
 add column country text check(country ~ '^[A-Z]{2}$'),
 add column referral text check(referral ~ '^[a-zA-Z0-9_-]{1,32}$'),
 add column accepted_at timestamptz,
 add column avatar text check(length(avatar)<=180000 and avatar ~ '^data:image/png;base64,iVBORw0KGgo[A-Za-z0-9+/=]+$');
create table public.user_settings(
 user_id uuid primary key references public.users,
 currency text not null default 'INR' check(currency in ('INR','USD','EUR')),
 theme text not null default 'system' check(theme in ('light','dark','system')),
 product_emails boolean not null default false);
create table public.wallet_provisioning(
 user_id uuid primary key references public.users,
 created_at timestamptz not null default now());
create table public.kyc_sandbox(
 user_id uuid primary key references public.users,
 fixture text not null check(fixture in ('demo-pass','demo-review')),
 status text not null default 'submitted' check(status in ('submitted','approved','rejected')),
 reason text check(reason in ('incomplete','mismatch')),
 updated_at timestamptz not null default now());
create table public.security_events(
 id bigint generated always as identity primary key,
 user_id uuid not null references public.users,
 kind text not null, detail text,created_at timestamptz not null default clock_timestamp());
create index security_events_owner on public.security_events(user_id,created_at desc);
create table public.user_devices(
 id uuid primary key default gen_random_uuid(),user_id uuid not null references public.users,
 label text not null check(length(label) between 1 and 80),unique(user_id,label));
alter table public.user_sessions add column device_id uuid references public.user_devices,
 add column admin_at timestamptz;
create index sessions_device on public.user_sessions(device_id);
create index sessions_owner on public.user_sessions(user_id,created_at desc);
create trigger immutable_events before update or delete on public.security_events
 for each row execute function public.qbit_reject_audit_mutation();
do $$ declare n text; begin
 foreach n in array array['user_settings','wallet_provisioning','kyc_sandbox','security_events','user_devices'] loop
 execute format('alter table public.%I enable row level security',n);
 execute format('revoke all on public.%I from public,anon,authenticated',n);
 end loop;
end $$;
-- Prevent direct reads with stale tokens. Profile access now uses the session gate.
revoke select on public.users,public.user_profiles from authenticated;
insert into public.roles(code,description) values
 ('super_admin','Super Admin'),('user_manager','User Manager'),('compliance','Compliance Officer'),
 ('risk','Risk Manager'),('finance','Finance Manager'),('support','Support Executive'),('auditor','Read-Only Auditor');
insert into public.permissions(code,description) values
 ('users.read','Directory'),('users.status','Account state'),('sessions.revoke','Revoke access'),
 ('kyc.review','Synthetic KYC'),('audit.read','Audit history');
insert into public.role_permissions
 select r.id,p.id from public.roles r cross join public.permissions p
 where r.code='super_admin' or p.code='users.read'
 or (r.code='user_manager' and p.code in ('users.status','sessions.revoke'))
 or (r.code='compliance' and p.code='kyc.review')
 or (r.code in ('auditor','risk','compliance') and p.code='audit.read');

create function public.qbit_identity_sync() returns trigger
language plpgsql security definer set search_path='' as $$
declare m jsonb:=new.raw_user_meta_data; verified boolean:=new.email_confirmed_at is not null;
begin
 insert into public.users(id,status) values(new.id,case when verified then 'active' else 'pending' end)
 on conflict(id) do update set status=excluded.status where public.users.status='pending' and verified;
 insert into public.user_profiles(user_id,display_name,country,referral,accepted_at)
 values(new.id,nullif(left(trim(m->>'full_name'),120),''),
 case when m->>'country' ~ '^[A-Z]{2}$' then m->>'country' end,
 case when m->>'referral' ~ '^[a-zA-Z0-9_-]{1,32}$' then m->>'referral' end,
 case when m->>'terms'='true' and m->>'privacy'='true' then now() end)
 on conflict do nothing;
 insert into public.user_settings(user_id) values(new.id) on conflict do nothing;
 if verified then
  insert into public.wallet_provisioning(user_id) values(new.id) on conflict do nothing;
  if found then insert into public.security_events(user_id,kind) values(new.id,'welcome'); end if;
 end if;
 if tg_op='UPDATE' and old.encrypted_password is distinct from new.encrypted_password then
  update public.users set revoked_before=clock_timestamp() where id=new.id;
  update public.user_sessions set revoked_at=now() where user_id=new.id and revoked_at is null;
  insert into public.security_events(user_id,kind) values(new.id,'password_changed');
 end if;
 return new;
end $$;
revoke all on function public.qbit_identity_sync() from public,anon,authenticated;
create trigger qbit_identity after insert or update of email_confirmed_at,encrypted_password on auth.users
 for each row execute function public.qbit_identity_sync();

create function public.qbit_account(op text, payload jsonb default '{}') returns jsonb
language plpgsql security definer set search_path='' as $$
declare
 actor uuid:=auth.uid(); sid uuid:=(auth.jwt()->>'session_id')::uuid;
 target uuid; dev uuid; label_ text; perms text[]; started timestamptz; is_admin boolean;
 state_ text; result jsonb; new_device boolean; cutoff timestamptz;
begin
 select status,revoked_before into state_,cutoff from public.users where id=actor for update;
 if state_ is distinct from 'active' or jsonb_typeof(payload) is distinct from 'object' then raise insufficient_privilege; end if;
 select s.created_at into started from auth.sessions s join auth.users u on u.id=s.user_id
 where s.id=sid and s.user_id=actor and u.email_confirmed_at is not null and u.deleted_at is null
 and (u.banned_until is null or u.banned_until<=now()) and (s.not_after is null or s.not_after>now());
 if started is null or started<=cutoff or started<=now()-interval '30 days' then raise insufficient_privilege; end if;
 if not exists(select from public.user_sessions where auth_session_id=sid) then
  label_:=coalesce(nullif(left(payload->>'device',80),''),'Unknown device');
  insert into public.user_devices(user_id,label) values(actor,label_) on conflict do nothing;
  new_device:=found;
  select id into dev from public.user_devices where user_id=actor and label=label_;
  insert into public.user_sessions(user_id,auth_session_id,device_id,expires_at) values(actor,sid,dev,started+interval '30 days');
  insert into public.security_events(user_id,kind,detail) values(actor,'login',label_);
  if new_device then insert into public.security_events(user_id,kind,detail) values(actor,'new_device',label_); end if;
  if (select count(*) from public.security_events where user_id=actor and kind='login' and created_at>now()-interval '10 minutes')>4 then
    insert into public.security_events(user_id,kind) values(actor,'security_alert');
  end if;
 end if;
 if not exists(select from public.user_sessions where auth_session_id=sid and user_id=actor and revoked_at is null and expires_at>now()) then raise insufficient_privilege; end if;
 select exists(select from public.admin_users where user_id=actor and enabled) into is_admin;
 if is_admin and auth.jwt()->>'aal'='aal2' and started>now()-interval '8 hours' and exists(
  select from auth.sessions s join auth.mfa_factors f on f.id=s.factor_id
  where s.id=sid and s.aal='aal2' and f.user_id=actor and f.status='verified' and f.factor_type='totp') then
  select array_agg(distinct p.code) into perms from public.user_roles ur join public.role_permissions rp on ur.role_id=rp.role_id
  join public.permissions p on p.id=rp.permission_id where ur.user_id=actor;
  update public.user_sessions set admin_at=now() where auth_session_id=sid and admin_at is null;
  if found then
   insert into public.audit_logs(actor_id,action,resource_type) values(actor,'admin.login','session');
   insert into public.security_events(user_id,kind) values(actor,'admin_login');
  end if;
 end if;
 perms:=coalesce(perms,'{}');
 if op='profile.update' then
  if payload ? 'timezone' and not exists(select from pg_catalog.pg_timezone_names where name=payload->>'timezone') then raise invalid_parameter_value; end if;
  update public.user_profiles set display_name=coalesce(trim(payload->>'name'),display_name),
   timezone=coalesce(payload->>'timezone',timezone),country=coalesce(payload->>'country',country),
   accepted_at=case when payload->>'terms'='true' and payload->>'privacy'='true' then coalesce(accepted_at,now()) else accepted_at end,
   avatar=coalesce(payload->>'avatar',avatar),updated_at=now() where user_id=actor;
  op:='profile';
 end if;
 if op in ('me','profile') then
  select to_jsonb(p)||jsonb_build_object('email',a.email,'verified',true,'status',u.status,'created_at',u.created_at,
   'admin',is_admin,'permissions',perms,'kyc',coalesce(k.status,'not_submitted'),
   'last_login',(select max(created_at) from public.security_events where user_id=actor and kind='login'))
  into result from public.user_profiles p join public.users u on u.id=p.user_id join auth.users a on a.id=u.id
  left join public.kyc_sandbox k on k.user_id=u.id where u.id=actor;
  return result;
 elsif op in ('settings','settings.update') then
  if op='settings.update' then update public.user_settings set theme=coalesce(payload->>'theme',theme),
   currency=coalesce(payload->>'currency',currency),product_emails=coalesce((payload->>'product_emails')::boolean,product_emails) where user_id=actor; end if;
  return (select to_jsonb(s) from public.user_settings s where user_id=actor);
 elsif op='wallet' then
  return jsonb_build_object('demo_only',true,'illustrative_inr',100000,'provisioned',exists(select from public.wallet_provisioning where user_id=actor));
 elsif op='sessions' then
  return jsonb_build_object('items',coalesce((select jsonb_agg(jsonb_build_object('id',s.id,'device',d.label,'current',s.auth_session_id=sid,'created_at',s.created_at,'expires_at',s.expires_at))
  from public.user_sessions s join public.user_devices d on d.id=s.device_id join auth.sessions a on a.id=s.auth_session_id
  where s.user_id=actor and revoked_at is null and expires_at>now() and (a.not_after is null or a.not_after>now())),'[]'));
 elsif op='revoke' then
  update public.user_sessions set revoked_at=now() where user_id=actor and id=(payload->>'id')::uuid;
  if not found then raise insufficient_privilege; end if;
 elsif op in ('logout','logout_all') then
  if op='logout_all' then update public.users set revoked_before=clock_timestamp() where id=actor; end if;
  update public.user_sessions set revoked_at=now() where user_id=actor and (op='logout_all' or auth_session_id=sid) and revoked_at is null;
 elsif op='history' then
  return jsonb_build_object('items',coalesce((select jsonb_agg(h) from (select kind,detail,created_at from public.security_events where user_id=actor order by created_at desc limit 50) h),'[]'));
 elsif op='kyc' then
  return coalesce((select to_jsonb(k) from public.kyc_sandbox k where user_id=actor),'{"status":"not_submitted"}');
 elsif op='submit' then
  insert into public.kyc_sandbox(user_id,fixture) values(actor,payload->>'fixture')
  on conflict(user_id) do update set fixture=excluded.fixture,status='submitted',reason=null,updated_at=now() where public.kyc_sandbox.status='rejected';
  if not found then raise invalid_parameter_value; end if;
  insert into public.security_events(user_id,kind) values(actor,'kyc.submitted');
 elsif op='audit' and 'audit.read'=any(perms) then
  return jsonb_build_object('items',coalesce((select jsonb_agg(l) from (select * from public.audit_logs order by created_at desc limit 100) l),'[]'));
 elsif op in ('directory','detail') and 'users.read'=any(perms) then
  return jsonb_build_object('items',coalesce((select jsonb_agg(t) from (
   select u.id,u.status,p.display_name,k.status as kyc,k.fixture from public.users u join public.user_profiles p on p.user_id=u.id
   left join public.kyc_sandbox k on k.user_id=u.id where op='directory' or u.id=(payload->>'id')::uuid order by u.created_at desc limit 100) t),'[]'));
 elsif op in ('status','review','admin_revoke') then
  target:=(payload->>'id')::uuid;
  if target=actor or exists(select from public.admin_users where user_id=target) then raise insufficient_privilege; end if;
  if op='review' and 'kyc.review'=any(perms) then
   update public.kyc_sandbox set status=payload->>'status',reason=case when payload->>'status'='rejected' then payload->>'reason' end,updated_at=now()
   where user_id=target and status='submitted' and payload->>'status' in ('approved','rejected')
    and (payload->>'status'='approved' or payload->>'reason' is not null);
   if not found then raise invalid_parameter_value; end if;
  elsif (op='status' and 'users.status'=any(perms)) or (op='admin_revoke' and 'sessions.revoke'=any(perms)) then
   update public.users set status=case when op='status' then payload->>'status' else status end,revoked_before=clock_timestamp()
    where id=target and status not in ('pending','closed') and (op='admin_revoke' or payload->>'status' in ('active','suspended','restricted','closed'));
   if not found then raise invalid_parameter_value; end if;
   update public.user_sessions set revoked_at=now() where user_id=target and revoked_at is null;
  else raise insufficient_privilege; end if;
  state_:=case when op='admin_revoke' then op else op||'.'||(payload->>'status') end;
  insert into public.audit_logs(actor_id,action,resource_type,resource_id) values(actor,state_,'customer',target::text);
  insert into public.security_events(user_id,kind,detail) values(target,state_,case when op='review' then left(payload->>'reason',30) end);
 else raise insufficient_privilege; end if;
 return '{"ok":true}'::jsonb;
end $$;
revoke all on function public.qbit_account(text,jsonb) from public,anon;
grant execute on function public.qbit_account(text,jsonb) to authenticated;
