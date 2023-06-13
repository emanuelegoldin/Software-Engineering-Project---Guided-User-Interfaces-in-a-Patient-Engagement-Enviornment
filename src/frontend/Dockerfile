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
RUN addgroup -S nonroot \
    && adduser -S nonroot -G nonroot

RUN rm -rf /usr/share/nginx/html/*

COPY ./nginx.conf /etc/nginx/nginx.conf
COPY --from=build-stage /react-ui/build/ /usr/share/nginx/html

USER nonroot
EXPOSE 3000 80
ENTRYPOINT [ "nginx", "-g", "daemon off;" ]