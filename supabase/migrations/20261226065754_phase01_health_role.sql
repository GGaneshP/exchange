-- No password or table grants. Configure credentials separately in a secret store.
create role qbit_health login nosuperuser nocreatedb nocreaterole noinherit noreplication nobypassrls connection limit 5;
alter role qbit_health set default_transaction_read_only = on;
do $$
begin
  execute format('grant connect on database %I to qbit_health', current_database());
end $$;
