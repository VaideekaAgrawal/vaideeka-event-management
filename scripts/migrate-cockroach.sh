set -e
DB_HOST=${DB_HOST:-vaideeka-evently-15912.j77.aws-ap-south-1.cockroachlabs.cloud}
DB_PORT=${DB_PORT:-26257}
DB_USER=${DB_USER:-admin_evently}
DB_PASSWORD=${DB_PASSWORD:-buehwmWbs84ALSkVsDt-tg}
DB_NAME=${DB_NAME:-defaultdb}
MIGRATIONS_DIR=${MIGRATIONS_DIR:-./migrations}
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' 
echo -e "${GREEN}Starting database migration to CockroachDB...${NC}"
if ! command -v psql &> /dev/null; then
    echo -e "${RED}Error: psql is not installed or not in PATH${NC}"
    exit 1
fi
export PGPASSWORD="$DB_PASSWORD"
CONNECTION_STRING="postgres://$DB_USER@$DB_HOST:$DB_PORT/$DB_NAME?sslmode=verify-full"
echo -e "${YELLOW}Connecting to CockroachDB: $DB_HOST:$DB_PORT/$DB_NAME${NC}"
if ! psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" -c '\q' 2>/dev/null; then
    echo -e "${RED}Error: Cannot connect to CockroachDB. Please check your connection parameters.${NC}"
    echo -e "${YELLOW}Make sure:${NC}"
    echo -e "${YELLOW}1. Your IP address is whitelisted in CockroachDB${NC}"
    echo -e "${YELLOW}2. SSL certificates are properly configured${NC}"
    echo -e "${YELLOW}3. Network connectivity to CockroachDB is available${NC}"
    exit 1
fi
echo -e "${GREEN}✓ Connected to CockroachDB successfully${NC}"
echo -e "${YELLOW}Running migrations from $MIGRATIONS_DIR${NC}"
for migration_file in "$MIGRATIONS_DIR"/*.sql; do
    if [ -f "$migration_file" ]; then
        echo -e "${YELLOW}Running migration: $(basename "$migration_file")${NC}"
        if psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" -f "$migration_file"; then
            echo -e "${GREEN}✓ Migration $(basename "$migration_file") completed successfully${NC}"
        else
            echo -e "${RED}✗ Migration $(basename "$migration_file") failed${NC}"
            exit 1
        fi
    fi
done
echo -e "${GREEN}All migrations completed successfully!${NC}"
echo -e "${YELLOW}Verifying tables in CockroachDB...${NC}"
TABLES=$(psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" -t -c "SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = 'public';" | xargs)
echo -e "${GREEN}✓ Found $TABLES tables in database${NC}"
echo -e "${YELLOW}Tables created:${NC}"
psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" -c "SELECT table_name FROM information_schema.tables WHERE table_schema = 'public' ORDER BY table_name;" -t
echo -e "${YELLOW}Database information:${NC}"
psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" -c "SELECT version();"
unset PGPASSWORD
echo -e "${GREEN}Migration process completed successfully!${NC}"
echo -e "${YELLOW}Your Evently backend is now ready to connect to CockroachDB.${NC}"
