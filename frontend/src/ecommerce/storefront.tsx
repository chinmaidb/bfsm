import { useEffect, useRef, useState } from "react";
import {
  ArrowDownToLine,
  CheckCircle2,
  Package,
  ShoppingBag,
  ShoppingCart,
  Trash2,
} from "lucide-react";
import { Button } from "../components/ui/button";
import { Card } from "../components/ui/card";
import { Input } from "../components/ui/input";
import { Select } from "../components/ui/select";
import {
  type Cart,
  type Category,
  type EligibleCredit,
  type Order,
  type Product,
  formatMoney,
  publicStoreApi,
  splitCGSTSGST,
  storeApi,
} from "./ecommerce-api";

function UPIQRCode({ orderId, uri }: { orderId: string; uri: string }) {
  const [dataUrl, setDataUrl] = useState("");
  useEffect(() => {
    if (!uri) return;
    let active = true;
    let created = "";
    storeApi
      .getOrderUPIQRUrl(orderId)
      .then((url) => {
        created = url;
        if (active) setDataUrl(url);
      })
      .catch(() => {
        if (active) setDataUrl("");
      });
    return () => {
      active = false;
      if (created) URL.revokeObjectURL(created);
    };
  }, [orderId, uri]);
  if (!uri || !dataUrl) return null;
  return (
    <div className="mt-3 flex flex-col items-center rounded-lg border border-slate-200 bg-slate-50 p-4">
      <img src={dataUrl} alt="UPI Payment QR Code" className="h-44 w-44" />
      <p className="mt-2 text-xs font-medium text-slate-700">
        Scan with any UPI app (GPay, PhonePe, Paytm, BHIM)
      </p>
      <a
        href={uri}
        className="mt-1 text-xs font-semibold text-indigo-700 underline"
      >
        Open UPI app directly
      </a>
    </div>
  );
}

