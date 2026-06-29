.PHONY: build run docker-up docker-down clean test

# Build the local Go binary
build:
	go build -o bin/task-queue cmd/server/main.go

# Run the local Go binary
run:
	go run cmd/server/main.go

# Build and start the Docker container
docker-up:
	docker-compose up --build -d

# Stop and remove the Docker container
docker-down:
	docker-compose down

# Clean up local binaries and sqlite DB
clean:
	rm -rf bin/
	rm -f queue.db
	rm -rf data/

# Hit the API with a test job
test:
	curl -X POST -H "Content-Type: application/json" -d '{"type":"test","payload":"hello world"}' http://localhost:8080/jobs
