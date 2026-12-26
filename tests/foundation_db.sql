\set ON_ERROR_STOP on
begin;
do $$
declare total int;
begin
 select count(*) into total from public.instruments;
 if total <> 9 then raise exception 'expected 9 instruments'; end if;
 if exists (select 1 from public.feature_flags where enabled) then raise exception 'unsafe feature flags'; end if;
 begin
  update public.feature_flags set enabled=true where key='live_trading';
  raise exception 'allowed live flag';
 exception when check_violation then null;
 end;
 if exists (select 1 from pg_tables where schemaname='public'
  and tablename in ('users','admin_users','audit_logs','instruments') and not rowsecurity) then
  raise exception 'RLS missing'; end if;
end $$;
insert into auth.users(id) values ('aaaaaaaa-aaaa-4aaa-aaaa-aaaaaaaaaaaa'),('bbbbbbbb-bbbb-4bbb-bbbb-bbbbbbbbbbbb');
insert into public.users(id) select id from auth.users where id in ('aaaaaaaa-aaaa-4aaa-aaaa-aaaaaaaaaaaa','bbbbbbbb-bbbb-4bbb-bbbb-bbbbbbbbbbbb');
insert into public.user_profiles(user_id,display_name) values ('aaaaaaaa-aaaa-4aaa-aaaa-aaaaaaaaaaaa','A'),('bbbbbbbb-bbbb-4bbb-bbbb-bbbbbbbbbbbb','B');
set local role authenticated;
select set_config('request.jwt.claim.sub','aaaaaaaa-aaaa-4aaa-aaaa-aaaaaaaaaaaa',true);
do $$
begin
 if (select count(*) from public.user_profiles) <> 1 then raise exception 'identity isolation failed'; end if;
 if (select count(*) from public.instruments) <> 9 then raise exception 'missing catalog'; end if;
 begin
  update public.user_profiles set display_name='forbidden';
  raise exception 'write allowed';
 exception when insufficient_privilege then null;
 end;
 begin
  perform * from public.admin_users;
  raise exception 'admin table exposed';
 exception when insufficient_privilege then null;
 end;
end $$;
reset role;
set local role anon;
do $$
begin
 if (select count(*) from public.instruments) <> 9 then raise exception 'missing catalog'; end if;
 begin
  perform * from public.users;
  raise exception 'identity table exposed';
 exception when insufficient_privilege then null;
 end;
end $$;
reset role;
insert into public.audit_logs(action,resource_type) values ('test','test');
do $$ begin
 begin
  update public.audit_logs set action='tampered';
  raise exception 'audit mutation accepted' using errcode='XX000';
 exception when raise_exception then null;
 end;
end $$;
rollback;
