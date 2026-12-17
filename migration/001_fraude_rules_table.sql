CREATE TABLE tb_fraud_rules (
    rule_id         BIGSERIAL PRIMARY KEY,
    rule_code       VARCHAR(50)   NOT NULL UNIQUE,
    rule_name       VARCHAR(200)  NOT NULL,
    description     VARCHAR(1000),
    rule_type       VARCHAR(30)   NOT NULL,   -- AMOUNT_LIMIT | VELOCITY | BLACKLIST | COUNTRY
    threshold_value NUMERIC(18,2),
    time_window_min INTEGER,                  -- required when rule_type = VELOCITY
    action          VARCHAR(10)   NOT NULL,   -- ALLOW | REVIEW | REJECT
    priority        INTEGER       NOT NULL DEFAULT 100,
    status          VARCHAR(10)   NOT NULL DEFAULT 'ACTIVE', -- ACTIVE | INACTIVE
    created_by      VARCHAR(50)   NOT NULL,
    created_at      TIMESTAMP     NOT NULL DEFAULT NOW(),
    updated_by      VARCHAR(50),
    updated_at      TIMESTAMP
);