set -e
DB_HOST=${DB_HOST:-localhost}
DB_PORT=${DB_PORT:-5432}
DB_USER=${DB_USER:-evently}
DB_PASSWORD=${DB_PASSWORD:-password}
DB_NAME=${DB_NAME:-evently}
MIGRATIONS_DIR=${MIGRATIONS_DIR:-./migrations}
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' 
echo -e "${GREEN}Starting database migration...${NC}"
if ! command -v psql &> /dev/null; then
    echo -e "${RED}Error: psql is not installed or not in PATH${NC}"
    exit 1
fi
export PGPASSWORD="$DB_PASSWORD"
CONNECTION_STRING="postgres://$DB_USER@$DB_HOST:$DB_PORT/$DB_NAME"
echo -e "${YELLOW}Connecting to database: $DB_HOST:$DB_PORT/$DB_NAME${NC}"
if ! psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" -c '\q' 2>/dev/null; then
    echo -e "${RED}Error: Cannot connect to database. Please check your connection parameters.${NC}"
    exit 1
fi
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
echo -e "${YELLOW}Verifying tables...${NC}"
TABLES=$(psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" -t -c "SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = 'public';" | xargs)
echo -e "${GREEN}✓ Found $TABLES tables in database${NC}"
echo -e "${YELLOW}Tables created:${NC}"
psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" -c "SELECT table_name FROM information_schema.tables WHERE table_schema = 'public' ORDER BY table_name;" -t
unset PGPASSWORD
echo -e "${GREEN}Migration process completed!${NC}"
