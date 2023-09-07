# Dokcer configuration

## Run (docker-compose)

A `.env` file in the project root directory is required (see `.env.example`).
Note that the `docker-compose` file creates a volume for the database, so the
database will persist between runs. For more information see https://docs.docker.com/storage/volumes/.

Run

```bash
# From the project root directory
docker-compose up
```

Build & run

```bash
# From the project root directory
docker-compose up --build
```


## Remove dangling images after build

```bash
docker rmi $(docker images -f "dangling=true" -q)
```
