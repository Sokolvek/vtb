CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100),
    cost INTEGER
)

INSERT INTO users (name,cost) VALUES ('test', 10);