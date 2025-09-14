set -e
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' 
echo -e "${GREEN}Starting Evently Backend with CockroachDB...${NC}"
export DB_HOST="vaideeka-evently-15912.j77.aws-ap-south-1.cockroachlabs.cloud"
export DB_PORT="26257"
export DB_USER="admin_evently"
export DB_PASSWORD="buehwmWbs84ALSkVsDt-tg"
export DB_NAME="defaultdb"
export SERVER_HOST="0.0.0.0"
export SERVER_PORT="8080"
export ENV="production"
export JWT_SECRET="evently-jwt-secret-key-change-in-production"
export LOG_LEVEL="info"
export LOG_FORMAT="json"
export LOG_OUTPUT="stdout"
export REDIS_HOST="localhost"
export REDIS_PORT="6379"
export REDIS_PASSWORD=""
export REDIS_DB="0"
echo -e "${YELLOW}Configuration:${NC}"
echo -e "${YELLOW}  Database: CockroachDB at $DB_HOST:$DB_PORT${NC}"
echo -e "${YELLOW}  Server: $SERVER_HOST:$SERVER_PORT${NC}"
echo -e "${YELLOW}  Environment: $ENV${NC}"
echo -e "${YELLOW}  Redis: $REDIS_HOST:$REDIS_PORT${NC}"
if ! nc -z $REDIS_HOST $REDIS_PORT 2>/dev/null; then
    echo -e "${YELLOW}Warning: Redis is not running at $REDIS_HOST:$REDIS_PORT${NC}"
    echo -e "${YELLOW}The application will start but rate limiting and caching will not work.${NC}"
    echo -e "${YELLOW}To start Redis: docker run -d -p 6379:6379 redis:7-alpine${NC}"
fi
if [ ! -f "go.sum" ]; then
    echo -e "${YELLOW}Installing dependencies...${NC}"
    go mod download
fi
echo -e "${GREEN}Starting Evently API Server...${NC}"
echo -e "${YELLOW}API will be available at: http://localhost:8080${NC}"
echo -e "${YELLOW}Health check: http://localhost:8080/health${NC}"
echo -e "${YELLOW}API docs: http://localhost:8080/api/v1/events${NC}"
echo ""
echo -e "${GREEN}Press Ctrl+C to stop the server${NC}"
echo ""
go run cmd/server/main.go
