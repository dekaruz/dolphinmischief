import { useEffect, useMemo, useState } from "react";

type Product = {
  id: number;
  name: string;
  slug: string;
  description: string;
  price_cents: number;
  image_url: string;
};

type Cart = Record<number, number>;

const money = (cents: number) =>
  new Intl.NumberFormat("en-US", { style: "currency", currency: "USD" }).format(cents / 100);

function App() {
  const [products, setProducts] = useState<Product[]>([]);
  const [cart, setCart] = useState<Cart>({});
  const [search, setSearch] = useState("");
  const [cartOpen, setCartOpen] = useState(false);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  useEffect(() => {
    fetch("/api/products")
      .then(async (response) => {
        if (!response.ok) throw new Error("We couldn't load the collection. Please try again.");
        return (await response.json()) as Product[];
      })
      .then(setProducts)
      .catch((cause: unknown) => setError(cause instanceof Error ? cause.message : "Something went wrong."))
      .finally(() => setLoading(false));
  }, []);

  const visibleProducts = useMemo(() => {
    const query = search.trim().toLowerCase();
    return products.filter((product) =>
      `${product.name} ${product.description}`.toLowerCase().includes(query),
    );
  }, [products, search]);

  const cartItems = products.filter((product) => cart[product.id]);
  const itemCount = Object.values(cart).reduce((total, quantity) => total + quantity, 0);
  const subtotal = cartItems.reduce((total, product) => total + product.price_cents * cart[product.id], 0);

  function addToCart(product: Product) {
    setCart((current) => ({ ...current, [product.id]: (current[product.id] ?? 0) + 1 }));
    setCartOpen(true);
  }

  function changeQuantity(productId: number, amount: number) {
    setCart((current) => {
      const next = { ...current };
      const quantity = (next[productId] ?? 0) + amount;
      if (quantity <= 0) delete next[productId];
      else next[productId] = quantity;
      return next;
    });
  }

  return (
    <>
      <div className="announcement">Free shipping over $75 <span>✦</span> Bad decisions, good deliveries.</div>
      <header className="site-header">
        <a className="wordmark" href="#" aria-label="Dolphin Mischief home">
          <span className="logo-dolphin" aria-hidden="true">🐬</span>
          <span className="wordmark-text"><span>dolphin</span><strong>mischief</strong></span>
        </a>
        <nav aria-label="Main navigation">
          <a href="#collection">Shop the stash</a>
          <a href="#story">Our kind of chaos</a>
        </nav>
        <button className="bag-button" onClick={() => setCartOpen(true)} aria-label={`Open bag, ${itemCount} items`}>
          Loot <span className="bag-count">{itemCount}</span>
        </button>
      </header>

      <main>
        <section className="hero" id="story">
          <div className="hero-copy">
            <p className="eyebrow"><span className="eyebrow-spark">✦</span> FRESH FROM THE DEEP END</p>
            <h1>Good things.<br /><em>Excellent</em><br />mischief.</h1>
            <p className="hero-description">Useful little treasures for landlubbers, sea creatures, and everyone up to something. Pick a favorite. Blame the dolphins.</p>
            <a className="text-link" href="#collection">Dive into the good stuff <span>↓</span></a>
            <div className="hero-note"><span className="note-star">✹</span><span>Curated by dolphins.<br />Approved by absolutely nobody.</span></div>
          </div>
          <div className="hero-art" role="img" aria-label="A mischievous dolphin splashing through the ocean">
            <span className="art-sun" aria-hidden="true" />
            <span className="art-bubble bubble-one" aria-hidden="true" />
            <span className="art-bubble bubble-two" aria-hidden="true" />
            <span className="art-bubble bubble-three" aria-hidden="true" />
            <span className="dolphin-sticker" aria-hidden="true">🐬</span>
            <span className="art-stamp">CERTIFIED<br />SPLASH-MAKER</span>
            <span className="art-caption">100% mischief-approved <span>✦</span></span>
          </div>
          <span className="hero-index">DOLPHIN MISCHIEF · NO BORING STUFF</span>
        </section>

        <section className="collection section-wrap" id="collection">
          <div className="section-heading">
            <div>
              <p className="eyebrow">OUR CURRENT OBSESSIONS</p>
              <h2>Little treasures.<br className="mobile-break" /> Big energy<span className="period">!</span></h2>
            </div>
            <label className="search-box">
              <span aria-hidden="true">⌕</span>
              <input value={search} onChange={(event) => setSearch(event.target.value)} placeholder="Find your next thing" aria-label="Search products" />
            </label>
          </div>

          {loading && <div className="message">Asking the dolphins where they hid the good stuff…</div>}
          {error && <div className="message error-message">{error}</div>}
          {!loading && !error && visibleProducts.length === 0 && <div className="message">No treasure in this tide. Try another search!</div>}

          {!loading && !error && visibleProducts.length > 0 && (
            <div className="product-grid">
              {visibleProducts.map((product, index) => (
                <article className="product-card" key={product.id}>
                  <div className={`product-image image-tone-${index % 4}`}>
                    {product.image_url ? <img src={product.image_url} alt={product.name} loading="lazy" onError={(event) => { event.currentTarget.style.display = "none"; }} /> : <div className="image-placeholder" aria-hidden="true">🐬</div>}
                    <span className="product-sticker">{["DOLPHIN PICK", "SIP HAPPENS", "TIME WELL WASTED", "CARRY ON, CHAOS"][index % 4]}</span>
                    <button className="quick-add" onClick={() => addToCart(product)} aria-label={`Add ${product.name} to bag`}>+</button>
                  </div>
                  <div className="product-info">
                    <div><h3>{product.name}</h3><p>{product.description}</p></div>
                    <span className="price">{money(product.price_cents)}</span>
                  </div>
                  <span className="product-number">TROUBLEMAKER #{String(index + 1).padStart(2, "0")}</span>
                </article>
              ))}
            </div>
          )}
        </section>

        <section className="values-strip">
          <p>GOOD THINGS <span>✦</span> QUESTIONABLE IMPULSES <span>✦</span> EXCELLENT TASTE <span>✦</span> GOOD THINGS <span>✦</span> QUESTIONABLE IMPULSES</p>
        </section>
      </main>

      <footer className="site-footer">
        <a className="wordmark" href="#" aria-label="Dolphin Mischief home">
          <span className="logo-dolphin" aria-hidden="true">🐬</span>
          <span className="wordmark-text"><span>dolphin</span><strong>mischief</strong></span>
        </a>
        <p>Stay salty. Stay curious. Blame the dolphins.</p>
        <div className="footer-links">
          <a href="/backoffice">Staff room ↗</a>
          <span>© 2026 DOLPHIN MISCHIEF</span>
        </div>
      </footer>

      {cartOpen && (
        <div className="drawer-backdrop" onMouseDown={(event) => {
          if (event.target === event.currentTarget) setCartOpen(false);
        }}>
          <aside className="cart-drawer" aria-label="Shopping bag">
            <div className="drawer-heading">
              <div><p className="eyebrow">A FINE HAUL, HONESTLY</p><h2>Your loot <span>({itemCount})</span></h2></div>
              <button className="close-button" onClick={() => setCartOpen(false)} aria-label="Close bag">×</button>
            </div>
            {cartItems.length === 0 ? <p className="empty-cart">Nothing in here but bubbles. Go make a splash!</p> : (
              <>
                <div className="cart-lines">
                  {cartItems.map((product) => (
                    <div className="cart-line" key={product.id}>
                      {product.image_url && <img src={product.image_url} alt="" onError={(event) => { event.currentTarget.style.display = "none"; }} />}
                      <div className="cart-line-details"><h3>{product.name}</h3><span>{money(product.price_cents)}</span>
                        <div className="quantity-control">
                          <button onClick={() => changeQuantity(product.id, -1)} aria-label={`Remove one ${product.name}`}>−</button>
                          <span>{cart[product.id]}</span>
                          <button onClick={() => changeQuantity(product.id, 1)} aria-label={`Add one ${product.name}`}>+</button>
                        </div>
                      </div>
                    </div>
                  ))}
                </div>
                <div className="cart-total"><span>Subtotal</span><strong>{money(subtotal)}</strong></div>
                <p className="shipping-note">{subtotal >= 7500 ? "Free shipping unlocked. The dolphins approve." : `${money(7500 - subtotal)} away from free shipping. Keep splashing.`}</p>
                <button className="checkout-button" onClick={() => window.alert("Checkout is still swimming over. Your loot is safe for now.")}>Make it official <span>↗</span></button>
              </>
            )}
            <button className="continue-shopping" onClick={() => setCartOpen(false)}>Back to the mischief <span>↗</span></button>
          </aside>
        </div>
      )}
    </>
  );
}

export default App;
