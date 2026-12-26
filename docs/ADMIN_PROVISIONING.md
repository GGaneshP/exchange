# Administrator provisioning

Use a reviewed, private development operator session. Never grant a role based on an email string or signup metadata. No public enrollment route can grant privileges.

1. Have the project owner invite a dedicated synthetic staff identity via Supabase Authentication → Users. Verify its UUID and confirmed email out of band and set a unique password through Auth. Confirm an active public.users row.
2. Before any privileges are assigned, use a trusted private enrollment client with the staff user's Supabase session. Call auth.mfa.enroll with factorType totp, display the returned QR code only on that device, scan it in an authenticator and call auth.mfa.challengeAndVerify with the factor ID and current authenticator code. Never log the enrollment response. The customer app does not offer administrator provisioning.
3. Review the least-privilege role. Every role can read the development directory. user_manager can change customer status and revoke sessions. compliance can review fixtures and read audit logs. risk and auditor can read audit logs. finance and support are directory-only. super_admin has all five permissions. No role can grant privileges through the app or alter money.
4. In the authorized SQL editor replace the UUID placeholder below and review the role with a second operator. The example grants only auditor. Check the audit row and resulting grants. Do not execute during setup tests.

```sql
begin;
do $$
declare staff uuid := 'REPLACE_WITH_VERIFIED_UUID';
begin
 if not exists(select from auth.users a join public.users u on u.id=a.id
 join auth.mfa_factors f on f.user_id=a.id
 where a.id=staff and a.email_confirmed_at is not null and u.status='active'
 and f.status='verified' and f.factor_type='totp') then raise exception 'Staff prerequisites missing'; end if;
 insert into public.admin_users(user_id,enabled) values(staff,true);
 insert into public.user_roles(user_id,role_id) select staff,id from public.roles where code='auditor';
 if not found then raise exception 'Role missing'; end if;
 update public.users set revoked_before=clock_timestamp() where id=staff;
 insert into public.audit_logs(action,resource_type,resource_id) values('grant.auditor','staff',staff::text);
end $$;
commit;
```

5. Sign in again at the admin /login page, complete the authenticator challenge and verify access to /audit. Confirm status changes are denied for auditors. Check admin.login in immutable audit history. Both a live verified TOTP factor and an AAL2 session less than eight hours old are required.
6. For offboarding, disable admin_users.enabled, remove grants, advance users.revoked_before and insert a matching audit event in one privileged transaction. Revoke all provider sessions and remove factors only after disabling access. Lost authenticators require operator identity review. Never bypass MFA.
