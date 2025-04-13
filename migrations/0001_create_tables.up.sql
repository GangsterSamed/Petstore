CREATE TABLE IF NOT EXISTS categories (
                                          id SERIAL PRIMARY KEY,
                                          name TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS pets (
                                    id SERIAL PRIMARY KEY,
                                    category_id INT REFERENCES categories(id) ON DELETE SET NULL,
                                    name TEXT NOT NULL,
                                    status TEXT CHECK (status IN ('available', 'pending', 'sold')) NOT NULL
);