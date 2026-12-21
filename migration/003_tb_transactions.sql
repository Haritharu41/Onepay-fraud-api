CREATE TABLE IF NOT EXISTS tb_transaction (
    n_transaction_id        BIGINT       NOT NULL,
    d_date                  TIMESTAMP    DEFAULT LOCALTIMESTAMP,
    s_merchant_id           VARCHAR(50)  NOT NULL,
    s_order_info            VARCHAR(50),
    s_transaction_reference VARCHAR(70)  NOT NULL,
    s_transaction_type      VARCHAR(50),
    s_currency              VARCHAR(10),
    n_amount                NUMERIC,
    s_response_code         VARCHAR(50),     -- '0' = successful payment
    s_authorisation_code    VARCHAR(50),
    s_card_type             VARCHAR(50),
    s_card_no               VARCHAR(50),
    s_card_exp              VARCHAR(10),
    s_card_no_hash          VARCHAR(64),
    s_customer_id           VARCHAR(50),
    CONSTRAINT tb_transaction_mid_mtf UNIQUE (s_merchant_id, s_transaction_reference)
);

-- index
CREATE INDEX IF NOT EXISTS idx_tb_txn_cust_date
    ON tb_transaction (s_customer_id, d_date, s_response_code)