\set ON_ERROR_STOP on
begin;
insert into auth.users(id,email,email_confirmed_at,raw_user_meta_data) values
 ('10000000-0000-4000-8000-000000000001','one@example.invalid',now(),'{"full_name":"One","role":"super_admin"}'),
 ('10000000-0000-4000-8000-000000000002','two@example.invalid',null,'{}');
insert into auth.sessions(id,user_id) select ('20000000'||substr(id::text,9))::uuid,id from auth.users;
select set_config('request.jwt.claim.sub','10000000-0000-4000-8000-000000000002',true);
select set_config('request.jwt.claims','{"session_id":"20000000-0000-4000-8000-000000000002","aal":"aal2"}',true);
set local role authenticated;
do $$ begin
 begin perform public.qbit_account('me');raise exception 'unverified';exception when insufficient_privilege then null;end;
end $$;
reset role;
update auth.users set email_confirmed_at=now();
update auth.users set email_confirmed_at=now();
do $$ begin if (select count(*) from public.wallet_provisioning)<>2 then raise exception 'duplicate wallet';end if; end $$;
set local role authenticated;
select public.qbit_account('submit','{"fixture":"demo-pass"}');
select set_config('request.jwt.claim.sub','10000000-0000-4000-8000-000000000001',true);
select set_config('request.jwt.claims','{"session_id":"20000000-0000-4000-8000-000000000001","aal":"aal2"}',true);
do $$ begin
 if public.qbit_account('profile','{"id":"10000000-0000-4000-8000-000000000002"}')->>'display_name'<>'One' then raise exception 'identity'; end if;
 begin perform public.qbit_account('directory');raise exception 'metadata admin';exception when insufficient_privilege then null;end;
 begin perform public.qbit_account('submit','{"fixture":"real"}');raise exception 'fixture';exception when check_violation then null;end;
 perform public.qbit_account('profile.update',jsonb_build_object('name','<script>''; --'));
 perform public.qbit_account('settings.update','{"theme":"light"}');
 perform public.qbit_account('sessions');
 perform public.qbit_account('history');
end $$;
reset role;
insert into public.admin_users(user_id,enabled) select id,true from public.users where id=auth.uid();
insert into public.user_roles(user_id,role_id) select auth.uid(),id from public.roles where code='super_admin';
do $$ begin begin perform public.qbit_account('directory');raise exception 'no MFA';exception when insufficient_privilege then null;end;end $$;
insert into auth.mfa_factors values(gen_random_uuid(),auth.uid(),'verified','totp');
update auth.sessions set aal='aal2',factor_id=(select id from auth.mfa_factors) where user_id=auth.uid();
set local role authenticated;
select public.qbit_account('directory');
select public.qbit_account('review','{"id":"10000000-0000-4000-8000-000000000002","status":"approved"}');
select public.qbit_account('status','{"id":"10000000-0000-4000-8000-000000000002","status":"suspended"}');
select public.qbit_account('audit');
select public.qbit_account('logout_all');
do $$ begin begin perform public.qbit_account('me'); raise exception 'revoked';exception when insufficient_privilege then null;end;end $$;
select set_config('request.jwt.claim.sub','10000000-0000-4000-8000-000000000002',true);
select set_config('request.jwt.claims','{"session_id":"20000000-0000-4000-8000-000000000002"}',true);
do $$ begin begin perform public.qbit_account('wallet'); raise exception 'suspended';exception when insufficient_privilege then null;end;end $$;
reset role;
update public.users set status='active',revoked_before=null where id=auth.uid();
update auth.sessions set not_after=now()-interval '1 second' where user_id=auth.uid();
update public.user_sessions set revoked_at=null where user_id=auth.uid();
set local role authenticated;
do $$ begin begin perform public.qbit_account('me');raise exception 'expired session';exception when insufficient_privilege then null;end;end $$;
rollback;
