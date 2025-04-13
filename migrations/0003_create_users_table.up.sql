CREATE TABLE IF NOT EXISTS users (
                                     id SERIAL PRIMARY KEY,
                                     username TEXT UNIQUE NOT NULL,
                                     first_name TEXT,
                                     last_name TEXT,
                                     email TEXT UNIQUE NOT NULL,
                                     password TEXT NOT NULL,
                                     phone TEXT,
                                     user_status INT NOT NULL,
                                     created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
                                     updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);