export function StorefrontPage({
  isAuthenticated = true,
  onRequireAuth,
}: {
  isAuthenticated?: boolean;
  onRequireAuth?: () => void;
}) {
  const [tab, setTab] = useState<"catalog" | "cart" | "orders">("catalog");
  const [categories, setCategories] = useState<Category[]>([]);
  const [products, setProducts] = useState<Product[]>([]);
  const [selectedCategory, setSelectedCategory] = useState("");
  const [search, setSearch] = useState("");
  const [cart, setCart] = useState<Cart>({
    id: "",
    userId: "",
    items: [],
    subtotalMinor: 0,
    taxMinor: 0,
    totalMinor: 0,
    currency: "INR",
  });
  const [credit, setCredit] = useState<EligibleCredit | null>(null);
  const [orders, setOrders] = useState<Order[]>([]);
  const [activeOrder, setActiveOrder] = useState<Order | null>(null);
  const [selectedSkus, setSelectedSkus] = useState<Record<string, string>>({});
  const [error, setError] = useState("");
  const [toast, setToast] = useState("");
  const toastTimer = useRef<number | null>(null);
  const [busy, setBusy] = useState(false);

  const [shippingName, setShippingName] = useState("");
  const [shippingPhone, setShippingPhone] = useState("");
  const [shippingAddress, setShippingAddress] = useState("");
  const [paymentMethod, setPaymentMethod] = useState("upi_qr");
  const [useSchemeCredit, setUseSchemeCredit] = useState(false);
  const [invoiceLang, setInvoiceLang] = useState<"en" | "kn">("en");

  function notify(msg: string) {
    setToast(msg);
    if (toastTimer.current) window.clearTimeout(toastTimer.current);
    toastTimer.current = window.setTimeout(() => setToast(""), 3000);
  }

  async function loadAll() {
    setError("");
    try {
      const activeApi = isAuthenticated ? storeApi : publicStoreApi;
      const [cats, prods, c, cr, ords] = await Promise.all([
        activeApi.categories(),
        activeApi.products(selectedCategory, search),
        activeApi.cart(),
        isAuthenticated ? storeApi.schemeCredit().catch(() => null) : null,
        isAuthenticated ? storeApi.myOrders() : [],
      ]);
      setCategories(cats || []);
      setProducts(prods || []);
      setCart(c);
      setCredit(cr);
      setOrders(ords || []);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to load store");
    }
  }

  useEffect(() => {
    void loadAll();
  }, [selectedCategory, isAuthenticated]);

  async function addToCart(skuId: string, label: string) {
    setError("");
    try {
      const existing = cart.items.find((i) => i.skuId === skuId);
      const activeApi = isAuthenticated ? storeApi : publicStoreApi;
      const next = await activeApi.setCartItem(
        skuId,
        (existing?.quantity || 0) + 1,
      );
      setCart(next);
      notify(`Added "${label}" to cart`);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not update cart");
    }
  }

  async function updateQty(skuId: string, qty: number, label: string) {
    setError("");
    try {
      const activeApi = isAuthenticated ? storeApi : publicStoreApi;
      setCart(await activeApi.setCartItem(skuId, qty));
      if (qty <= 0) {
        notify(`Removed "${label}" from cart`);
      } else {
        notify(`Updated "${label}" quantity to ${qty}`);
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not update cart");
    }
  }

  async function placeOrder() {
    setError("");
    setBusy(true);
    try {
      const order = await storeApi.placeOrder({
        idempotencyKey: crypto.randomUUID(),
        paymentMethod,
        useSchemeCredit,
        shippingName,
        shippingPhone,
        shippingAddress,
      });
      setActiveOrder(order);
      setTab("orders");
      await loadAll();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Checkout failed");
    } finally {
      setBusy(false);
    }
  }

  const cartCount = cart.items.reduce((acc, i) => acc + i.quantity, 0);
  const cartTaxSplit = splitCGSTSGST(cart.taxMinor);

  return (
    <div className="space-y-6">
      {toast && (
        <div
          role="status"
          aria-live="polite"
          className="fixed right-5 bottom-5 z-50 flex items-center gap-2 rounded-lg bg-slate-900 px-4 py-3 text-sm font-medium text-white shadow-lg"
        >
          <CheckCircle2 size={16} className="text-lime-400" />
          <span>{toast}</span>
        </div>
      )}
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div className="flex flex-wrap gap-2">
          <Button
            variant={tab === "catalog" ? "default" : "outline"}
            onClick={() => setTab("catalog")}
          >
            <ShoppingBag size={15} />
            Catalog
          </Button>
          <Button
            variant={tab === "cart" ? "default" : "outline"}
            onClick={() => setTab("cart")}
          >
            <ShoppingCart size={15} />
            Cart ({cartCount})
          </Button>
          {isAuthenticated && (
            <Button
              variant={tab === "orders" ? "default" : "outline"}
              onClick={() => setTab("orders")}
            >
              <Package size={15} />
              My Orders ({orders.length})
            </Button>
          )}
        </div>
        {credit && credit.availableMinor > 0 && (
          <div className="rounded-md bg-emerald-50 px-3 py-1.5 text-xs font-semibold text-emerald-800">
            Scheme Credit Available: {formatMoney(credit.availableMinor)}
          </div>
        )}
      </div>

      {error && (
        <p className="rounded-md bg-rose-50 px-4 py-2.5 text-sm text-rose-700">
          {error}
        </p>
      )}

      {tab === "catalog" && (
        <div className="space-y-4">
          <div className="flex flex-wrap gap-2">
            <Select
              value={selectedCategory}
              onChange={(e) => setSelectedCategory(e.target.value)}
            >
              <option value="">All categories</option>
              {categories.map((c) => (
                <option key={c.id} value={c.id}>
                  {c.name}
                </option>
              ))}
            </Select>
            <Input
              placeholder="Search products..."
              value={search}
              onChange={(e) => setSearch(e.target.value)}
              className="max-w-xs"
            />
            <Button variant="outline" onClick={() => void loadAll()}>
              Search
            </Button>
          </div>

          <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
            {products.map((p) => {
              const skus = p.skus || [];
              const chosenId = selectedSkus[p.id] || skus[0]?.id || "";
              const sku = skus.find((s) => s.id === chosenId) || skus[0];
              const imgUrl = p.images?.[0]?.url;
              return (
                <Card key={p.id} className="flex flex-col justify-between p-4">
                  <div>
                    {imgUrl ? (
                      <img
                        src={imgUrl}
                        alt={p.name}
                        className="mb-3 h-40 w-full rounded-md object-cover"
                      />
                    ) : (
                      <div className="mb-3 flex h-40 w-full items-center justify-center rounded-md bg-slate-100 text-xs text-slate-400">
                        No image
                      </div>
                    )}
                    <p className="text-xs font-medium text-indigo-700">
                      {p.categoryName || "General"}
                    </p>
                    <h3 className="mt-0.5 text-base font-bold text-slate-900">
                      {p.name}
                    </h3>
                    {p.description && (
                      <p className="mt-1 line-clamp-2 text-xs text-slate-600">
                        {p.description}
                      </p>
                    )}
                  </div>

                  <div className="mt-4 space-y-2 border-t border-slate-100 pt-3">
                    {skus.length > 1 && (
                      <Select
                        value={chosenId}
                        onChange={(e) =>
                          setSelectedSkus((prev) => ({
                            ...prev,
                            [p.id]: e.target.value,
                          }))
                        }
                      >
                        {skus.map((s) => (
                          <option key={s.id} value={s.id}>
                            {s.title} — {formatMoney(s.priceMinor, s.currency)}
                          </option>
                        ))}
                      </Select>
                    )}
                    {sku ? (
                      <div className="flex items-center justify-between gap-2">
                        <div>
                          <p className="text-base font-extrabold text-slate-900">
                            {formatMoney(sku.priceMinor, sku.currency)}
                          </p>
                          <p className="text-[11px] text-slate-500">
                            {sku.available > 0
                              ? `${sku.available} in stock`
                              : "Out of stock"}{" "}
                            · GST {p.gstRateBps / 100}%{" "}
                            {p.gstInclusive ? "incl." : "excl."}
                          </p>
                        </div>
                        <Button
                          disabled={sku.available <= 0}
                          onClick={() =>
                            void addToCart(sku.id, `${p.name} (${sku.title})`)
                          }
                        >
                          Add to cart
                        </Button>
                      </div>
                    ) : (
                      <p className="text-xs text-slate-400">No active SKUs</p>
                    )}
                  </div>
                </Card>
              );
            })}
            {products.length === 0 && (
              <p className="text-sm text-slate-500">No products available.</p>
            )}
          </div>
        </div>
      )}

      {tab === "cart" && (
        <div className="grid gap-6 lg:grid-cols-3">
          <Card className="p-4 lg:col-span-2">
            <h2 className="mb-4 text-base font-bold">Shopping Cart</h2>
            {cart.items.length === 0 ? (
              <p className="text-sm text-slate-500">Your cart is empty.</p>
            ) : (
              <div className="divide-y divide-slate-100">
                {cart.items.map((item) => (
                  <div
                    key={item.skuId}
                    className="flex flex-wrap items-center justify-between gap-3 py-3"
                  >
                    <div>
                      <p className="font-semibold text-slate-900">
                        {item.productName} ({item.skuTitle})
                      </p>
                      <p className="text-xs text-slate-500">
                        {formatMoney(item.unitPriceMinor, item.currency)} · SKU{" "}
                        {item.skuCode}
                      </p>
                    </div>
                    <div className="flex items-center gap-2">
                      <Button
                        variant="outline"
                        onClick={() =>
                          void updateQty(
                            item.skuId,
                            item.quantity - 1,
                            item.productName,
                          )
                        }
                      >
                        -
                      </Button>
                      <span className="w-8 text-center text-sm font-semibold">
                        {item.quantity}
                      </span>
                      <Button
                        variant="outline"
                        disabled={item.quantity >= item.available}
                        onClick={() =>
                          void updateQty(
                            item.skuId,
                            item.quantity + 1,
                            item.productName,
                          )
                        }
                      >
                        +
                      </Button>
                      <Button
                        variant="outline"
                        onClick={() =>
                          void updateQty(item.skuId, 0, item.productName)
                        }
                      >
                        <Trash2 size={14} />
                      </Button>
                    </div>
                  </div>
                ))}
              </div>
            )}
          </Card>

          <Card className="space-y-3 p-4">
            <h2 className="text-base font-bold">Checkout</h2>
            <div className="space-y-1 text-sm">
              <div className="flex justify-between">
                <span className="text-slate-600">Taxable Value</span>
                <span>{formatMoney(cart.subtotalMinor)}</span>
              </div>
              <div className="flex justify-between text-xs text-slate-600">
                <span>CGST</span>
                <span>{formatMoney(cartTaxSplit.cgst)}</span>
              </div>
              <div className="flex justify-between text-xs text-slate-600">
                <span>SGST</span>
                <span>{formatMoney(cartTaxSplit.sgst)}</span>
              </div>
              <div className="flex justify-between">
                <span className="text-slate-600">Total Tax (GST)</span>
                <span>{formatMoney(cart.taxMinor)}</span>
              </div>
              <div className="flex justify-between border-t border-slate-200 pt-2 font-bold">
                <span>Total</span>
                <span>{formatMoney(cart.totalMinor)}</span>
              </div>
            </div>

            {!isAuthenticated ? (
              <div className="space-y-2 rounded-md border border-indigo-200 bg-indigo-50 p-3 text-xs text-indigo-900">
                <p className="font-semibold">
                  Sign in or create an account to place your order. Your cart
                  items will be saved.
                </p>
                <Button className="w-full" onClick={() => onRequireAuth?.()}>
                  Sign in / Register to Checkout
                </Button>
              </div>
            ) : (
              <>
                {credit && credit.availableMinor > 0 && (
                  <label className="flex items-center gap-2 rounded-md border border-emerald-200 bg-emerald-50 p-2 text-xs font-medium text-emerald-900">
                    <input
                      type="checkbox"
                      checked={useSchemeCredit}
                      onChange={(e) => setUseSchemeCredit(e.target.checked)}
                    />
                    Redeem Scheme Credit ({formatMoney(credit.availableMinor)}{" "}
                    available)
                  </label>
                )}

                <Input
                  placeholder="Recipient Name"
                  value={shippingName}
                  onChange={(e) => setShippingName(e.target.value)}
                />
                <Input
                  placeholder="Phone Number"
                  value={shippingPhone}
                  onChange={(e) => setShippingPhone(e.target.value)}
                />
                <Input
                  placeholder="Delivery Address"
                  value={shippingAddress}
                  onChange={(e) => setShippingAddress(e.target.value)}
                />
                <Select
                  value={paymentMethod}
                  onChange={(e) => setPaymentMethod(e.target.value)}
                >
                  <option value="upi_qr">UPI QR Code</option>
                  <option value="cash">Cash</option>
                  <option value="bank_transfer">Bank Transfer</option>
                  <option value="card">Card</option>
                </Select>
                <Button
                  className="w-full"
                  disabled={busy || cart.items.length === 0}
                  onClick={() => void placeOrder()}
                >
                  {busy ? "Placing Order..." : "Place Order"}
                </Button>
              </>
            )}
          </Card>
        </div>
      )}

      {tab === "orders" && (
        <div className="space-y-4">
          {activeOrder && (
            <Card className="border-indigo-200 bg-indigo-50/40 p-4">
              <div className="flex flex-wrap items-center justify-between gap-2">
                <div>
                  <p className="text-xs font-semibold text-indigo-700">
                    ORDER {activeOrder.orderNumber}
                  </p>
                  <p className="text-sm font-bold">
                    Payable:{" "}
                    {formatMoney(activeOrder.payableMinor, activeOrder.currency)}{" "}
                    ({activeOrder.paymentStatus})
                  </p>
                </div>
                <div className="flex items-center gap-2">
                  <Select
                    value={invoiceLang}
                    onChange={(e) =>
                      setInvoiceLang(e.target.value as "en" | "kn")
                    }
                  >
                    <option value="en">English</option>
                    <option value="kn">ಕನ್ನಡ</option>
                  </Select>
                  <Button
                    onClick={() =>
                      void storeApi.downloadInvoicePdf(
                        activeOrder.id,
                        invoiceLang,
                      )
                    }
                  >
                    <ArrowDownToLine size={14} />
                    Tax Invoice PDF
                  </Button>
                </div>
              </div>
              {activeOrder.upiUri &&
                activeOrder.paymentStatus === "pending" && (
                  <UPIQRCode
                    orderId={activeOrder.id}
                    uri={activeOrder.upiUri}
                  />
                )}
              <div className="mt-3 grid gap-1 border-t border-indigo-200/70 pt-3 text-xs text-slate-700 sm:grid-cols-4">
                <span>
                  Taxable:{" "}
                  {formatMoney(activeOrder.subtotalMinor, activeOrder.currency)}
                </span>
                <span>
                  CGST:{" "}
                  {formatMoney(
                    splitCGSTSGST(activeOrder.taxMinor).cgst,
                    activeOrder.currency,
                  )}
                </span>
                <span>
                  SGST:{" "}
                  {formatMoney(
                    splitCGSTSGST(activeOrder.taxMinor).sgst,
                    activeOrder.currency,
                  )}
                </span>
                <span className="font-bold">
                  Total:{" "}
                  {formatMoney(activeOrder.totalMinor, activeOrder.currency)}
                </span>
              </div>
            </Card>
          )}

          <Card className="divide-y divide-slate-100 p-4">
            {orders.map((ord) => (
              <div
                key={ord.id}
                className="flex flex-wrap items-center justify-between gap-3 py-3"
              >
                <div>
                  <p className="font-bold text-slate-900">{ord.orderNumber}</p>
                  <p className="text-xs text-slate-500">
                    Status: <span className="uppercase">{ord.status}</span> ·
                    Payment:{" "}
                    <span className="uppercase">{ord.paymentStatus}</span> ·{" "}
                    {formatMoney(ord.totalMinor, ord.currency)}
                  </p>
                </div>
                <div className="flex flex-wrap gap-2">
                  <Button
                    variant="outline"
                    onClick={async () =>
                      setActiveOrder(await storeApi.getOrder(ord.id))
                    }
                  >
                    View / Pay QR
                  </Button>
                  <Button
                    variant="outline"
                    onClick={() =>
                      void storeApi.downloadInvoicePdf(ord.id, invoiceLang)
                    }
                  >
                    <ArrowDownToLine size={14} />
                    Invoice PDF
                  </Button>
                  {(ord.status === "placed" ||
                    ord.status === "paid" ||
                    ord.status === "packed") && (
                    <Button
                      variant="outline"
                      onClick={async () => {
                        await storeApi.cancelOrder(ord.id, "Customer cancelled");
                        await loadAll();
                      }}
                    >
                      Cancel
                    </Button>
                  )}
                </div>
              </div>
            ))}
            {orders.length === 0 && (
              <p className="text-sm text-slate-500">No orders placed yet.</p>
            )}
          </Card>
        </div>
      )}
    </div>
  );
}
