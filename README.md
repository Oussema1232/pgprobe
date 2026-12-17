# Configuration procedure

**Status: early stage**

## Prerequisites
- clone the repo locally
- Install Docker with compose plugin, Golang version in go.mod file

## Configuration
- Copy `.env.example` to `.env` and add values to the keys
- .env file should never be included in the commits

## Execution:

### Starting postgresql instance
```
docker compose up -d
```

### Health

- Check if the STATUS of the container is healthy with `docker compose ps` command
- Run the command with the variables you already set in `.env` file `docker exec -it CONTAINER_NAME psql -d DB_IN_env_FILE -U USER_IN_env_FILE`
- Run a simple query `SELECT version();`
- exit connection with `exit`command


### Run go app:
```
go run ./cmd/pgprobe
```

### Test go app:
```
go test ./...
```

### Stopping postgresql instance
```
docker compose down 
```
use `docker compose down -v` only if you want to delete the volume that has the data 
if you use it you will lose all the data you created

