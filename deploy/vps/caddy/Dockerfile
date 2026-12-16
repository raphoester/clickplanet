FROM public.ecr.aws/docker/library/caddy:2.11-builder-alpine AS build

RUN xcaddy build --with github.com/caddy-dns/cloudflare

FROM public.ecr.aws/docker/library/caddy:2.11-alpine

COPY --from=build /usr/bin/caddy /usr/bin/caddy
