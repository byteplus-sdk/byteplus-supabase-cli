# Database and SQL development through Remote MCP

## Discover before writing

1. Resolve workspace, branch, and region through read-only tools.
2. Inspect `list_tables`, `list_extensions`, `list_migrations`, and
   `get_database_advisors` as applicable.
3. Inspect existing columns, constraints, indexes, and RLS before proposing
   a schema change. If introspection needs SQL, obtain permission to use
   `execute_sql`; it is unavailable in a read-only session.
4. Present the change, locking/availability risks, rollback or repair
   direction, and validation steps.

Do not assume every tool starting with `list_` has `count`/`offset`.
For arbitrary SQL, bound rows explicitly with SQL `LIMIT` and use a
deterministic order. A SQL LIMIT is not a substitute for tool pagination
when that tool separately declares paging inputs.

## Design rules

- Prefer primary keys, explicit foreign keys, and unique constraints over
  application-only integrity checks.
- Use appropriate types and nullability; avoid storing identifiers or
  timestamps as unvalidated strings.
- Create indexes for demonstrated access paths. Check existing indexes
  and write overhead before adding more.
- Define RLS and role grants alongside tables exposed through Data APIs.
- Do not insert service credentials or personal data into examples.

## Migration workflow

Use `apply_migration` for a named, reviewed schema change when exposed:

```json
{
  "workspace_id": "<workspace-id>",
  "branch_id": "<branch-id>",
  "region": "ap-southeast-1",
  "name": "add_task_status",
  "query": "ALTER TABLE public.tasks ADD COLUMN status text;"
}
```

This is a mutation example, not permission to execute it.
Inspect whether the table/column already exists and whether backfilling or
constraints will lock a large table. Do not automatically rerun a migration
after a timeout: inspect schema and migration history first.

Use `execute_sql` only for authorized SQL. Separate inspection, DDL, DML,
and destructive SQL. For updates/deletes, preview affected rows using the
same predicate and agree on the intended scope before writing.
Use transactions where compatible with the operation, but do not claim
transactional rollback for external actions or all DDL.

## Validation and delivery

- Verify the affected schema, constraints, and safe sample queries.
- Review advisors and RLS after changes.
- Generate TypeScript definitions with `generate_typescript_types` when
  the live tool supports the required schemas.
- Report executed statements/migrations, target IDs, and verification.
- If editing application code is needed but no filesystem/code-editing
  tools are available, provide a patch or explanation rather than claiming
  to have modified or deployed the application.
