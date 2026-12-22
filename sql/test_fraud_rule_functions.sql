-- user U1, inside a 10-minute window:
INSERT INTO tb_transaction (n_transaction_id, d_date, s_merchant_id, s_transaction_reference,
                            n_amount, s_response_code, s_card_no_hash, s_customer_id) VALUES
 (9001, LOCALTIMESTAMP - INTERVAL '2 minutes',  'TESTM', 'TEST-9001', 100, '0',  'H1', 'U1'),  -- success
 (9002, LOCALTIMESTAMP - INTERVAL '4 minutes',  'TESTM', 'TEST-9002', 200, '0',  'H2', 'U1'),  -- success
 (9003, LOCALTIMESTAMP - INTERVAL '6 minutes',  'TESTM', 'TEST-9003', 300, '0',  'H2', 'U1'),  -- success, same card as 9002
 (9004, LOCALTIMESTAMP - INTERVAL '3 minutes',  'TESTM', 'TEST-9004', 999, '05', 'H9', 'U1'),  -- FAILED: must be ignored
 (9005, LOCALTIMESTAMP - INTERVAL '60 minutes', 'TESTM', 'TEST-9005', 999, '0',  'H8', 'U1');  -- success, but outside 10 min
-- In the 10-minute window: 3 successes, total 600, distinct cards {H1, H2}.

SELECT name, actual, expected,
       CASE WHEN actual = expected THEN 'PASS' ELSE 'FAIL' END AS result
FROM (VALUES
  -- Rule 1: this payment would be the 4th
  ('count  n=3 (4th > 3, block)',      is_userid_count('U1','M',50,'MID','BM','3,10'), 1),
  ('count  n=4 (4th = 4, allow)',      is_userid_count('U1','M',50,'MID','BM','4,10'), 0),
  ('count  other user',                is_userid_count('U2','M',50,'MID','BM','1,10'), 0),
  ('count  null user',                 is_userid_count(NULL,'M',50,'MID','BM','1,10'), 0),
  ('count  bad params',                is_userid_count('U1','M',50,'MID','BM','abc,10'), 0),
  ('count  missing window',            is_userid_count('U1','M',50,'MID','BM','3'), 0),
  -- Rule 2: 600 + 50 = 650
  ('amount n=600 (650 > 600, block)',  is_userid_amount('U1','M',50,'MID','BM','600,10'), 1),
  ('amount n=650 (650 = 650, allow)',  is_userid_amount('U1','M',50,'MID','BM','650,10'), 0),
  ('amount n=700 (650 < 700, allow)',  is_userid_amount('U1','M',50,'MID','BM','700,10'), 0),
  ('amount new user, big payment',     is_userid_amount('U2','M',500,'MID','BM','400,10'), 1),
  -- Rule 3: past cards {H1, H2} + the current card
  ('cards  new card H3 -> 3, n=3 (block)',       is_userid_distinct_card('U1','M',50,'MID','BM','H3','3,10'), 1),
  ('cards  known card H1 -> 2, n=3 (allow)',     is_userid_distinct_card('U1','M',50,'MID','BM','H1','3,10'), 0),
  ('cards  new card H3, n=4 (allow)',            is_userid_distinct_card('U1','M',50,'MID','BM','H3','4,10'), 0),
  ('cards  120-min window sees H8 -> 3 (block)', is_userid_distinct_card('U1','M',50,'MID','BM','H1','3,120'), 1)
) AS t(name, actual, expected);

ROLLBACK;