CREATE TABLE IF NOT EXISTS products (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name TEXT NOT NULL,
    slug TEXT NOT NULL UNIQUE,
    description TEXT NOT NULL DEFAULT '',
    price_cents BIGINT NOT NULL CHECK (price_cents > 0),
    image_url TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO products (name, slug, description, price_cents, image_url)
VALUES
    ('Everyday Backpack', 'everyday-backpack', 'A durable backpack for work and weekends.', 6499, 'https://images.unsplash.com/photo-1553062407-98eeb64c6a62?auto=format&fit=crop&w=900&q=80'),
    ('Ceramic Coffee Mug', 'ceramic-coffee-mug', 'A handmade stoneware mug for your morning ritual.', 1899, '/images/ceramic-coffee-mug.jpg'),
    ('Classic Wristwatch', 'classic-wristwatch', 'A timeless everyday watch with a minimalist dial.', 8999, 'https://images.unsplash.com/photo-1523275335684-37898b6baf30?auto=format&fit=crop&w=900&q=80'),
    ('Canvas Tote', 'canvas-tote', 'A roomy reusable tote made from sturdy cotton canvas.', 2499, 'https://images.unsplash.com/photo-1590874103328-eac38a683ce7?auto=format&fit=crop&w=900&q=80')
ON CONFLICT (slug) DO NOTHING;
