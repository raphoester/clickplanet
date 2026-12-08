FROM --platform=linux/amd64 node:23.3.0-alpine3.19 AS build

WORKDIR /usr/src/repo/apps/frontend

COPY packages /usr/src/repo/packages
COPY apps/frontend .

RUN npm ci
RUN npm run build

FROM --platform=linux/amd64 nginx:1.27-alpine3.20 AS prod

COPY --from=build /usr/src/repo/apps/frontend/dist /usr/share/nginx/html

RUN rm /etc/nginx/conf.d/default.conf
COPY --from=build /usr/src/repo/apps/frontend/nginx.conf /etc/nginx/conf.d/nginx.conf

EXPOSE 80

CMD ["nginx", "-g", "daemon off;"]
