import { useEffect, useMemo, useState } from "react";
import { ArrowDownToLine } from "lucide-react";
import { Button } from "./components/ui/button";
import { Select } from "./components/ui/select";
import { api, apiBlob } from "./lib/api";

type Row = Record<string, unknown>;
type Translation = { key: string; english: string; kannada: string };
const englishFallback: Record<string, string> = {
  "document.receipt": "INVOICE",
  "document.paymentVoucher": "PAYMENT VOUCHER",
  "document.receiptStatement":
    "*Coupons sold under loyalty programs are not liable for GST at point of sale. Applicable GST is levied when used against taxable goods/services.",
  "document.paymentStatement":
    "This document records an immutable financial ledger entry.",
  "description.schemeContribution": "Scheme contribution",
  "description.receiptFrom": "Receipt from",
  "description.paymentTo": "Payment to",
  "field.receiptNumber": "Invoice No",
  "field.voucherNumber": "Voucher No",
  "field.datePaid": "Date",
  "field.member": "Customer Name",
  "field.customer": "Customer Name",
  "field.supplier": "Supplier",
  "field.contact": "Contact",
  "field.serial": "Sr.",
  "field.description": "Description",
  "field.quantity": "Qty",
  "field.unitPrice": "Unit Price",
  "field.amount": "Amount",
  "field.paymentMode": "Payment Mode",
  "field.reference": "Reference",
  "field.notes": "Notes",
  "field.phone": "Phone",
  "field.email": "Email",
  "field.pan": "PAN",
  "field.cin": "CIN",
  "field.authorizedSignatory": "Authorized Signatory",
  "field.customFooter": "",
  "payment.cash": "Cash",
  "payment.upi": "UPI",
  "payment.bankTransfer": "Bank transfer",
  "payment.card": "Card",
  "payment.cheque": "Cheque",
  "payment.other": "Other",
};
const safe = (value: unknown) =>
  value == null || value === "" ? "—" : String(value);

const dateDMY = (value: unknown) => {
  if (!value) return "—";
  const date = new Date(String(value));
  if (Number.isNaN(date.getTime())) return String(value);
  const parts = new Intl.DateTimeFormat("en-GB", {
    day: "2-digit",
    month: "2-digit",
    year: "numeric",
    timeZone: "Asia/Kolkata",
  }).formatToParts(date);
  const get = (t: string) => parts.find((p) => p.type === t)?.value || "";
  return `${get("day")}-${get("month")}-${get("year")}`;
};

const couponMonthText = (value: unknown) => {
  if (!value) return "—";
  const date = new Date(String(value));
  if (Number.isNaN(date.getTime())) return "—";
  const parts = new Intl.DateTimeFormat("en-US", {
    month: "long",
    year: "2-digit",
    timeZone: "Asia/Kolkata",
  }).formatToParts(date);
  const m = parts.find((p) => p.type === "month")?.value || "";
  const y = parts.find((p) => p.type === "year")?.value || "";
  return m && y ? `${m} - ${y}` : "—";
};

const rsMoney = (minor: unknown, currency: string) => {
  const num = Number(minor || 0) / 100;
  const formatted = new Intl.NumberFormat("en-IN", {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  }).format(Math.abs(num));
  const prefix = currency.toUpperCase() === "INR" ? "Rs." : `${currency.toUpperCase()} `;
  return `${num < 0 ? "-" : ""}${prefix}${formatted}`;
};

