-- Endpoints belong to instances, never to an application-wide flat string.
ALTER TABLE application_instances
    ADD COLUMN endpoints text[] NOT NULL DEFAULT '{}',
    ADD COLUMN endpoints_pending boolean NOT NULL DEFAULT true;

-- The old application-wide string cannot be safely assigned back to instances.
-- Each instance is refreshed asynchronously after deployment.
ALTER TABLE applications
    DROP COLUMN listening_address,
    DROP COLUMN listening_address_pending;
