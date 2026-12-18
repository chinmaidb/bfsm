import { useEffect, useState } from "react";
import { ArrowDownToLine, Plus, Upload } from "lucide-react";
import { Button } from "../components/ui/button";
import { Card } from "../components/ui/card";
import { Input } from "../components/ui/input";
import { Select } from "../components/ui/select";
import { hasPermission } from "../lib/api";
import {
  type Category,
  type InventoryView,
  type Order,
  type Product,
  type UPISettings,
  ecomAdminApi,
  formatMoney,
} from "./ecommerce-api";

export function EcommerceAdminPage() {
  const canReadCatalog =
    hasPermission("ecommerce.catalog.read") ||
    hasPermission("ecommerce.catalog.manage");
  const canManageCatalog = hasPermission("ecommerce.catalog.manage");
  const canReadInventory =
    canReadCatalog || hasPermission("ecommerce.inventory.manage");
  const canManageInventory = hasPermission("ecommerce.inventory.manage");
  const canReadOrders =
    hasPermission("ecommerce.orders.read") ||
    hasPermission("ecommerce.orders.manage");
  const canManageOrders = hasPermission("ecommerce.orders.manage");
  const canEditUPI = hasPermission("firm_settings.update");
  const canViewUPI = canReadOrders || canEditUPI;

  const initialTab = canReadCatalog
    ? "catalog"
    : canReadInventory
      ? "inventory"
      : canReadOrders
        ? "orders"
        : "settings";
  const [tab, setTab] = useState<
    "catalog" | "inventory" | "orders" | "settings"
  >(initialTab);
  const [categories, setCategories] = useState<Category[]>([]);
  const [products, setProducts] = useState<Product[]>([]);
  const [inventory, setInventory] = useState<InventoryView[]>([]);
  const [orders, setOrders] = useState<Order[]>([]);
  const [upi, setUpi] = useState<UPISettings>({ upiVpa: "", upiPayeeName: "" });
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");

  // Category form
  const [catName, setCatName] = useState("");
  // Product form
  const [prodCatId, setProdCatId] = useState("");
  const [prodName, setProdName] = useState("");
  const [prodDesc, setProdDesc] = useState("");
  const [prodHSN, setProdHSN] = useState("");
  const [prodGST, setProdGST] = useState("1800");
  const [prodGSTIncl, setProdGSTIncl] = useState(true);
  // SKU form
  const [skuProductId, setSkuProductId] = useState("");
  const [skuCode, setSkuCode] = useState("");
  const [skuTitle, setSkuTitle] = useState("");
  const [skuPriceRupees, setSkuPriceRupees] = useState("");
  // Stock delta
  const [stockDelta, setStockDelta] = useState<Record<string, string>>({});
  // Payment ref
  const [payRef, setPayRef] = useState<Record<string, string>>({});

  async function loadAll() {
    setError("");
    try {
      const [cats, prods, inv, ords, upiSettings] = await Promise.all([
        canReadCatalog ? ecomAdminApi.categories().catch(() => []) : [],
        canReadCatalog ? ecomAdminApi.products().catch(() => []) : [],
        canReadInventory ? ecomAdminApi.inventory().catch(() => []) : [],
        canReadOrders ? ecomAdminApi.orders().catch(() => []) : [],
        canViewUPI
          ? ecomAdminApi
              .getUPISettings()
              .catch(() => ({ upiVpa: "", upiPayeeName: "" }))
          : { upiVpa: "", upiPayeeName: "" },
      ]);
      setCategories(cats || []);
      setProducts(prods || []);
      setInventory(inv || []);
      setOrders(ords || []);
      setUpi(upiSettings);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to load admin");
    }
  }

  useEffect(() => {
    void loadAll();
  }, []);

  async function createCategory() {
    setError("");
    setNotice("");
    try {
      await ecomAdminApi.saveCategory({ name: catName, active: true });
      setCatName("");
      setNotice("Category saved");
      await loadAll();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to save category");
    }
  }

  async function createProduct() {
    setError("");
    setNotice("");
    try {
      await ecomAdminApi.saveProduct({
        categoryId: prodCatId,
        name: prodName,
        description: prodDesc,
        hsnCode: prodHSN,
        gstRateBps: Number(prodGST),
        gstInclusive: prodGSTIncl,
        active: true,
      });
      setProdName("");
      setProdDesc("");
      setProdHSN("");
      setNotice("Product created");
      await loadAll();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to create product");
    }
  }

  async function createSKU() {
    setError("");
    setNotice("");
    try {
      const minor = Math.round(Number(skuPriceRupees) * 100);
      await ecomAdminApi.saveSKU({
        productId: skuProductId,
        skuCode,
        title: skuTitle,
        priceMinor: minor,
        currency: "INR",
        active: true,
      });
      setSkuCode("");
      setSkuTitle("");
      setSkuPriceRupees("");
      setNotice("SKU added");
      await loadAll();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to add SKU");
    }
  }

  async function uploadImage(productId: string, file: File) {
    setError("");
    setNotice("");
    try {
      const presigned = await ecomAdminApi.beginImageUpload(
        productId,
        file.name,
        file.type || "image/jpeg",
      );
      const res = await fetch(presigned.uploadUrl, {
        method: "PUT",
        headers: { "Content-Type": file.type || "image/jpeg" },
        body: file,
      });
      if (!res.ok) throw new Error(`S3 upload failed (${res.status})`);
      await ecomAdminApi.attachImage(productId, {
        objectKey: presigned.objectKey,
        fileName: file.name,
        contentType: file.type || "image/jpeg",
      });
      setNotice("Image uploaded");
      await loadAll();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Image upload failed");
    }
  }

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap gap-2">
        {canReadCatalog && (
          <Button
            variant={tab === "catalog" ? "default" : "outline"}
            onClick={() => setTab("catalog")}
          >
            Catalog & SKUs
          </Button>
        )}
        {canReadInventory && (
          <Button
            variant={tab === "inventory" ? "default" : "outline"}
            onClick={() => setTab("inventory")}
          >
            Inventory
          </Button>
        )}
        {canReadOrders && (
          <Button
            variant={tab === "orders" ? "default" : "outline"}
            onClick={() => setTab("orders")}
          >
            Orders ({orders.length})
          </Button>
        )}
        {canViewUPI && (
          <Button
            variant={tab === "settings" ? "default" : "outline"}
            onClick={() => setTab("settings")}
          >
            UPI QR Settings
          </Button>
        )}
      </div>

      {error && (
        <p className="rounded-md bg-rose-50 px-4 py-2.5 text-sm text-rose-700">
          {error}
        </p>
      )}
      {notice && (
        <p className="rounded-md bg-emerald-50 px-4 py-2.5 text-sm text-emerald-800">
          {notice}
        </p>
      )}

      {tab === "catalog" && canReadCatalog && (
        <div className="space-y-6">
          {canManageCatalog && (
            <Card className="space-y-3 p-4">
              <div className="flex flex-wrap items-center justify-between gap-2">
                <div>
                  <h3 className="font-bold">Bulk Import (XLSX / CSV)</h3>
                  <p className="text-xs text-slate-500">
                    Single flat sheet to upsert Categories, Products, SKUs, and
                    Initial Stock.
                  </p>
                </div>
                <div className="flex flex-wrap gap-2">
                  <Button
                    variant="outline"
                    onClick={() =>
                      void ecomAdminApi.downloadImportSample("xlsx")
                    }
                  >
                    <ArrowDownToLine size={14} /> Sample (.xlsx)
                  </Button>
                  <Button
                    variant="outline"
                    onClick={() =>
                      void ecomAdminApi.downloadImportSample("csv")
                    }
                  >
                    <ArrowDownToLine size={14} /> Sample (.csv)
                  </Button>
                </div>
              </div>
              <label className="inline-flex cursor-pointer items-center gap-2 rounded-md border border-slate-300 px-3 py-2 text-xs font-semibold hover:bg-slate-50">
                <Upload size={14} />
                Choose .xlsx or .csv file to import
                <input
                  type="file"
                  accept=".xlsx,.csv"
                  className="hidden"
                  onChange={async (e) => {
                    const file = e.target.files?.[0];
                    e.target.value = "";
                    if (!file) return;
                    setError("");
                    setNotice("");
                    try {
                      const res = await ecomAdminApi.importCatalog(file);
                      setNotice(
                        `Imported ${res.totalRows} rows (${res.categoriesCreated} new categories, ${res.productsUpserted} products, ${res.skusUpserted} SKUs, ${res.stockAdjusted} stock updates)`,
                      );
                      await loadAll();
                    } catch (err) {
                      setError(
                        err instanceof Error ? err.message : "Import failed",
                      );
                    }
                  }}
                />
              </label>
            </Card>
          )}
          {canManageCatalog && (
            <div className="grid gap-4 lg:grid-cols-3">
            <Card className="space-y-3 p-4">
              <h3 className="font-bold">Add Category</h3>
              <Input
                placeholder="Category name"
                value={catName}
                onChange={(e) => setCatName(e.target.value)}
              />
              <Button onClick={() => void createCategory()}>
                <Plus size={14} /> Save Category
              </Button>
            </Card>

            <Card className="space-y-3 p-4">
              <h3 className="font-bold">Add Product</h3>
              <Select
                value={prodCatId}
                onChange={(e) => setProdCatId(e.target.value)}
              >
                <option value="">No category</option>
                {categories.map((c) => (
                  <option key={c.id} value={c.id}>
                    {c.name}
                  </option>
                ))}
              </Select>
              <Input
                placeholder="Product name"
                value={prodName}
                onChange={(e) => setProdName(e.target.value)}
              />
              <Input
                placeholder="Description"
                value={prodDesc}
                onChange={(e) => setProdDesc(e.target.value)}
              />
              <div className="grid grid-cols-2 gap-2">
                <Input
                  placeholder="HSN Code"
                  value={prodHSN}
                  onChange={(e) => setProdHSN(e.target.value)}
                />
                <Select
                  value={prodGST}
                  onChange={(e) => setProdGST(e.target.value)}
                >
                  <option value="0">GST 0%</option>
                  <option value="500">GST 5%</option>
                  <option value="1200">GST 12%</option>
                  <option value="1800">GST 18%</option>
                  <option value="2800">GST 28%</option>
                </Select>
              </div>
              <label className="flex items-center gap-2 text-xs">
                <input
                  type="checkbox"
                  checked={prodGSTIncl}
                  onChange={(e) => setProdGSTIncl(e.target.checked)}
                />
                Price is GST-inclusive
              </label>
              <Button onClick={() => void createProduct()}>
                <Plus size={14} /> Save Product
              </Button>
            </Card>

            <Card className="space-y-3 p-4">
              <h3 className="font-bold">Add SKU / Variant</h3>
              <Select
                value={skuProductId}
                onChange={(e) => setSkuProductId(e.target.value)}
              >
                <option value="">Select product</option>
                {products.map((p) => (
                  <option key={p.id} value={p.id}>
                    {p.name}
                  </option>
                ))}
              </Select>
              <Input
                placeholder="SKU Code (e.g. GOLD-10G)"
                value={skuCode}
                onChange={(e) => setSkuCode(e.target.value)}
              />
              <Input
                placeholder="Variant title (e.g. 10g Coin)"
                value={skuTitle}
                onChange={(e) => setSkuTitle(e.target.value)}
              />
              <Input
                type="number"
                placeholder="Price in INR (e.g. 1500)"
                value={skuPriceRupees}
                onChange={(e) => setSkuPriceRupees(e.target.value)}
              />
              <Button onClick={() => void createSKU()}>
                <Plus size={14} /> Save SKU
              </Button>
            </Card>
            </div>
          )}

          <Card className="divide-y divide-slate-100 p-4">
            <h3 className="mb-3 font-bold">Products ({products.length})</h3>
            {products.map((p) => (
              <div
                key={p.id}
                className="flex flex-wrap items-center justify-between gap-3 py-3"
              >
                <div>
                  <p className="font-semibold text-slate-900">
                    {p.name}{" "}
                    <span className="text-xs font-normal text-slate-500">
                      ({p.categoryName || "General"} · GST {p.gstRateBps / 100}%
                      {p.hsnCode ? ` · HSN ${p.hsnCode}` : ""})
                    </span>
                  </p>
                  <p className="text-xs text-slate-500">
                    SKUs:{" "}
                    {(p.skus || [])
                      .map(
                        (s) =>
                          `${s.skuCode} (${formatMoney(s.priceMinor)})`,
                      )
                      .join(", ") || "None"}
                  </p>
                </div>
                {canManageCatalog && (
                  <label className="inline-flex cursor-pointer items-center gap-1.5 rounded-md border border-slate-300 px-3 py-1.5 text-xs font-medium hover:bg-slate-50">
                    <Upload size={13} />
                    Upload Image
                    <input
                      type="file"
                      accept="image/*"
                      className="hidden"
                      onChange={(e) => {
                        const f = e.target.files?.[0];
                        if (f) void uploadImage(p.id, f);
                      }}
                    />
                  </label>
                )}
              </div>
            ))}
          </Card>
        </div>
      )}

      {tab === "inventory" && canReadInventory && (
        <Card className="divide-y divide-slate-100 p-4">
          <h3 className="mb-3 font-bold">Stock Levels</h3>
          {inventory.map((row) => (
            <div
              key={row.skuId}
              className="flex flex-wrap items-center justify-between gap-3 py-3"
            >
              <div>
                <p className="font-semibold text-slate-900">
                  {row.productName} — {row.skuTitle} ({row.skuCode})
                </p>
                <p className="text-xs text-slate-500">
                  On hand: {row.onHand} · Reserved: {row.reserved} · Available:{" "}
                  {row.available}
                </p>
              </div>
              {canManageInventory && (
                <div className="flex items-center gap-2">
                  <Input
                    type="number"
                    placeholder="+/- qty"
                    className="w-24"
                    value={stockDelta[row.skuId] || ""}
                    onChange={(e) =>
                      setStockDelta((prev) => ({
                        ...prev,
                        [row.skuId]: e.target.value,
                      }))
                    }
                  />
                  <Button
                    onClick={async () => {
                      try {
                        await ecomAdminApi.adjustStock(
                          row.skuId,
                          Number(stockDelta[row.skuId] || 0),
                        );
                        setStockDelta((prev) => ({ ...prev, [row.skuId]: "" }));
                        setNotice("Stock updated");
                        await loadAll();
                      } catch (err) {
                        setError(
                          err instanceof Error
                            ? err.message
                            : "Stock adjustment failed",
                        );
                      }
                    }}
                  >
                    Adjust
                  </Button>
                </div>
              )}
            </div>
          ))}
        </Card>
      )}

      {tab === "orders" && canReadOrders && (
        <Card className="divide-y divide-slate-100 p-4">
          <h3 className="mb-3 font-bold">Customer Orders</h3>
          {orders.map((ord) => (
            <div
              key={ord.id}
              className="flex flex-wrap items-center justify-between gap-3 py-3"
            >
              <div>
                <p className="font-bold text-slate-900">
                  {ord.orderNumber} — {ord.shippingName} ({ord.shippingPhone})
                </p>
                <p className="text-xs text-slate-500">
                  Status: <span className="uppercase">{ord.status}</span> ·
                  Payment:{" "}
                  <span className="uppercase">{ord.paymentStatus}</span> (
                  {ord.paymentMethod}) · Total:{" "}
                  {formatMoney(ord.totalMinor, ord.currency)} · Payable:{" "}
                  {formatMoney(ord.payableMinor, ord.currency)}
                </p>
              </div>
              <div className="flex flex-wrap items-center gap-2">
                {canManageOrders &&
                  ord.paymentStatus === "pending" &&
                  ord.status !== "cancelled" && (
                    <>
                      <Input
                        placeholder="UTR / Ref"
                        className="w-32"
                        value={payRef[ord.id] || ""}
                        onChange={(e) =>
                          setPayRef((prev) => ({
                            ...prev,
                            [ord.id]: e.target.value,
                          }))
                        }
                      />
                      <Button
                        onClick={async () => {
                          await ecomAdminApi.confirmPayment(
                            ord.id,
                            payRef[ord.id] || "CONFIRMED",
                          );
                          setNotice("Payment confirmed");
                          await loadAll();
                        }}
                      >
                        Confirm Payment
                      </Button>
                    </>
                  )}
                {canManageOrders && ord.status === "paid" && (
                  <Button
                    variant="outline"
                    onClick={async () => {
                      await ecomAdminApi.updateOrderStatus(ord.id, "packed");
                      await loadAll();
                    }}
                  >
                    Mark Packed
                  </Button>
                )}
                {canManageOrders && ord.status === "packed" && (
                  <Button
                    variant="outline"
                    onClick={async () => {
                      await ecomAdminApi.updateOrderStatus(ord.id, "shipped");
                      await loadAll();
                    }}
                  >
                    Mark Shipped
                  </Button>
                )}
                {canManageOrders && ord.status === "shipped" && (
                  <Button
                    variant="outline"
                    onClick={async () => {
                      await ecomAdminApi.updateOrderStatus(ord.id, "delivered");
                      await loadAll();
                    }}
                  >
                    Mark Delivered
                  </Button>
                )}
                <Button
                  variant="outline"
                  onClick={() =>
                    void ecomAdminApi.downloadInvoicePdf(ord.id, "en")
                  }
                >
                  <ArrowDownToLine size={14} /> Invoice
                </Button>
              </div>
            </div>
          ))}
        </Card>
      )}

      {tab === "settings" && canViewUPI && (
        <Card className="max-w-md space-y-3 p-4">
          <h3 className="font-bold">Firm UPI QR Settings</h3>
          <Input
            placeholder="Merchant UPI ID / VPA (e.g. bigdeal@icici)"
            value={upi.upiVpa}
            disabled={!canEditUPI}
            onChange={(e) => setUpi({ ...upi, upiVpa: e.target.value })}
          />
          <Input
            placeholder="Payee Name"
            value={upi.upiPayeeName}
            disabled={!canEditUPI}
            onChange={(e) => setUpi({ ...upi, upiPayeeName: e.target.value })}
          />
          {canEditUPI && (
            <Button
              onClick={async () => {
                try {
                  await ecomAdminApi.saveUPISettings(upi);
                  setNotice("UPI settings saved");
                } catch (err) {
                  setError(
                    err instanceof Error ? err.message : "Failed to save UPI",
                  );
                }
              }}
            >
              Save UPI Settings
            </Button>
          )}
        </Card>
      )}
    </div>
  );
}