export function ReceiptPage({ accountType }: { accountType: string }) {
  const params = new URLSearchParams(window.location.search);
  const id = params.get("id") || "";
  const financial = params.get("kind") === "financial";
  const [language, setLanguage] = useState<"en" | "kn">(
    params.get("lang") === "kn" ? "kn" : "en",
  );
  const [data, setData] = useState<Row | null>(null);
  const [firm, setFirm] = useState<Row>({});
  const [translations, setTranslations] = useState<Translation[]>([]);
  const [loading, setLoading] = useState(Boolean(id));
  const [downloadingPdf, setDownloadingPdf] = useState(false);
  const [error, setError] = useState("");
  const receiptEndpoint = financial
    ? `/financial-entries/${id}/receipt`
    : accountType === "member"
      ? `/member/payments/${id}/receipt`
      : `/payments/${id}/receipt`;

  useEffect(() => {
    let active = true;
    Promise.all([
      api<Row>(receiptEndpoint),
      api<Row>("/firm-profile").catch(() => ({}) as Row),
      api<Translation[]>("/print-translations").catch(() => []),
    ])
      .then(([entry, profile, labels]) => {
        if (active) {
          setData(entry);
          setFirm(profile);
          setTranslations(labels);
        }
      })
      .catch((err) => {
        if (active)
          setError(
            err instanceof Error ? err.message : "Could not load receipt",
          );
      })
      .finally(() => {
        if (active) setLoading(false);
      });
    return () => {
      active = false;
    };
  }, [receiptEndpoint]);

  const labels = useMemo(
    () => new Map(translations.map((item) => [item.key, item])),
    [translations],
  );
  const t = (key: string) => {
    const item = labels.get(key);
    const english = englishFallback[key] ?? item?.english ?? key;
    if (language === "en") return english;
    return item?.kannada.trim() ? item.kannada : english;
  };
  useEffect(() => {
    document.documentElement.lang = language === "kn" ? "kn" : "en";
    if (language === "kn") void document.fonts?.ready;
  }, [language]);

  const supplierPayment = financial && data?.direction === "payment";
  const partyLabel = supplierPayment
    ? t("field.supplier")
    : financial
      ? t("field.customer")
      : t("field.member");
  const partyName = financial ? data?.partyName : data?.memberName;
  const recordNumber = financial ? data?.entryNumber : data?.receiptNumber;
  const recordedAt = financial ? data?.occurredAt : data?.paidAt;
  const currency = String(data?.currency || "INR");
  const amount = rsMoney(data?.amountMinor, currency);
  const zeroAmount = rsMoney(0, currency);
  const couponMonth = couponMonthText(recordedAt);
  const rawDescription =
    typeof data?.description === "string" ? data.description : "";
  const description = financial
    ? rawDescription ||
      `${t(supplierPayment ? "description.paymentTo" : "description.receiptFrom")} ${safe(partyName)}`
    : couponMonth !== "—" && data?.schemeName
      ? `${couponMonth} Coupon under ${String(data.schemeName)}`
      : `${t("description.schemeContribution")}${data?.schemeName ? ` — ${String(data.schemeName)}` : ""}`;
  const reference = data?.reference == null ? "" : String(data.reference);

  const addressLine1 = firm.address ? String(firm.address) : "";
  const addressLine2 = [firm.city, firm.pinCode].filter(Boolean).map(String).join(" - ");
  const addressLine3 = [firm.district, firm.state].filter(Boolean).map(String).join(", ");
  const contactMetaLine = [
    firm.email ? `${t("field.email")}: ${String(firm.email)}` : "",
    firm.gstin ? `GST: ${String(firm.gstin)}` : "",
    firm.phone ? `${t("field.phone")}: ${String(firm.phone)}` : "",
  ]
    .filter(Boolean)
    .join(" | ");
  const taxMetaLine = [
    firm.pan ? `${t("field.pan")}: ${String(firm.pan)}` : "",
    firm.cin ? `${t("field.cin")}: ${String(firm.cin)}` : "",
  ]
    .filter(Boolean)
    .join(" | ");

  const methodKey = (
    {
      cash: "payment.cash",
      upi: "payment.upi",
      bank_transfer: "payment.bankTransfer",
      card: "payment.card",
      cheque: "payment.cheque",
    } as Record<string, string>
  )[String(data?.paymentMethod || "").toLowerCase()];
  const customFooter = language === "kn" ? t("field.customFooter") : "";

  async function generatePdf() {
    if (!id || downloadingPdf) return;
    setDownloadingPdf(true);
    setError("");
    try {
      const { blob, filename } = await apiBlob(
        `${receiptEndpoint}/pdf?lang=${encodeURIComponent(language)}`,
      );
      const url = URL.createObjectURL(blob);
      const link = document.createElement("a");
      link.href = url;
      link.download =
        filename ||
        `${supplierPayment ? "voucher" : "invoice"}-${recordNumber ? String(recordNumber) : id}.pdf`;
      document.body.appendChild(link);
      link.click();
      link.remove();
      setTimeout(() => URL.revokeObjectURL(url), 1000);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not generate PDF");
    } finally {
      setDownloadingPdf(false);
    }
  }

  return (
    <main
      className={`receipt-page mx-auto min-h-screen max-w-225 bg-white px-5 py-8 text-slate-900 sm:px-10 print:min-h-0 print:max-w-none print:px-0 print:py-0 ${language === "kn" ? "font-kannada" : ""}`}
    >
      <div className="mb-8 flex flex-wrap items-center justify-between gap-3 border-b border-slate-200 pb-5 print:hidden">
        <a href="/" className="text-sm font-bold text-indigo-700">
          ← {safe(firm.companyName)}
        </a>
        <div className="flex items-center gap-2">
          <label className="sr-only" htmlFor="receipt-language">
            Print language
          </label>
          <Select
            id="receipt-language"
            aria-label="Print language"
            value={language}
            onChange={(event) => setLanguage(event.target.value as "en" | "kn")}
          >
            <option value="en">English</option>
            <option value="kn">ಕನ್ನಡ</option>
          </Select>
          <Button
            onClick={() => void generatePdf()}
            disabled={!id || loading || !data || downloadingPdf}
          >
            <ArrowDownToLine size={15} />
            {downloadingPdf
              ? language === "kn"
                ? "PDF ಸಿದ್ಧವಾಗುತ್ತಿದೆ…"
                : "Generating PDF…"
              : language === "kn"
                ? "ಮುದ್ರಿಸಿ / PDF ಉಳಿಸಿ"
                : "Print / Save PDF"}
          </Button>
        </div>
      </div>
      {error && (
        <p
          role="alert"
          className="mb-5 rounded-xl bg-rose-50 p-4 text-sm text-rose-700"
        >
          {error}
        </p>
      )}
      {!id ? (
        <p className="text-sm text-rose-600">Entry ID is missing.</p>
      ) : loading ? (
        <p className="py-16 text-center text-sm text-slate-500">Loading…</p>
      ) : !data ? (
        <p className="text-sm text-slate-500">Entry not found.</p>
      ) : (
        <article className="mx-auto max-w-195 bg-white px-2 py-4 sm:px-0 print:max-w-none print:px-0 print:py-0">
          <header className="mb-6 text-center">
            <div className="mx-auto mb-3 flex justify-center">
              <svg
                width="64"
                height="64"
                viewBox="0 0 64 64"
                fill="none"
                xmlns="http://www.w3.org/2000/svg"
              >
                <path
                  d="M29 10L9 32L29 54"
                  stroke="#22272e"
                  strokeWidth="4.5"
                  strokeLinecap="square"
                  strokeLinejoin="miter"
                />
                <path
                  d="M35 10L55 32L35 54"
                  stroke="#22272e"
                  strokeWidth="4.5"
                  strokeLinecap="square"
                  strokeLinejoin="miter"
                />
                <rect x="22" y="21" width="4.5" height="22" fill="#84cc16" />
                <rect x="29.75" y="13" width="4.5" height="38" fill="#84cc16" />
                <rect x="37.5" y="21" width="4.5" height="22" fill="#84cc16" />
              </svg>
            </div>
            <h1 className="mb-3 text-xl font-extrabold tracking-wide">
              {supplierPayment
                ? t("document.paymentVoucher")
                : language === "kn"
                  ? t("document.receipt")
                  : "INVOICE"}
            </h1>
            <p className="text-sm text-slate-800">
              {safe(firm.companyName || "BIG DEAL VENTURES PRIVATE LIMITED")}
            </p>
            {addressLine1 && (
              <p className="text-sm text-slate-800">{addressLine1}</p>
            )}
            {addressLine2 && (
              <p className="text-sm text-slate-800">{addressLine2}</p>
            )}
            {addressLine3 && (
              <p className="text-sm text-slate-800">{addressLine3}</p>
            )}
            {contactMetaLine && (
              <p className="text-sm text-slate-800">{contactMetaLine}</p>
            )}
            {taxMetaLine && (
              <p className="text-sm text-slate-800">{taxMetaLine}</p>
            )}
          </header>

          <div className="mb-4 grid gap-x-8 gap-y-1.5 text-sm sm:grid-cols-2">
            <p>
              {supplierPayment
                ? `${t("field.voucherNumber")}:`
                : `${t("field.receiptNumber")}`}{" "}
              {safe(recordNumber)}
            </p>
            <p>
              {t("field.datePaid")}: {dateDMY(recordedAt)}
            </p>
            <p>
              {partyLabel}: {safe(partyName)}
            </p>
            <p>
              {t("field.contact")}:{" "}
              {safe(financial ? data.partyPhone : data.memberPhone)}
            </p>
            {!financial && (
              <p>
                {language === "kn"
                  ? "ಕೂಪನ್ ಖರೀದಿ ತಿಂಗಳು"
                  : "Coupon Purchase Month"}
                : {couponMonth}
              </p>
            )}
          </div>

          <div className="overflow-x-auto">
            <table className="w-full border-collapse text-sm">
              <thead>
                <tr>
                  <th className="w-12 border border-slate-600 px-2 py-2 text-left font-bold">
                    {t("field.serial")}
                  </th>
                  <th className="border border-slate-600 px-2 py-2 text-left font-bold">
                    {t("field.description")}
                  </th>
                  <th className="w-16 border border-slate-600 px-2 py-2 text-center font-bold">
                    {t("field.quantity")}
                  </th>
                  <th className="w-32 border border-slate-600 px-2 py-2 text-right font-bold">
                    {t("field.unitPrice")}
                  </th>
                  <th className="w-32 border border-slate-600 px-2 py-2 text-right font-bold">
                    {t("field.amount")}
                  </th>
                </tr>
              </thead>
              <tbody>
                <tr>
                  <td className="border border-slate-600 px-2 py-2">1</td>
                  <td className="border border-slate-600 px-2 py-2">
                    {description}
                  </td>
                  <td className="border border-slate-600 px-2 py-2 text-center">
                    1
                  </td>
                  <td className="border border-slate-600 px-2 py-2 text-right">
                    {amount}
                  </td>
                  <td className="border border-slate-600 px-2 py-2 text-right">
                    {amount}
                  </td>
                </tr>
                <tr>
                  <td colSpan={4} className="border border-slate-600 px-2 py-2">
                    {language === "kn" ? "ಉಪಮೊತ್ತ" : "Subtotal"}
                  </td>
                  <td className="border border-slate-600 px-2 py-2 text-right">
                    {amount}
                  </td>
                </tr>
                <tr>
                  <td colSpan={4} className="border border-slate-600 px-2 py-2">
                    GST (0%)
                  </td>
                  <td className="border border-slate-600 px-2 py-2 text-right">
                    {zeroAmount}
                  </td>
                </tr>
                <tr className="font-bold">
                  <td colSpan={4} className="border border-slate-600 px-2 py-2">
                    {language === "kn" ? "ಒಟ್ಟು" : "Total"}
                  </td>
                  <td className="border border-slate-600 px-2 py-2 text-right">
                    {amount}
                  </td>
                </tr>
              </tbody>
            </table>
          </div>

          <p className="mt-2 text-xs italic text-slate-800">
            {financial || language === "kn"
              ? t(
                  supplierPayment
                    ? "document.paymentStatement"
                    : "document.receiptStatement",
                )
              : "*Coupons sold under loyalty programs are not liable for GST at point of sale. Applicable GST is levied when used against taxable goods/services."}
          </p>

          <div className="mt-5 space-y-0.5 text-sm italic">
            <p>
              {t("field.paymentMode")}:{" "}
              {methodKey ? t(methodKey) : safe(data.paymentMethod)}
            </p>
            {reference && (
              <p>
                {String(data.paymentMethod || "").toLowerCase() === "upi" &&
                language !== "kn"
                  ? "UTR"
                  : t("field.reference")}
                : {reference}
              </p>
            )}
            {financial && rawDescription && (
              <p>
                {t("field.notes")}: {rawDescription}
              </p>
            )}
          </div>

          {customFooter && (
            <p className="mt-4 text-sm italic">{customFooter}</p>
          )}

          <footer className="mt-7 text-left text-sm">
            <p className="italic">{t("field.authorizedSignatory")}</p>
            <p className="mt-0.5 text-slate-800">
              {safe(firm.companyName || "BIG DEAL VENTURES PRIVATE LIMITED")}
            </p>
          </footer>
        </article>
      )}
    </main>
  );
}
