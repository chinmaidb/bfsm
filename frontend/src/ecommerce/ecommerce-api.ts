import { api, apiBlob } from "../lib/api";

export type Category = {
  id: string;
  name: string;
  slug: string;
  description: string;
  active: boolean;
};

export type SKU = {
  id: string;
  productId: string;
  skuCode: string;
  title: string;
  priceMinor: number;
  currency: string;
  active: boolean;
  available: number;
};

export type ProductImage = {
  id: string;
  productId: string;
  objectKey: string;
  fileName: string;
  contentType: string;
  sortOrder: number;
  url?: string;
};

export type Product = {
  id: string;
  categoryId?: string;
  categoryName?: string;
  name: string;
  slug: string;
  description: string;
  hsnCode: string;
  gstRateBps: number;
  gstInclusive: boolean;
  active: boolean;
  skus?: SKU[];
  images?: ProductImage[];
};

export type CartLine = {
  skuId: string;
  productId: string;
  skuCode: string;
  productName: string;
  skuTitle: string;
  hsnCode: string;
  gstRateBps: number;
  gstInclusive: boolean;
  unitPriceMinor: number;
  currency: string;
  quantity: number;
  available: number;
  imageUrl?: string;
};

export type Cart = {
  id: string;
  userId: string;
  items: CartLine[];
  subtotalMinor: number;
  taxMinor: number;
  totalMinor: number;
  currency: string;
};

export type EligibleCredit = {
  memberId: string;
  availableMinor: number;
  enrollments: {
    enrollmentId: string;
    schemeName: string;
    status: string;
    paidMinor: number;
    redeemedMinor: number;
    availableMinor: number;
  }[];
};

export type OrderItem = {
  id?: string;
  skuId: string;
  skuCode: string;
  productName: string;
  skuTitle: string;
  hsnCode: string;
  quantity: number;
  unitPriceMinor: number;
  gstRateBps: number;
  gstInclusive: boolean;
  taxMinor: number;
  lineTotalMinor: number;
};

export type Order = {
  id: string;
  orderNumber: string;
  userId: string;
  status: "placed" | "paid" | "packed" | "shipped" | "delivered" | "cancelled";
  subtotalMinor: number;
  taxMinor: number;
  totalMinor: number;
  schemeCreditMinor: number;
  payableMinor: number;
  currency: string;
  paymentMethod: string;
  paymentStatus: "pending" | "paid" | "failed" | "refunded";
  paymentReference?: string;
  upiUri?: string;
  shippingName: string;
  shippingPhone: string;
  shippingAddress: string;
  notes?: string;
  placedAt: string;
  paidAt?: string;
  items?: OrderItem[];
};

export type InventoryView = {
  skuId: string;
  skuCode: string;
  productName: string;
  skuTitle: string;
  onHand: number;
  reserved: number;
  available: number;
};

export type UPISettings = {
  upiVpa: string;
  upiPayeeName: string;
};

export const formatMoney = (minor: number, currency = "INR") =>
  new Intl.NumberFormat("en-IN", {
    style: "currency",
    currency,
    minimumFractionDigits: 2,
  }).format((minor || 0) / 100);

export const splitCGSTSGST = (taxMinor: number) => {
  const cgst = Math.floor((taxMinor || 0) / 2);
  const sgst = (taxMinor || 0) - cgst;
  return { cgst, sgst };
};

export type ImportResult = {
  totalRows: number;
  categoriesCreated: number;
  productsUpserted: number;
  skusUpserted: number;
  stockAdjusted: number;
};

export const publicStoreApi = {
  categories: () => api<Category[]>("/public/store/categories"),
  products: (categoryId = "", q = "") => {
    const p = new URLSearchParams();
    if (categoryId) p.set("categoryId", categoryId);
    if (q) p.set("q", q);
    const qs = p.toString();
    return api<Product[]>(`/public/store/products${qs ? `?${qs}` : ""}`);
  },
  cart: () => api<Cart>("/public/store/cart"),
  setCartItem: (skuId: string, quantity: number) =>
    api<Cart>("/public/store/cart/items", {
      method: "PUT",
      body: JSON.stringify({ skuId, quantity }),
    }),
};

