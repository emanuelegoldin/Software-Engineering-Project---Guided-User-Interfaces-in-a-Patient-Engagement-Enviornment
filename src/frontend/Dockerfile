FROM node:20-alpine3.16@sha256:46e58f13212d735aec984e8c0606b2759f86492ccce718ffb3ca3f8c6a0c7ca8 as build-stage

WORKDIR /react-ui

COPY package.json package-lock.json ./

# Added cache for npm install to avoid downloading dependencies every time
RUN --mount=type=cache,target=/var/cache/npm\
    npm ci

COPY . .

RUN npm run build

FROM nginx:1.23.4-alpine3.17-slim@sha256:11bf3beaa91524d60236685b2c05063c248d22b60247d63b9c35712cf761f7ed
EXPOSE 3000 80
ENTRYPOINT [ "nginx", "-g", "daemon off;" ]
RUN rm -rf /usr/share/nginx/html/*

COPY ./nginx.conf /etc/nginx/nginx.conf
COPY --from=build-stage /react-ui/build/ /usr/share/nginx/html