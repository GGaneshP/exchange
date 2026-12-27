-- Keep privileged code outside the Data API schemas. The SQL standard
-- body binds its dependency at creation without granting schema usage.
create schema qbit_private;
revoke all on schema qbit_private from public, anon, authenticated;
alter function public.qbit_account(text,jsonb) set schema qbit_private;
create function public.qbit_account(op text, payload jsonb default '{}')
returns jsonb language sql security invoker set search_path = ''
begin atomic
 select qbit_private.qbit_account($1,$2);
end;
revoke all on function public.qbit_account(text,jsonb), qbit_private.qbit_account(text,jsonb) from public, anon, authenticated;
do $$
begin
 if exists(select from pg_roles where rolname='service_role') then
  revoke all on function public.qbit_account(text,jsonb), qbit_private.qbit_account(text,jsonb) from service_role;
 end if;
end $$;
grant execute on function public.qbit_account(text,jsonb), qbit_private.qbit_account(text,jsonb) to authenticated;
notify pgrst, 'reload schema';