export const storeApi = {
  categories: () => api<Category[]>("/store/categories"),
  products: (categoryId = "", q = "") => {
    const p = new URLSearchParams();
    if (categoryId) p.set("categoryId", categoryId);
    if (q) p.set("q", q);
    const qs = p.toString();
    return api<Product[]>(`/store/products${qs ? `?${qs}` : ""}`);
  },
  cart: () => api<Cart>("/store/cart"),
  setCartItem: (skuId: string, quantity: number) =>
    api<Cart>("/store/cart/items", {
      method: "PUT",
      body: JSON.stringify({ skuId, quantity }),
    }),
  mergeGuestCart: () => api<Cart>("/store/cart/merge", { method: "POST" }),
  clearCart: () => api<void>("/store/cart", { method: "DELETE" }),
  schemeCredit: () => api<EligibleCredit>("/store/scheme-credit"),
  placeOrder: (payload: {
    idempotencyKey: string;
    paymentMethod: string;
    useSchemeCredit: boolean;
    schemeCreditMinor?: number;
    shippingName: string;
    shippingPhone: string;
    shippingAddress: string;
    notes?: string;
  }) =>
    api<Order>("/store/orders", {
      method: "POST",
      body: JSON.stringify(payload),
    }),
  myOrders: () => api<Order[]>("/store/orders"),
  getOrder: (id: string) => api<Order>(`/store/orders/${id}`),
  cancelOrder: (id: string, reason = "") =>
    api<Order>(`/store/orders/${id}/cancel`, {
      method: "POST",
      body: JSON.stringify({ reason }),
    }),
  getOrderUPIQRUrl: async (id: string) => {
    const { blob } = await apiBlob(`/store/orders/${id}/upi-qr`);
    return URL.createObjectURL(blob);
  },
  downloadInvoicePdf: async (id: string, lang: "en" | "kn" = "en") => {
    const { blob, filename } = await apiBlob(
      `/store/orders/${id}/invoice/pdf?lang=${lang}`,
    );
    const url = URL.createObjectURL(blob);
    const link = document.createElement("a");
    link.href = url;
    link.download = filename || `invoice-${id}.pdf`;
    document.body.appendChild(link);
    link.click();
    link.remove();
    setTimeout(() => URL.revokeObjectURL(url), 1000);
  },
  downloadImportSample: async (format: "xlsx" | "csv") => {
    const { blob, filename } = await apiBlob(
      `/ecommerce/import/sample?format=${format}`,
    );
    const url = URL.createObjectURL(blob);
    const link = document.createElement("a");
    link.href = url;
    link.download = filename || `ecommerce-import-sample.${format}`;
    document.body.appendChild(link);
    link.click();
    link.remove();
    setTimeout(() => URL.revokeObjectURL(url), 1000);
  },
  importCatalog: async (file: File) => {
    const form = new FormData();
    form.append("file", file);
    return api<ImportResult>("/ecommerce/import", {
      method: "POST",
      body: form,
    });
  },
};

export const ecomAdminApi = {
  categories: () => api<Category[]>("/ecommerce/categories"),
  saveCategory: (cat: Partial<Category>) =>
    api<Category>(
      cat.id ? `/ecommerce/categories/${cat.id}` : "/ecommerce/categories",
      {
        method: cat.id ? "PUT" : "POST",
        body: JSON.stringify(cat),
      },
    ),
  products: () => api<Product[]>("/ecommerce/products"),
  saveProduct: (prod: Partial<Product>) =>
    api<Product>(
      prod.id ? `/ecommerce/products/${prod.id}` : "/ecommerce/products",
      {
        method: prod.id ? "PUT" : "POST",
        body: JSON.stringify(prod),
      },
    ),
  saveSKU: (sku: Partial<SKU>) =>
    api<SKU>(sku.id ? `/ecommerce/skus/${sku.id}` : "/ecommerce/skus", {
      method: sku.id ? "PUT" : "POST",
      body: JSON.stringify(sku),
    }),
  beginImageUpload: (productId: string, fileName: string, contentType: string) =>
    api<{ uploadUrl: string; objectKey: string; publicUrl: string }>(
      `/ecommerce/products/${productId}/images/upload-url`,
      {
        method: "POST",
        body: JSON.stringify({ fileName, contentType }),
      },
    ),
  attachImage: (
    productId: string,
    payload: {
      objectKey: string;
      fileName: string;
      contentType: string;
      sortOrder?: number;
    },
  ) =>
    api<ProductImage>(`/ecommerce/products/${productId}/images`, {
      method: "POST",
      body: JSON.stringify(payload),
    }),
  deleteImage: (imageId: string) =>
    api<void>(`/ecommerce/images/${imageId}`, { method: "DELETE" }),
  inventory: () => api<InventoryView[]>("/ecommerce/inventory"),
  adjustStock: (skuId: string, delta: number) =>
    api<{ skuId: string; onHand: number; reserved: number }>(
      `/ecommerce/inventory/${skuId}/adjust`,
      {
        method: "POST",
        body: JSON.stringify({ delta }),
      },
    ),
  orders: (status = "") =>
    api<Order[]>(
      `/ecommerce/orders${status ? `?status=${encodeURIComponent(status)}` : ""}`,
    ),
  confirmPayment: (id: string, reference: string) =>
    api<Order>(`/ecommerce/orders/${id}/confirm-payment`, {
      method: "POST",
      body: JSON.stringify({ reference }),
    }),
  updateOrderStatus: (id: string, status: string) =>
    api<Order>(`/ecommerce/orders/${id}/status`, {
      method: "PATCH",
      body: JSON.stringify({ status }),
    }),
  getUPISettings: () => api<UPISettings>("/ecommerce/upi-settings"),
  saveUPISettings: (settings: UPISettings) =>
    api<UPISettings>("/ecommerce/upi-settings", {
      method: "PUT",
      body: JSON.stringify(settings),
    }),
  downloadInvoicePdf: async (id: string, lang: "en" | "kn" = "en") => {
    const { blob, filename } = await apiBlob(
      `/ecommerce/orders/${id}/invoice/pdf?lang=${lang}`,
    );
    const url = URL.createObjectURL(blob);
    const link = document.createElement("a");
    link.href = url;
    link.download = filename || `invoice-${id}.pdf`;
    document.body.appendChild(link);
    link.click();
    link.remove();
    setTimeout(() => URL.revokeObjectURL(url), 1000);
  },
  downloadImportSample: async (format: "xlsx" | "csv") => {
    const { blob, filename } = await apiBlob(
      `/ecommerce/import/sample?format=${format}`,
    );
    const url = URL.createObjectURL(blob);
    const link = document.createElement("a");
    link.href = url;
    link.download = filename || `ecommerce-import-sample.${format}`;
    document.body.appendChild(link);
    link.click();
    link.remove();
    setTimeout(() => URL.revokeObjectURL(url), 1000);
  },
  importCatalog: async (file: File) => {
    const form = new FormData();
    form.append("file", file);
    return api<ImportResult>("/ecommerce/import", {
      method: "POST",
      body: form,
    });
  },
};
