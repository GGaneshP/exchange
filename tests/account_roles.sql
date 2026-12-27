-- Disposable bootstrap DB only. Run after foundation and accounts migrations.
\set ON_ERROR_STOP on
begin;
do $$ begin
 if (select prosecdef from pg_proc where oid='public.qbit_account(text,jsonb)'::regprocedure)
 or has_schema_privilege('authenticated','qbit_private','usage')
 or has_function_privilege('anon','public.qbit_account(text,jsonb)','execute') then
  raise exception 'unsafe account RPC boundary';
 end if;
end $$;
insert into auth.users(id,email_confirmed_at) values
 ('10000000-0000-4000-8000-000000000001',now()),
 ('10000000-0000-4000-8000-000000000002',now());
select set_config('request.jwt.claim.sub','10000000-0000-4000-8000-000000000001',true);
select set_config('request.jwt.claims','{"session_id":"20000000-0000-4000-8000-000000000001","aal":"aal2"}',true);
insert into auth.mfa_factors values(gen_random_uuid(),auth.uid(),'verified','totp');
insert into auth.sessions(id,user_id,aal,factor_id) select '20000000-0000-4000-8000-000000000001',auth.uid(),'aal2',id from auth.mfa_factors;
insert into public.admin_users(user_id,enabled) values(auth.uid(),true);
insert into public.kyc_sandbox(user_id,fixture) values('10000000-0000-4000-8000-000000000002','demo-review');
do $$
declare role_code text; operation text; allowed boolean; actual boolean; customer uuid:='10000000-0000-4000-8000-000000000002';
begin
 foreach role_code in array array['super_admin','user_manager','compliance','risk','finance','support','auditor'] loop
 delete from public.user_roles where user_id=auth.uid();
 insert into public.user_roles select auth.uid(),id,now() from public.roles where code=role_code;
 foreach operation in array array['directory','detail','audit','review','status','admin_revoke'] loop
 allowed:=role_code='super_admin' or operation in ('directory','detail')
 or (role_code='user_manager' and operation in ('status','admin_revoke'))
 or (role_code='compliance' and operation='review')
 or (role_code in ('compliance','risk','auditor') and operation='audit');
 actual:=true;
 begin
 set local role authenticated;
 perform public.qbit_account(operation,jsonb_build_object('id',customer,'status',case when operation='review' then 'rejected' else 'restricted' end,'reason','mismatch'));
 reset role;
 exception when insufficient_privilege then actual:=false;
 end;
 if actual<>allowed then raise exception 'wrong grant % %',role_code,operation;end if;
 update public.kyc_sandbox set status='submitted',reason=null where user_id=customer;
 update public.users set status='active' where id=customer;
 end loop;
 raise notice '% passed',role_code;
 end loop;
end $$;
rollback;
