CREATE TABLE IF NOT EXISTS staff_members (
    id uuid PRIMARY KEY,
    name text NOT NULL,
    role text NOT NULL CHECK (role IN ('caregiver', 'nurse', 'quality_reviewer', 'care_supervisor')),
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS care_plans (
    id uuid PRIMARY KEY,
    code text NOT NULL UNIQUE,
    name text NOT NULL,
    status text NOT NULL CHECK (status IN ('draft', 'scheduled', 'active', 'closed')),
    timezone text NOT NULL,
    starts_at timestamptz NOT NULL,
    ends_at timestamptz NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    created_by uuid NOT NULL REFERENCES staff_members(id),
    created_at timestamptz NOT NULL DEFAULT now(),
    CHECK (ends_at > starts_at)
);

CREATE TABLE IF NOT EXISTS plan_residents (
    id uuid PRIMARY KEY,
    plan_id uuid NOT NULL REFERENCES care_plans(id) ON DELETE CASCADE,
    code text NOT NULL,
    room_label text NOT NULL,
    required_tasks integer NOT NULL CHECK (required_tasks > 0),
    completed_tasks integer NOT NULL DEFAULT 0 CHECK (completed_tasks >= 0),
    UNIQUE (plan_id, code)
);

CREATE TABLE IF NOT EXISTS assignments (
    id uuid PRIMARY KEY,
    plan_id uuid NOT NULL REFERENCES care_plans(id) ON DELETE CASCADE,
    resident_id uuid NOT NULL REFERENCES plan_residents(id) ON DELETE CASCADE,
    staff_id uuid NOT NULL REFERENCES staff_members(id),
    status text NOT NULL CHECK (status IN ('planned','active','completed','cancelled')),
    starts_at timestamptz NOT NULL,
    ends_at timestamptz NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    UNIQUE (resident_id, starts_at),
    CHECK (ends_at > starts_at)
);

CREATE TABLE IF NOT EXISTS care_tasks (
    id uuid PRIMARY KEY,
    plan_id uuid NOT NULL REFERENCES care_plans(id),
    resident_id uuid NOT NULL REFERENCES plan_residents(id),
    task_code text NOT NULL UNIQUE,
    status text NOT NULL CHECK (status IN ('planned', 'completed', 'handoff_pending', 'accepted', 'in_progress', 'verified', 'rejected', 'archived')),
    completed_at timestamptz,
    accepted_at timestamptz,
    expires_at timestamptz NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS handoff_events (
    id uuid PRIMARY KEY,
    care_task_id uuid NOT NULL REFERENCES care_tasks(id) ON DELETE CASCADE,
    from_staff uuid REFERENCES staff_members(id),
    to_staff uuid NOT NULL REFERENCES staff_members(id),
    location text NOT NULL,
    recorded_at timestamptz NOT NULL,
    note text NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS care_rounds (
    id uuid PRIMARY KEY,
    code text NOT NULL UNIQUE,
    status text NOT NULL CHECK (status IN ('planned', 'running', 'completed', 'cancelled')),
    method text NOT NULL,
    capacity integer NOT NULL CHECK (capacity > 0),
    started_at timestamptz,
    completed_at timestamptz,
    version bigint NOT NULL DEFAULT 1
);

CREATE TABLE IF NOT EXISTS care_round_tasks (
    care_round_id uuid NOT NULL REFERENCES care_rounds(id) ON DELETE CASCADE,
    care_task_id uuid NOT NULL REFERENCES care_tasks(id),
    PRIMARY KEY (care_round_id, care_task_id)
);

CREATE TABLE IF NOT EXISTS care_observations (
    id uuid PRIMARY KEY,
    care_task_id uuid NOT NULL REFERENCES care_tasks(id),
    care_round_id uuid NOT NULL REFERENCES care_rounds(id),
    recorded_by uuid NOT NULL REFERENCES staff_members(id),
    status text NOT NULL CHECK (status IN ('pending', 'verified', 'rejected')),
    value numeric(18,6) NOT NULL,
    unit text NOT NULL,
    limit_value numeric(18,6) NOT NULL,
    measured_at timestamptz NOT NULL,
    reviewed_at timestamptz,
    version bigint NOT NULL DEFAULT 1,
    UNIQUE (care_task_id, care_round_id)
);

CREATE TABLE IF NOT EXISTS interventions (
    id uuid PRIMARY KEY,
    care_task_id uuid NOT NULL REFERENCES care_tasks(id),
    kind text NOT NULL CHECK (kind IN ('retask', 'repeat_care', 'care_adjustment', 'close_record')),
    status text NOT NULL CHECK (status IN ('open', 'in_progress', 'closed')),
    reason text NOT NULL,
    due_at timestamptz NOT NULL,
    closed_at timestamptz,
    UNIQUE (care_task_id, kind, status)
);

CREATE TABLE IF NOT EXISTS audit_events (
    id uuid PRIMARY KEY,
    request_id text NOT NULL,
    staff_id uuid REFERENCES staff_members(id),
    object_type text NOT NULL,
    object_id uuid NOT NULL,
    action text NOT NULL,
    outcome text NOT NULL,
    detail jsonb NOT NULL DEFAULT '{}'::jsonb,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS idempotency_keys (
    key text PRIMARY KEY,
    request_hash text NOT NULL,
    response_code integer NOT NULL,
    response_body jsonb NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS care_tasks_plan_status_idx ON care_tasks(plan_id, status);
CREATE INDEX IF NOT EXISTS care_tasks_expiry_idx ON care_tasks(status, expires_at);
CREATE INDEX IF NOT EXISTS handoff_task_time_idx ON handoff_events(care_task_id, recorded_at DESC);
CREATE INDEX IF NOT EXISTS observations_status_idx ON care_observations(status, measured_at);
CREATE INDEX IF NOT EXISTS interventions_due_idx ON interventions(status, due_at);
CREATE INDEX IF NOT EXISTS audit_object_idx ON audit_events(object_type, object_id, created_at DESC);
