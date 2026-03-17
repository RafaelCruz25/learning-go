CREATE TABLE IF NOT EXISTS categories (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL UNIQUE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

INSERT INTO categories (name) VALUES 
    ('Eletrônicos'),
    ('Livros'),
    ('Roupas'),
    ('Alimentos'),
    ('Esportes')
ON CONFLICT (name) DO NOTHING;
