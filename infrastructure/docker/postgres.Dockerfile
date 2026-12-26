FROM postgres:16-alpine
COPY --chmod=0644 infrastructure/docker/local-auth-bootstrap.sql /docker-entrypoint-initdb.d/01-auth.sql
COPY --chmod=0644 supabase/migrations/*.sql /docker-entrypoint-initdb.d/
COPY --chmod=0755 infrastructure/docker/local-health-role.sh /docker-entrypoint-initdb.d/zz-local-health-role.sh
