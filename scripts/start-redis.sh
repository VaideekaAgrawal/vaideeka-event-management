set -e
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' 
echo -e "${GREEN}Starting Redis for Evently Backend...${NC}"
if nc -z localhost 6379 2>/dev/null; then
    echo -e "${YELLOW}Redis is already running on localhost:6379${NC}"
    exit 0
fi
if command -v docker &> /dev/null; then
    echo -e "${YELLOW}Starting Redis with Docker...${NC}"
    docker run -d --name evently-redis -p 6379:6379 redis:7-alpine
    if [ $? -eq 0 ]; then
        echo -e "${GREEN}✓ Redis started successfully with Docker${NC}"
        echo -e "${YELLOW}Redis is available at localhost:6379${NC}"
        echo -e "${YELLOW}To stop Redis: docker stop evently-redis${NC}"
        echo -e "${YELLOW}To remove Redis: docker rm evently-redis${NC}"
    else
        echo -e "${RED}Failed to start Redis with Docker${NC}"
        exit 1
    fi
else
    echo -e "${RED}Docker is not available. Please install Docker or start Redis manually.${NC}"
    echo -e "${YELLOW}Alternative options:${NC}"
    echo -e "${YELLOW}1. Install Redis locally: brew install redis (macOS) or apt-get install redis-server (Ubuntu)${NC}"
    echo -e "${YELLOW}2. Use a Redis cloud service like Redis Cloud or AWS ElastiCache${NC}"
    echo -e "${YELLOW}3. The application will work without Redis but without caching and rate limiting${NC}"
    exit 1
fi
