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