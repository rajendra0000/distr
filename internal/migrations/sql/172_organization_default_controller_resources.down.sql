ALTER TABLE Organization
  DROP CONSTRAINT default_controller_resources_check,
  DROP COLUMN default_controller_resources_cpu_request,
  DROP COLUMN default_controller_resources_memory_request,
  DROP COLUMN default_controller_resources_cpu_limit,
  DROP COLUMN default_controller_resources_memory_limit;
