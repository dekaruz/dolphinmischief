CREATE TABLE IF NOT EXISTS users (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name TEXT NOT NULL,
    email TEXT NOT NULL UNIQUE,
    is_banned BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS cart_items (
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    product_id BIGINT NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    quantity INTEGER NOT NULL CHECK (quantity > 0),
    PRIMARY KEY (user_id, product_id)
);

CREATE TABLE IF NOT EXISTS favorites (
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    product_id BIGINT NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_id, product_id)
);

INSERT INTO users (name, email, is_banned)
VALUES
    ('Milo Splash', 'milo@example.com', FALSE),
    ('Jules Current', 'jules@example.com', FALSE),
    ('Pippa Ripple', 'pippa@example.com', TRUE)
ON CONFLICT (email) DO NOTHING;

INSERT INTO cart_items (user_id, product_id, quantity)
SELECT u.id, p.id, v.quantity
FROM (VALUES
    ('milo@example.com', 'everyday-backpack', 1),
    ('milo@example.com', 'ceramic-coffee-mug', 2),
    ('jules@example.com', 'classic-wristwatch', 1),
    ('pippa@example.com', 'canvas-tote', 1)
) AS v(email, slug, quantity)
JOIN users u ON u.email = v.email
JOIN products p ON p.slug = v.slug
ON CONFLICT (user_id, product_id) DO NOTHING;

INSERT INTO favorites (user_id, product_id)
SELECT u.id, p.id
FROM (VALUES
    ('milo@example.com', 'canvas-tote'),
    ('jules@example.com', 'everyday-backpack'),
    ('jules@example.com', 'ceramic-coffee-mug'),
    ('pippa@example.com', 'canvas-tote'),
    ('pippa@example.com', 'classic-wristwatch')
) AS v(email, slug)
JOIN users u ON u.email = v.email
JOIN products p ON p.slug = v.slug
ON CONFLICT (user_id, product_id) DO NOTHING;
