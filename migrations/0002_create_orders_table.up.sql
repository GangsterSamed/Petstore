CREATE TABLE IF NOT EXISTS orders (
                                      id SERIAL PRIMARY KEY,
                                      pet_id INT REFERENCES pets(id) ON DELETE CASCADE,
                                      quantity INT NOT NULL,
                                      ship_date DATE NOT NULL,
                                      status TEXT CHECK (status IN ('placed', 'approved', 'delivered')) NOT NULL,
                                      complete BOOLEAN NOT NULL DEFAULT FALSE
);