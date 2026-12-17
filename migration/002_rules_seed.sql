INSERT INTO tb_fraud_rules (rule_code, rule_name, rule_type, threshold_value, time_window_min, action, priority, created_by) VALUES
('AMT_001', 'Transaction amount over 50M VND',   'AMOUNT_LIMIT', 50000000, NULL, 'REVIEW', 10, 'admin'),
('VEL_001', 'More than 5 transactions in 10 min', 'VELOCITY',     5,        10,   'REJECT', 5,  'admin'),
('CTY_001', 'Transaction from high-risk country', 'COUNTRY',      NULL,     NULL, 'REVIEW', 20, 'admin');
