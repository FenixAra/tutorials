\set id random(1, 200000)
SELECT country, count(*) FROM clicks WHERE link_id = :id GROUP BY country;
