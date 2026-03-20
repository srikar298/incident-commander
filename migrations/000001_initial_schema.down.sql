-- 000001_initial_schema.down.sql

DROP TABLE IF EXISTS decision_log;
DROP TABLE IF EXISTS hypotheses;
DROP TABLE IF EXISTS timeline_events;
DROP TABLE IF EXISTS actions;
DROP TABLE IF EXISTS incident_participants;
DROP TABLE IF EXISTS incidents;
DROP TABLE IF EXISTS users;
DROP TABLE IF EXISTS organizations;

DROP TYPE IF EXISTS hypothesis_status;
DROP TYPE IF EXISTS participant_role;
DROP TYPE IF EXISTS action_status;
DROP TYPE IF EXISTS incident_status;
DROP TYPE IF EXISTS incident_severity;

DROP FUNCTION IF EXISTS update_updated_at_column();

DROP EXTENSION IF EXISTS "uuid-ossp";
