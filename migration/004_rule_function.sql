-- Block a payment transaction if the USERID has more than n successful payments within x minutes.
CREATE OR REPLACE FUNCTION is_userid_count(
    p_customer_id      VARCHAR,
    p_merchant_id      VARCHAR,   -- not used by this rule; kept so all rule
    p_amount           NUMERIC,   -- functions share the same signature
    p_mid              VARCHAR,
    p_bank_merchant_id VARCHAR,
    params             VARCHAR
) RETURNS INTEGER
LANGUAGE plpgsql STABLE AS $$
DECLARE
    v_limit      NUMERIC;   -- n
    v_time_range NUMERIC;   -- x (minutes)
    v_past_count BIGINT;
BEGIN
    -- split_part(text, ',', 1) = the first item before the comma.
    -- NULLIF turns an empty string into NULL, because '' cannot be cast to a number.
    v_limit      := NULLIF(trim(split_part(params, ',', 1)), '')::NUMERIC;
    v_time_range := NULLIF(trim(split_part(params, ',', 2)), '')::NUMERIC;

    -- No user, or missing/bad params: the rule cannot be evaluated, so do not block.
    IF p_customer_id IS NULL OR p_customer_id = 'null'
       OR v_limit IS NULL OR v_time_range IS NULL OR v_time_range <= 0 THEN
        RETURN 0;
    END IF;

    SELECT COUNT(*)
      INTO v_past_count
      FROM tb_transaction t
     WHERE t.d_date >= LOCALTIMESTAMP - v_time_range * INTERVAL '1 minute'
       AND t.s_customer_id   = p_customer_id
       AND t.s_response_code = '0';

    -- The current payment counts too: past + 1 > n   is the same as   past >= n
    IF v_past_count + 1 > v_limit THEN
        RETURN 1;
    END IF;
    RETURN 0;
EXCEPTION
    WHEN invalid_text_representation THEN   -- params like 'abc,10'
        RETURN 0;
END;
$$;


-- Block a payment transaction if the USERID's total successful payment amount exceeds n within x minutes.

CREATE OR REPLACE FUNCTION is_userid_amount(
    p_customer_id      VARCHAR,
    p_merchant_id      VARCHAR,
    p_amount           NUMERIC,
    p_mid              VARCHAR,
    p_bank_merchant_id VARCHAR,
    params             VARCHAR
) RETURNS INTEGER
LANGUAGE plpgsql STABLE AS $$
DECLARE
    v_limit      NUMERIC;   -- n (amount)
    v_time_range NUMERIC;   -- x (minutes)
    v_past_sum   NUMERIC;
BEGIN
    v_limit      := NULLIF(trim(split_part(params, ',', 1)), '')::NUMERIC;
    v_time_range := NULLIF(trim(split_part(params, ',', 2)), '')::NUMERIC;

    IF p_customer_id IS NULL OR p_customer_id = 'null'
       OR v_limit IS NULL OR v_time_range IS NULL OR v_time_range <= 0 THEN
        RETURN 0;
    END IF;

    -- SUM is NULL when there are no rows, so COALESCE turns it into 0.
    SELECT COALESCE(SUM(t.n_amount), 0)
      INTO v_past_sum
      FROM tb_transaction t
     WHERE t.d_date >= LOCALTIMESTAMP - v_time_range * INTERVAL '1 minute'
       AND t.s_customer_id   = p_customer_id
       AND t.s_response_code = '0';

    -- 'exceeds n' means strictly greater than n.
    IF v_past_sum + COALESCE(p_amount, 0) > v_limit THEN
        RETURN 1;
    END IF;
    RETURN 0;
EXCEPTION
    WHEN invalid_text_representation THEN
        RETURN 0;
END;
$$;


-- Block a payment transaction if the USERID has made successful payments with n (or more) distinct card numbers within x minutes.

CREATE OR REPLACE FUNCTION is_userid_distinct_card(
    p_customer_id      VARCHAR,
    p_merchant_id      VARCHAR,
    p_amount           NUMERIC,
    p_mid              VARCHAR,
    p_bank_merchant_id VARCHAR,
    p_card_no_hash     VARCHAR,   -- card of the payment being checked
    params             VARCHAR
) RETURNS INTEGER
LANGUAGE plpgsql STABLE AS $$
DECLARE
    v_limit      NUMERIC;   -- n (cards)
    v_time_range NUMERIC;   -- x (minutes)
    v_distinct   BIGINT;
BEGIN
    v_limit      := NULLIF(trim(split_part(params, ',', 1)), '')::NUMERIC;
    v_time_range := NULLIF(trim(split_part(params, ',', 2)), '')::NUMERIC;

    IF p_customer_id IS NULL OR p_customer_id = 'null'
       OR v_limit IS NULL OR v_time_range IS NULL OR v_time_range <= 0 THEN
        RETURN 0;
    END IF;

    -- UNION (not UNION ALL) removes duplicates: the current card is added to the set
    -- of past cards only if it is new. Then we count the set.
    -- We use s_card_no_hash, not s_card_no, so no raw card number is read.
    SELECT COUNT(*)
      INTO v_distinct
      FROM (SELECT t.s_card_no_hash AS card
              FROM tb_transaction t
             WHERE t.d_date >= LOCALTIMESTAMP - v_time_range * INTERVAL '1 minute'
               AND t.s_customer_id   = p_customer_id
               AND t.s_response_code = '0'
               AND t.s_card_no_hash IS NOT NULL
            UNION
            SELECT p_card_no_hash WHERE p_card_no_hash IS NOT NULL) cards;

    -- n or more distinct cards, including the card of this payment
    IF v_distinct >= v_limit THEN
        RETURN 1;
    END IF;
    RETURN 0;
EXCEPTION
    WHEN invalid_text_representation THEN
        RETURN 0;
END;
$$;