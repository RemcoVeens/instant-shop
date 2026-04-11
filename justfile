container_name := "instant_shop_rabbitmq"
image := "rabbitmq:3.13-management"

start:
    @if docker inspect {{container_name}} > /dev/null 2>&1; then \
        echo "Starting {{container_name}} container..."; \
        docker start {{container_name}}; \
    else \
        echo "{{container_name}} container not found, creating a new one..."; \
        docker run -d --name {{container_name}} -p 5672:5672 -p 15672:15672 {{image}}; \
    fi

stop:
    @echo "Stopping {{container_name}} container..."
    docker stop {{container_name}}

logs:
    @echo "Fetching logs for {{container_name}} container..."
    docker logs -f {{container_name}}

check:
    gosec -quiet ./...
    staticcheck ./...
