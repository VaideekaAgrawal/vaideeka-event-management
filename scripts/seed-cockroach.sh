set -e
DB_HOST=${DB_HOST:-vaideeka-evently-15912.j77.aws-ap-south-1.cockroachlabs.cloud}
DB_PORT=${DB_PORT:-26257}
DB_USER=${DB_USER:-admin_evently}
DB_PASSWORD=${DB_PASSWORD:-buehwmWbs84ALSkVsDt-tg}
DB_NAME=${DB_NAME:-defaultdb}
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' 
echo -e "${GREEN}Starting database seeding for CockroachDB...${NC}"
if ! command -v psql &> /dev/null; then
    echo -e "${RED}Error: psql is not installed or not in PATH${NC}"
    exit 1
fi
export PGPASSWORD="$DB_PASSWORD"
CONNECTION_STRING="postgres://$DB_USER@$DB_HOST:$DB_PORT/$DB_NAME?sslmode=verify-full"
echo -e "${YELLOW}Connecting to CockroachDB: $DB_HOST:$DB_PORT/$DB_NAME${NC}"
if ! psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" -c '\q' 2>/dev/null; then
    echo -e "${RED}Error: Cannot connect to CockroachDB. Please check your connection parameters.${NC}"
    exit 1
fi
echo -e "${YELLOW}Creating seed data...${NC}"
echo -e "${YELLOW}Creating sample users...${NC}"
psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" << EOF
INSERT INTO users (id, email, name, phone, metadata, created_at) VALUES
    ('550e8400-e29b-41d4-a716-446655440000', 'john@example.com', 'John Doe', '+1234567890', '{"role": "user"}', NOW()),
    ('550e8400-e29b-41d4-a716-446655440001', 'jane@example.com', 'Jane Smith', '+1234567891', '{"role": "user"}', NOW()),
    ('550e8400-e29b-41d4-a716-446655440002', 'organizer@example.com', 'Event Organizer', '+1234567892', '{"role": "organizer"}', NOW())
ON CONFLICT (email) DO NOTHING;
EOF
echo -e "${YELLOW}Creating sample events...${NC}"
psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" << EOF
INSERT INTO events (id, organizer_id, name, venue, address, start_time, end_time, capacity, tickets_sold, is_seated, metadata, created_at) VALUES
    ('660e8400-e29b-41d4-a716-446655440000', '550e8400-e29b-41d4-a716-446655440002', 'Tech Conference 2024', 'Convention Center', '123 Tech St, San Francisco, CA', '2024-06-15 09:00:00+00', '2024-06-15 18:00:00+00', 500, 0, false, '{"price_cents": 5000, "category": "technology"}', NOW()),
    ('660e8400-e29b-41d4-a716-446655440001', '550e8400-e29b-41d4-a716-446655440002', 'Music Festival 2024', 'Central Park', '456 Music Ave, New York, NY', '2024-07-20 14:00:00+00', '2024-07-20 23:00:00+00', 1000, 0, true, '{"price_cents": 7500, "category": "music"}', NOW()),
    ('660e8400-e29b-41d4-a716-446655440002', '550e8400-e29b-41d4-a716-446655440002', 'Workshop: Go Programming', 'Tech Hub', '789 Code Blvd, Seattle, WA', '2024-05-10 10:00:00+00', '2024-05-10 16:00:00+00', 30, 0, true, '{"price_cents": 2500, "category": "education"}', NOW())
ON CONFLICT (id) DO NOTHING;
EOF
echo -e "${YELLOW}Creating seats for seated events...${NC}"
psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" << EOF
-- Create seats for Music Festival (simplified - 50 seats)
INSERT INTO seats (id, event_id, seat_label, section, row_label, status, created_at)
SELECT 
    gen_random_uuid(),
    '660e8400-e29b-41d4-a716-446655440001',
    'A' || row_num || seat_num,
    'A',
    'Row ' || row_num,
    'available',
    NOW()
FROM generate_series(1, 10) AS row_num, generate_series(1, 5) AS seat_num
ON CONFLICT (event_id, seat_label) DO NOTHING;
-- Create seats for Go Workshop (30 seats)
INSERT INTO seats (id, event_id, seat_label, section, row_label, status, created_at)
SELECT 
    gen_random_uuid(),
    '660e8400-e29b-41d4-a716-446655440002',
    'A' || row_num || seat_num,
    'A',
    'Row ' || row_num,
    'available',
    NOW()
FROM generate_series(1, 10) AS row_num, generate_series(1, 3) AS seat_num
ON CONFLICT (event_id, seat_label) DO NOTHING;
EOF
echo -e "${GREEN}✓ Sample users created${NC}"
echo -e "${GREEN}✓ Sample events created${NC}"
echo -e "${GREEN}✓ Seats created for seated events${NC}"
echo -e "${YELLOW}Verifying seed data...${NC}"
USER_COUNT=$(psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" -t -c "SELECT COUNT(*) FROM users;" | xargs)
EVENT_COUNT=$(psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" -t -c "SELECT COUNT(*) FROM events;" | xargs)
SEAT_COUNT=$(psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" -t -c "SELECT COUNT(*) FROM seats;" | xargs)
echo -e "${GREEN}✓ Users in database: $USER_COUNT${NC}"
echo -e "${GREEN}✓ Events in database: $EVENT_COUNT${NC}"
echo -e "${GREEN}✓ Seats in database: $SEAT_COUNT${NC}"
echo -e "${YELLOW}Sample events created:${NC}"
psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" -c "SELECT id, name, capacity, is_seated FROM events ORDER BY created_at;"
unset PGPASSWORD
echo -e "${GREEN}Database seeding completed successfully!${NC}"
echo -e "${YELLOW}You can now start the Evently backend with the CockroachDB configuration.${NC}"
