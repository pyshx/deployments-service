# Atlas drives versioned migrations. schema.sql is the desired state; `atlas
# migrate diff` compares it against the existing migrations and writes the delta
# into migrations/. The app applies those files itself at startup, so Atlas is
# only needed when changing the schema, never just to run the service.

env "local" {
  # Desired schema, shared with sqlc.
  src = "file://internal/infrastructure/sqlite/schema.sql"

  # Target database for `atlas migrate apply` / `status`. The app applies these
  # same migrations on startup, so this is only for running Atlas by hand.
  url = "sqlite://data/deployments.db?_fk=1"

  # Throwaway database Atlas uses to compute diffs.
  dev = "sqlite://dev?mode=memory&_fk=1"

  migration {
    dir = "file://migrations"
  }

  format {
    migrate {
      diff = "{{ sql . \"  \" }}"
    }
  }
}
