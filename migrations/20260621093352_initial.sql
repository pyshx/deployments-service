-- Create "deployments" table
CREATE TABLE `deployments` (
  `id` text NOT NULL,
  `service` text NOT NULL,
  `status` text NOT NULL,
  `duration` integer NOT NULL,
  `timestamp` text NOT NULL,
  `commit_sha` text NOT NULL,
  PRIMARY KEY (`id`)
);
-- Create index "idx_deployments_service" to table: "deployments"
CREATE INDEX `idx_deployments_service` ON `deployments` (`service`);
-- Create index "idx_deployments_status" to table: "deployments"
CREATE INDEX `idx_deployments_status` ON `deployments` (`status`);
-- Create index "idx_deployments_timestamp" to table: "deployments"
CREATE INDEX `idx_deployments_timestamp` ON `deployments` (`timestamp`);
