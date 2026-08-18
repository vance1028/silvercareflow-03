DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_schema = 'public' AND table_name = 'care_observations' AND column_name = 'value'
    ) THEN
        ALTER TABLE care_observations RENAME COLUMN value TO risk_score;
    END IF;
    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_schema = 'public' AND table_name = 'care_observations' AND column_name = 'unit'
    ) THEN
        ALTER TABLE care_observations RENAME COLUMN unit TO scale;
    END IF;
    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_schema = 'public' AND table_name = 'care_observations' AND column_name = 'limit_value'
    ) THEN
        ALTER TABLE care_observations RENAME COLUMN limit_value TO alert_threshold;
    END IF;
    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_schema = 'public' AND table_name = 'care_observations' AND column_name = 'measured_at'
    ) THEN
        ALTER TABLE care_observations RENAME COLUMN measured_at TO observed_at;
    END IF;
END $$;

DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'care_observations_risk_score_nonnegative') THEN
        ALTER TABLE care_observations
            ADD CONSTRAINT care_observations_risk_score_nonnegative CHECK (risk_score >= 0);
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'care_observations_alert_threshold_nonnegative') THEN
        ALTER TABLE care_observations
            ADD CONSTRAINT care_observations_alert_threshold_nonnegative CHECK (alert_threshold >= 0);
    END IF;
END $$;

ALTER TABLE interventions DROP CONSTRAINT IF EXISTS interventions_kind_check;
UPDATE interventions SET kind = 'reassess' WHERE kind = 'retask';
ALTER TABLE interventions
    ADD CONSTRAINT interventions_kind_check CHECK (kind IN ('reassess', 'repeat_care', 'care_adjustment', 'close_record'));
