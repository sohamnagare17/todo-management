# Swagger UI image (CI-4, TRN-6, ARC-12): static container serving the OpenAPI
# specifications in api/ under /docs. Build context: repository root.
#   docker build -f deploy/swagger-ui/Dockerfile -t todo-management/swagger-ui:dev .
FROM swaggerapi/swagger-ui:v5.29.0
LABEL org.opencontainers.image.source="https://github.com/sohamnagare17/todo-management" \
      org.opencontainers.image.description="Swagger UI for the Auth and TODO APIs"
COPY api/auth.yaml api/todo.yaml /usr/share/nginx/html/specs/
ENV BASE_URL=/docs \
    PORT=8080 \
    URLS='[{"url":"specs/auth.yaml","name":"Auth API"},{"url":"specs/todo.yaml","name":"TODO API"}]' \
    URLS_PRIMARY_NAME="TODO API"
# Run as the image's unprivileged nginx user (uid 101): the entrypoint rewrites
# the initializer, nginx config and templates at start-up, so those paths must
# be writable by it, and the pid file moves out of root-owned /run.
RUN chown -R 101:101 /usr/share/nginx/html /etc/nginx/conf.d /etc/nginx/templates /var/cache/nginx \
 && sed -i 's|^pid .*|pid /tmp/nginx.pid;|' /etc/nginx/nginx.conf
USER 101:101
EXPOSE 8080
