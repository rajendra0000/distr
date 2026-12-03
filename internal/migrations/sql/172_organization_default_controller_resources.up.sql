ALTER TABLE Organization
  ADD COLUMN default_controller_resources_cpu_request text,
  ADD COLUMN default_controller_resources_memory_request text,
  ADD COLUMN default_controller_resources_cpu_limit text,
  ADD COLUMN default_controller_resources_memory_limit text,
  ADD CONSTRAINT default_controller_resources_check CHECK (
    (default_controller_resources_cpu_limit IS NULL AND default_controller_resources_memory_limit IS NULL AND default_controller_resources_cpu_request IS NULL AND default_controller_resources_memory_request IS NULL)
    OR
    (default_controller_resources_cpu_limit IS NOT NULL AND default_controller_resources_memory_limit IS NOT NULL AND default_controller_resources_cpu_request IS NOT NULL AND default_controller_resources_memory_request IS NOT NULL)
  );
