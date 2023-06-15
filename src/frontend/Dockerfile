FROM node:20-alpine3.16 AS build-stage

WORKDIR /react-ui

COPY package.json package-lock.json ./

# Added cache for npm install to avoid downloading dependencies every time
RUN --mount=type=cache,target=/var/cache/npm\
    npm ci --ignore-scripts

COPY ./src ./src
COPY ./public ./public
COPY ./tsconfig.json ./

RUN npm run build

FROM nginx:1.23.4-alpine3.17-slim

RUN rm -rf /usr/share/nginx/html/*

COPY ./nginx.conf /etc/nginx/nginx.conf
COPY --chown=nginx:nginx --from=build-stage /react-ui/build/ /usr/share/nginx/html

RUN chown -R nginx:nginx /var/cache/nginx && \
        chown -R nginx:nginx /var/log/nginx && \
        chown -R nginx:nginx /etc/nginx/conf.d
RUN touch /var/run/nginx.pid && \
        chown -R nginx:nginx /var/run/nginx.pid

USER nginx
EXPOSE 80
ENTRYPOINT [ "nginx", "-g", "daemon off;" ]