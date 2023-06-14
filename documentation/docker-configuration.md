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

## Inspect healthcheck logs

```bash
docker inspect --format "{{json .State.Health }}" guided-ui-patient-portal_mongodb_1 | jq
```

Verify that *mongosh* return 1 for the ping test.

For instance:

```bash
# Example output
{
  "Status": "healthy",
  "FailingStreak": 0,
  "Log": [
    {
      "Start": "2023-04-25T11:22:31.90858715Z",
      "End": "2023-04-25T11:22:34.566119936Z",
      "ExitCode": 0,
      "Output": "<...> Using Mongosh:\t\t1.8.0\n\nFor mongosh info see: https://docs.mongodb.com/mongodb-shell/\n\ntest> 1\ntest> "  # test> 1 is the relevant part: it means the test passed
    },
    #...
  ]
  #...
}
```

## Remove dangling images after build

```bash
docker rmi $(docker images -f "dangling=true" -q)
```

## heredocs syntax

To enable execution of multiple command with a single RUN statement inside a Dockerfile with the following syntax:

```Dockerfile
RUN <<EOF
command_1
command_2
EOF
```

Need to update docker or [setup buildkit properly](https://www.docker.com/blog/introduction-to-heredocs-in-dockerfiles/#:~:text=With%20buildkit%20properly,on%20Docker%20Hub.)