# Docker Labs

Solutions for two Docker labs: containers, images, Dockerfiles, volumes, networking and Docker Compose.

## Requirements

- Docker with the Compose plugin
- Commands below assume a Linux shell and are run from the repository root

## Day 1: Container basics

### 1. hello-world

```bash
docker run --name hello hello-world
docker ps -a        # status: Exited (0), the program finished successfully
docker rm hello
docker rmi hello-world
```

### 2. Interactive Ubuntu

```bash
docker run -it --name ubuntu-test ubuntu bash
# inside the container:
#   echo docker
#   touch hello-docker
#   exit
docker rm ubuntu-test
docker container prune    # removes ALL stopped containers
```

`hello-docker` is lost when the container is removed, because it lived in the container's writable layer.

### 3. MySQL

```bash
docker run -d --name app-database -e MYSQL_ROOT_PASSWORD='P4sSw0rd0!' mysql:latest
```

The password comes from the lab sheet. Do not reuse it anywhere real.

### 4. Static files in Nginx

```bash
docker run -d --name nginx-lab1 -p 8085:80 nginx
echo "<h1>Hello from Docker Lab 1</h1>" > index.html
docker cp index.html nginx-lab1:/usr/share/nginx/html/index.html
```

Open http://localhost:8085

## Day 2: Images, networking and Compose

| Folder | Topic |
|--------|-------|
| `p1` | Custom Nginx image listening on port 8080 |
| `p2` | Flask app in a container |
| `p3` | `ENTRYPOINT` and `CMD` with `sleep` |
| `p4` | Go visitor counter with Redis, multi-stage build (sample app) |
| `p6` | Static HTML served from a bind mount |
| `p8` | Compose stack: WordPress, MySQL, phpMyAdmin |

### 1. Custom Nginx

```bash
docker build -t my-nginx-8080 ./p1
docker run -d --name web1 -p 8080:8080 my-nginx-8080
```

### 2. Flask app

```bash
docker build -t my-flask-app ./p2
docker run -d --name flask1 -p 5000:5000 my-flask-app
```

### 3. Sleeper image

```bash
docker build -t my-sleeper ./p3
docker run --rm my-sleeper        # sleeps 15 seconds
docker run --rm my-sleeper 5      # sleeps 5 seconds
docker run --rm --entrypoint echo my-sleeper "entrypoint overridden"
```

### 4. Go and Redis

```bash
docker network create go-net
docker run -d --name redis --network go-net redis:alpine
docker build -t visitors-app ./p4
docker run -d --name visitors --network go-net -p 8083:8080 visitors-app
```

Open http://localhost:8083

### 5. Push to Docker Hub

```bash
docker login
docker tag my-sleeper YOUR_USER/my-sleeper:v1
docker push YOUR_USER/my-sleeper:v1
docker tag visitors-app YOUR_USER/visitors-app:v1
docker push YOUR_USER/visitors-app:v1
```

### 6. Volumes

```bash
docker run -d --name my-nginx -v "$(pwd)/p6/html:/usr/share/nginx/html:ro" nginx:alpine
docker rm -f my-nginx
docker stop web1    # frees port 8080
docker run -d --name my-nginx2 -p 8080:80 -v "$(pwd)/p6/html:/usr/share/nginx/html:ro" nginx:alpine
```

Open http://localhost:8080

### 7. Bridge network

```bash
docker network create my-bridge
docker run -d --name nginx-a --network my-bridge nginx:alpine
docker run -d --name nginx-b --network my-bridge nginx:alpine
docker exec nginx-a curl http://nginx-b
```

### 8. Compose stack

```bash
cd p8
cp .env.example .env    # then set your own passwords
docker compose up -d
```

- WordPress: http://localhost:8081
- phpMyAdmin: http://localhost:8082

Stop it with `docker compose down`.
