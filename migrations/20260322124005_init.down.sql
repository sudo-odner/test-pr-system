DROP INDEX IF EXISTS idx_bookings_user_id;
DROP INDEX IF EXISTS idx_unique_active_booking;
DROP TABLE IF EXISTS bookings;
DROP TABLE IF EXISTS slots;
DROP TABLE IF EXISTS schedules;
DROP TABLE IF EXISTS rooms;
DROP TABLE IF EXISTS users;

DROP TYPE IF EXISTS role_type;
DROP TYPE IF EXISTS status_type;
