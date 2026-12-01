-- Hash partitioning by customer: the same idea as a shard key, inside one database.
DROP TABLE IF EXISTS orders;
CREATE TABLE orders (
    customer_id bigint NOT NULL,
    order_id    bigint NOT NULL,
    total_paise bigint NOT NULL,
    PRIMARY KEY (customer_id, order_id)
) PARTITION BY HASH (customer_id);

CREATE TABLE orders_p0 PARTITION OF orders FOR VALUES WITH (MODULUS 4, REMAINDER 0);
CREATE TABLE orders_p1 PARTITION OF orders FOR VALUES WITH (MODULUS 4, REMAINDER 1);
CREATE TABLE orders_p2 PARTITION OF orders FOR VALUES WITH (MODULUS 4, REMAINDER 2);
CREATE TABLE orders_p3 PARTITION OF orders FOR VALUES WITH (MODULUS 4, REMAINDER 3);

-- 240,000 orders spread over 10,000 customers...
INSERT INTO orders
SELECT 1 + (g % 10000), g, 10000 + (g % 500) * 100
FROM generate_series(1, 240000) g;

-- ...and one big customer with 160,000 more.
INSERT INTO orders
SELECT 777, 1000000 + g, 50000
FROM generate_series(1, 160000) g;

SELECT tableoid::regclass AS partition, count(*),
       round(100.0 * count(*) / sum(count(*)) OVER (), 1) AS pct
FROM orders GROUP BY 1 ORDER BY 1;

EXPLAIN (COSTS OFF) SELECT * FROM orders WHERE customer_id = 42;
