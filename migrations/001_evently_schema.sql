CREATE TABLE IF NOT EXISTS users (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  email STRING UNIQUE NOT NULL,
  name STRING,
  phone STRING,
  metadata JSONB DEFAULT '{}'::jsonb,
  created_at TIMESTAMPTZ DEFAULT now()
);
CREATE TABLE IF NOT EXISTS events (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  organizer_id UUID REFERENCES users(id) NULL,
  name STRING NOT NULL,
  venue STRING,
  address STRING,
  start_time TIMESTAMPTZ,
  end_time TIMESTAMPTZ,
  capacity INT NOT NULL CHECK (capacity >= 0),
  tickets_sold INT DEFAULT 0 CHECK (tickets_sold >= 0),
  is_seated BOOL DEFAULT false,
  metadata JSONB DEFAULT '{}'::jsonb,
  created_at TIMESTAMPTZ DEFAULT now()
);
CREATE TABLE IF NOT EXISTS seats (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  event_id UUID NOT NULL REFERENCES events(id) ON DELETE CASCADE,
  seat_label STRING NOT NULL,
  section STRING,
  row_label STRING,
  status STRING NOT NULL DEFAULT 'available', 
  created_at TIMESTAMPTZ DEFAULT now(),
  UNIQUE (event_id, seat_label)
);
CREATE TABLE IF NOT EXISTS bookings (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  event_id UUID NOT NULL REFERENCES events(id) ON DELETE CASCADE,
  qty INT NOT NULL CHECK (qty > 0),
  status STRING NOT NULL DEFAULT 'active', 
  price_cents INT DEFAULT 0,
  currency STRING DEFAULT 'INR',
  idempotency_key STRING NULL,
  comment STRING,
  created_at TIMESTAMPTZ DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_bookings_idempotency ON bookings (idempotency_key);
CREATE TABLE IF NOT EXISTS seat_bookings (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  booking_id UUID NOT NULL REFERENCES bookings(id) ON DELETE CASCADE,
  seat_id UUID NOT NULL REFERENCES seats(id) ON DELETE CASCADE,
  created_at TIMESTAMPTZ DEFAULT now(),
  UNIQUE (seat_id)
);
CREATE TABLE IF NOT EXISTS waitlist (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  event_id UUID NOT NULL REFERENCES events(id) ON DELETE CASCADE,
  user_id UUID NOT NULL REFERENCES users(id),
  requested_qty INT NOT NULL DEFAULT 1,
  created_at TIMESTAMPTZ DEFAULT now()
);
CREATE TABLE IF NOT EXISTS reservations (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id UUID NOT NULL REFERENCES users(id),
  event_id UUID NOT NULL REFERENCES events(id),
  qty INT NOT NULL CHECK (qty > 0),
  seat_ids JSONB NULL,
  expires_at TIMESTAMPTZ NOT NULL,
  created_at TIMESTAMPTZ DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_reservations_event_expires ON reservations (event_id, expires_at);
CREATE TABLE IF NOT EXISTS booking_audit (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  booking_id UUID NULL,
  event_id UUID NULL,
  user_id UUID NULL,
  action STRING NOT NULL, 
  payload JSONB,
  created_at TIMESTAMPTZ DEFAULT now()
);
CREATE TABLE IF NOT EXISTS event_daily_agg (
  event_id UUID NOT NULL,
  day DATE NOT NULL,
  total_bookings INT DEFAULT 0,
  total_cancellations INT DEFAULT 0,
  net_tickets INT DEFAULT 0,
  revenue_cents BIGINT DEFAULT 0,
  PRIMARY KEY (event_id, day)
);
CREATE INDEX IF NOT EXISTS idx_events_start ON events (start_time);
CREATE INDEX IF NOT EXISTS idx_bookings_event ON bookings (event_id);
CREATE INDEX IF NOT EXISTS idx_bookings_user ON bookings (user_id);
CREATE INDEX IF NOT EXISTS idx_waitlist_event_created ON waitlist (event_id, created_at);
