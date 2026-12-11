import { Fragment, FormEvent, useMemo, useState } from "react";
import "./backoffice.css";

type CartItem = {
  product_id: number;
  name: string;
  quantity: number;
  price_cents: number;
};

type FavoriteItem = {
  product_id: number;
  name: string;
  price_cents: number;
};

type Customer = {
  id: number;
  name: string;
  email: string;
  banned: boolean;
  created_at: string;
  cart: CartItem[];
  favorites: FavoriteItem[];
};

const money = (cents: number) =>
  new Intl.NumberFormat("en-US", { style: "currency", currency: "USD" }).format(cents / 100);

async function checkResponse(response: Response) {
  if (response.ok) return;
  const body = await response.json() as { error?: string };
  throw new Error(body.error || `Request failed (${response.status})`);
}

async function fetchCustomers(token: string): Promise<Customer[]> {
  const response = await fetch("/api/admin/users", {
    headers: { Authorization: `Bearer ${token}` },
  });
  await checkResponse(response);
  return await response.json() as Customer[];
}

function Backoffice() {
  const [tokenInput, setTokenInput] = useState("");
  const [staffToken, setStaffToken] = useState("");
  const [customers, setCustomers] = useState<Customer[]>([]);
  const [search, setSearch] = useState("");
  const [expandedID, setExpandedID] = useState<number | null>(null);
  const [busyID, setBusyID] = useState<number | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");

  const filteredCustomers = useMemo(() => {
    const query = search.trim().toLowerCase();
    return customers.filter((customer) =>
      `${customer.name} ${customer.email}`.toLowerCase().includes(query),
    );
  }, [customers, search]);

  async function handleLogin(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setLoading(true);
    setError("");
    setNotice("");
    try {
      const users = await fetchCustomers(tokenInput.trim());
      setCustomers(users);
      setStaffToken(tokenInput.trim());
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : "Could not open the staff room.");
    } finally {
      setLoading(false);
    }
  }

  async function refreshCustomers() {
    const users = await fetchCustomers(staffToken);
    setCustomers(users);
  }

  async function toggleBan(customer: Customer) {
    setBusyID(customer.id);
    setError("");
    setNotice("");
    try {
      const response = await fetch(`/api/admin/users/${customer.id}`, {
        method: "PATCH",
        headers: {
          Authorization: `Bearer ${staffToken}`,
          "Content-Type": "application/json",
        },
        body: JSON.stringify({ banned: !customer.banned }),
      });
      await checkResponse(response);
      await refreshCustomers();
      setNotice(`${customer.name} is ${customer.banned ? "back in the swim" : "on a timeout"}.`);
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : "Could not update this account.");
    } finally {
      setBusyID(null);
    }
  }

  async function deleteCustomer(customer: Customer) {
    if (!window.confirm(`Permanently delete ${customer.name} and their cart and favorites?`)) return;
    setBusyID(customer.id);
    setError("");
    setNotice("");
    try {
      const response = await fetch(`/api/admin/users/${customer.id}`, {
        method: "DELETE",
        headers: { Authorization: `Bearer ${staffToken}` },
      });
      await checkResponse(response);
      setCustomers((current) => current.filter((entry) => entry.id !== customer.id));
      setExpandedID(null);
      setNotice(`${customer.name} and their account data were deleted.`);
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : "Could not delete this account.");
    } finally {
      setBusyID(null);
    }
  }

  function signOut() {
    setStaffToken("");
    setTokenInput("");
    setCustomers([]);
    setSearch("");
    setError("");
    setNotice("");
  }

  const bannedCount = customers.filter((customer) => customer.banned).length;
  const cartCount = customers.filter((customer) => customer.cart.length > 0).length;
  const favoriteCount = customers.filter((customer) => customer.favorites.length > 0).length;

  return (
    <div className="backoffice-page">
      <header className="admin-header">
        <a className="admin-brand" href="/" aria-label="Dolphin Mischief storefront">
          <span aria-hidden="true">🐬</span>
          <span>dolphin <strong>mischief</strong><small>THE STAFF ROOM</small></span>
        </a>
        <a className="back-to-shop" href="/">← Back to the splash</a>
      </header>

      <main className="admin-main">
        <section className="admin-intro">
          <p className="admin-eyebrow">✦ STAFF ONLY · HANDLE WITH CARE ✦</p>
          <h1>Welcome to the<br /><em>control pool.</em></h1>
          <p>Keep an eye on the shoal, peek at their loot, and only use the ban hammer for truly un-dolphin-like behavior.</p>
        </section>

        {!staffToken ? (
          <section className="staff-login">
            <div className="login-doodle" aria-hidden="true">🔐</div>
            <p className="admin-eyebrow">THE STAFF DOOR</p>
            <h2>Got the secret splash?</h2>
            <p>Enter your backoffice token to continue. No token, no pool access.</p>
            <form onSubmit={handleLogin}>
              <label htmlFor="staff-token">Staff access token</label>
              <input
                autoComplete="current-password"
                id="staff-token"
                onChange={(event) => setTokenInput(event.target.value)}
                placeholder="Your secret token"
                required
                type="password"
                value={tokenInput}
              />
              {error && <p className="admin-error" role="alert">{error}</p>}
              <button className="admin-primary" disabled={loading} type="submit">
                {loading ? "Checking the tide…" : "Let me in"} <span>↗</span>
              </button>
            </form>
          </section>
        ) : (
          <>
            <div className="admin-dashboard-heading">
              <div>
                <p className="admin-eyebrow">THE SHOAL REPORT</p>
                <h2>People, not just numbers.</h2>
              </div>
              <button className="sign-out" onClick={signOut}>Lock the staff room</button>
            </div>

            <section className="admin-stats" aria-label="Customer overview">
              <article className="stat-card stat-all"><span>THE WHOLE SHOAL</span><strong>{customers.length}</strong><small>customer accounts</small></article>
              <article className="stat-card stat-cart"><span>WINDOW SHOPPERS</span><strong>{cartCount}</strong><small>with things in their cart</small></article>
              <article className="stat-card stat-favorites"><span>THEIR SHORTLIST</span><strong>{favoriteCount}</strong><small>with saved favorites</small></article>
              <article className="stat-card stat-banned"><span>ON TIMEOUT</span><strong>{bannedCount}</strong><small>banned accounts</small></article>
            </section>

            <section className="customer-panel">
              <div className="customer-toolbar">
                <div>
                  <p className="admin-eyebrow">ACCOUNT MANAGEMENT</p>
                  <h2>Meet the customers <span>({filteredCustomers.length})</span></h2>
                </div>
                <label className="admin-search">
                  <span aria-hidden="true">⌕</span>
                  <input
                    aria-label="Search users"
                    onChange={(event) => setSearch(event.target.value)}
                    placeholder="Search name or email"
                    value={search}
                  />
                </label>
              </div>

              {error && <p className="admin-error" role="alert">{error}</p>}
              {notice && <p className="admin-notice" role="status">{notice}</p>}
              {customers.length === 0 ? (
                <div className="admin-empty">The pool is empty. No customer accounts to wrangle just yet.</div>
              ) : filteredCustomers.length === 0 ? (
                <div className="admin-empty">No dolphins by that name. Try another search.</div>
              ) : (
                <div className="customer-table-wrap">
                  <table className="customer-table">
                    <thead>
                      <tr><th>THE HUMAN</th><th>THEIR STASH</th><th>JOINED</th><th>STATUS</th><th>MAKE WAVES</th></tr>
                    </thead>
                    <tbody>
                      {filteredCustomers.map((customer) => {
                        const expanded = expandedID === customer.id;
                        const busy = busyID === customer.id;
                        return (
                          <Fragment key={customer.id}>
                            <tr>
                              <td>
                                <div className="customer-identity">
                                  <span className={`customer-avatar avatar-${customer.id % 4}`} aria-hidden="true">
                                    {customer.name.split(/\s+/).map((part) => part[0]).slice(0, 2).join("")}
                                  </span>
                                  <span><strong>{customer.name}</strong><small>{customer.email}</small></span>
                                </div>
                              </td>
                              <td>
                                <div className="stash-counts">
                                  <span>🛒 {customer.cart.reduce((sum, item) => sum + item.quantity, 0)}</span>
                                  <span>♥ {customer.favorites.length}</span>
                                </div>
                                <button className="inspect-button" onClick={() => setExpandedID(expanded ? null : customer.id)}>
                                  {expanded ? "Hide the loot" : "Peek inside"}
                                </button>
                              </td>
                              <td>{new Date(customer.created_at).toLocaleDateString()}</td>
                              <td><span className={`status-pill ${customer.banned ? "status-banned" : "status-active"}`}>{customer.banned ? "TIMEOUT" : "SWIMMING"}</span></td>
                              <td>
                                <div className="user-actions">
                                  <button className="ban-button" disabled={busy} onClick={() => toggleBan(customer)}>
                                    {customer.banned ? "Unban" : "Ban"}
                                  </button>
                                  <button className="delete-button" disabled={busy} onClick={() => deleteCustomer(customer)}>Delete</button>
                                </div>
                              </td>
                            </tr>
                            {expanded && (
                              <tr className="detail-row" key={`${customer.id}-details`}>
                                <td colSpan={5}>
                                  <div className="customer-details">
                                    <section>
                                      <h3>🛒 Cart <span>({customer.cart.reduce((sum, item) => sum + item.quantity, 0)} items)</span></h3>
                                      {customer.cart.length === 0 ? <p className="detail-empty">Just bubbles in here.</p> : customer.cart.map((item) => (
                                        <p className="detail-item" key={item.product_id}>
                                          <span>{item.quantity} × {item.name}</span>
                                          <strong>{money(item.price_cents * item.quantity)}</strong>
                                        </p>
                                      ))}
                                    </section>
                                    <section>
                                      <h3>♥ Favorites <span>({customer.favorites.length})</span></h3>
                                      {customer.favorites.length === 0 ? <p className="detail-empty">No crushes. Yet.</p> : (
                                        <div className="favorite-chips">
                                          {customer.favorites.map((favorite) => <span key={favorite.product_id}>{favorite.name}</span>)}
                                        </div>
                                      )}
                                    </section>
                                  </div>
                                </td>
                              </tr>
                            )}
                          </Fragment>
                        );
                      })}
                    </tbody>
                  </table>
                </div>
              )}
            </section>
            <p className="admin-footnote">Ban marks an account as restricted; sign-in enforcement needs customer authentication. Delete permanently removes the account, cart, and favorites.</p>
          </>
        )}
      </main>
      <footer className="admin-footer"><span>🐬 DOLPHIN MISCHIEF</span><span>BE KIND. BE CURIOUS. KEEP IT SPLASHY.</span></footer>
    </div>
  );
}

export default Backoffice;
