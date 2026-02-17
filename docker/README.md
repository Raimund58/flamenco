# Flamenco Worker Docker Image

Docker image for running a Flamenco worker with support for file-management, misc, mkdir,
film-delivery, and blender-editorial task types.

## Build

From the `docker/` directory:

```bash
docker build -f Dockerfile.flamenco-worker -t flamenco-worker .
```

```bash
docker build -f Dockerfile.flamenco-worker -t fsiddi/flamenco-worker:latest .
```

## Push to Docker Hub

1. Log in to Docker Hub:

   ```bash
   docker login
   ```

2. Push the image:

   ```bash
   docker push fsiddi/flamenco-worker:latest
   ```

To push a specific version tag:

```bash
docker tag fsiddi/flamenco-worker:latest fsiddi/flamenco-worker:3.9-alpha2
docker push fsiddi/flamenco-worker:3.9-alpha2
```

## Run with Docker Compose

1. Copy the example environment file and edit it with your values:

   ```bash
   cp .env.example .env
   ```

2. Start the worker:

   ```bash
   docker compose up -d
   ```

The `.env` file is ignored by git and should not be committed.
