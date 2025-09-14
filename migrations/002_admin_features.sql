-- Migration 002: Admin Features Enhancement
-- Add user roles, event templates, and admin features support

-- Update users table to include role and status
ALTER TABLE users 
ADD COLUMN role STRING DEFAULT 'user',
ADD COLUMN status STRING DEFAULT 'active',
ADD COLUMN updated_at TIMESTAMPTZ DEFAULT now();

-- Create event_templates table
CREATE TABLE IF NOT EXISTS event_templates (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  name STRING NOT NULL,
  description STRING,
  category STRING,
  default_data JSONB DEFAULT '{}'::jsonb,
  created_by UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  is_public BOOL DEFAULT false,
  created_at TIMESTAMPTZ DEFAULT now(),
  updated_at TIMESTAMPTZ DEFAULT now()
);

-- Create export_jobs table for data export functionality
CREATE TABLE IF NOT EXISTS export_jobs (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  data_type STRING NOT NULL,
  format STRING NOT NULL,
  status STRING DEFAULT 'pending',
  file_path STRING,
  download_url STRING,
  filters JSONB DEFAULT '{}'::jsonb,
  expires_at TIMESTAMPTZ NOT NULL,
  created_at TIMESTAMPTZ DEFAULT now(),
  completed_at TIMESTAMPTZ
);

-- Create analytics_cache table for advanced analytics
CREATE TABLE IF NOT EXISTS analytics_cache (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  cache_key STRING NOT NULL UNIQUE,
  data JSONB NOT NULL,
  expires_at TIMESTAMPTZ NOT NULL,
  created_at TIMESTAMPTZ DEFAULT now()
);

-- Create audit_logs table for enhanced auditing
CREATE TABLE IF NOT EXISTS audit_logs (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id UUID REFERENCES users(id),
  action STRING NOT NULL,
  resource_type STRING NOT NULL,
  resource_id UUID,
  old_values JSONB,
  new_values JSONB,
  ip_address STRING,
  user_agent STRING,
  created_at TIMESTAMPTZ DEFAULT now()
);

-- Add indexes for performance
CREATE INDEX IF NOT EXISTS idx_users_role ON users (role);
CREATE INDEX IF NOT EXISTS idx_users_status ON users (status);
CREATE INDEX IF NOT EXISTS idx_event_templates_category ON event_templates (category);
CREATE INDEX IF NOT EXISTS idx_event_templates_created_by ON event_templates (created_by);
CREATE INDEX IF NOT EXISTS idx_export_jobs_user_id ON export_jobs (user_id);
CREATE INDEX IF NOT EXISTS idx_export_jobs_status ON export_jobs (status);
CREATE INDEX IF NOT EXISTS idx_analytics_cache_key ON analytics_cache (cache_key);
CREATE INDEX IF NOT EXISTS idx_analytics_cache_expires ON analytics_cache (expires_at);
CREATE INDEX IF NOT EXISTS idx_audit_logs_user_id ON audit_logs (user_id);
CREATE INDEX IF NOT EXISTS idx_audit_logs_resource ON audit_logs (resource_type, resource_id);
CREATE INDEX IF NOT EXISTS idx_audit_logs_created_at ON audit_logs (created_at);

-- Insert default admin user (update existing organizer user)
UPDATE users 
SET role = 'admin', status = 'active' 
WHERE email = 'organizer@example.com';

-- Insert some default event templates
INSERT INTO event_templates (id, name, description, category, default_data, created_by, is_public) VALUES
(
  gen_random_uuid(),
  'Tech Conference Template',
  'Template for technology conferences',
  'technology',
  '{"venue_type": "convention_center", "capacity": 500, "is_seated": true, "metadata": {"category": "technology", "price_cents": 5000}}'::jsonb,
  (SELECT id FROM users WHERE role = 'admin' LIMIT 1),
  true
),
(
  gen_random_uuid(),
  'Music Concert Template',
  'Template for music concerts and festivals',
  'music',
  '{"venue_type": "outdoor", "capacity": 1000, "is_seated": false, "metadata": {"category": "music", "price_cents": 7500}}'::jsonb,
  (SELECT id FROM users WHERE role = 'admin' LIMIT 1),
  true
),
(
  gen_random_uuid(),
  'Workshop Template',
  'Template for educational workshops',
  'education',
  '{"venue_type": "classroom", "capacity": 30, "is_seated": true, "metadata": {"category": "education", "price_cents": 2500}}'::jsonb,
  (SELECT id FROM users WHERE role = 'admin' LIMIT 1),
  true
);

-- Add constraints
ALTER TABLE users ADD CONSTRAINT check_user_role CHECK (role IN ('admin', 'organizer', 'user', 'moderator'));
ALTER TABLE users ADD CONSTRAINT check_user_status CHECK (status IN ('active', 'inactive', 'suspended', 'banned'));
ALTER TABLE export_jobs ADD CONSTRAINT check_export_data_type CHECK (data_type IN ('events', 'users', 'bookings', 'analytics'));
ALTER TABLE export_jobs ADD CONSTRAINT check_export_format CHECK (format IN ('csv', 'json', 'excel'));
ALTER TABLE export_jobs ADD CONSTRAINT check_export_status CHECK (status IN ('pending', 'processing', 'completed', 'failed'));
