import { useEffect, useState, type SyntheticEvent } from "react";
import { RefreshCw } from "lucide-react";
import { api, hasPermission } from "../lib/api";
import { Badge } from "../components/ui/badge";
import { Button } from "../components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "../components/ui/card";
import { Input } from "../components/ui/input";
import { Select } from "../components/ui/select";
import { optimisticCreate } from "../lib/optimistic";
import { type Row, PageHeading, Notice, Loading, DataTable } from "./shared";

export function FinancialLedgerPage({
  direction,
}: {
  direction: "receipt" | "payment";
}) {
  const [rows, setRows] = useState<Row[]>([]);
  const [parties, setParties] = useState<Row[]>([]);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");
  async function load() {
    setLoading(true);
    setError("");
    try {
      const type = direction === "receipt" ? "customer" : "supplier";
      const endpoint =
        direction === "receipt" ? "/cash-receipts" : "/supplier-payments";
      const [entries, accounts] = await Promise.all([
        api<Row[]>(endpoint),
        api<Row[]>(`/parties?type=${type}`),
      ]);
      setRows(entries);
      setParties(accounts);
    } catch (err) {
      setError(
        err instanceof Error ? err.message : "Could not load ledger entries",
      );
    } finally {
      setLoading(false);
    }
  }
  useEffect(() => {
    void load();
  }, [direction]);
  async function submit(event: SyntheticEvent<HTMLFormElement>) {
    event.preventDefault();
    setSaving(true);
    setError("");
    const element = event.currentTarget;
    const f = new FormData(element);
    const date = String(f.get("occurredAt") || "");
    const partyID = String(f.get("partyId"));
    const party = parties.find((item) => item.id === partyID);
    const payload = {
      partyId: partyID,
      amountMinor: Number(f.get("amountMinor")),
      currency: String(f.get("currency") || "INR"),
      paymentMethod: String(f.get("paymentMethod")),
      occurredAt: date ? new Date(date).toISOString() : undefined,
      reference: String(f.get("reference") || ""),
      description: String(f.get("description") || ""),
      idempotencyKey: crypto.randomUUID(),
    };
    const path =
      direction === "receipt" ? "/cash-receipts" : "/supplier-payments";
    const draft = {
      ...payload,
      entryNumber: "Pending",
      partyName: party?.name,
      partyType: party?.partyType,
      direction,
      occurredAt: payload.occurredAt || new Date().toISOString(),
    };
    try {
      await optimisticCreate(setRows, draft, async () => ({
        ...(await api<Row>(path, {
          method: "POST",
          body: JSON.stringify(payload),
        })),
        partyName: party?.name,
        partyType: party?.partyType,
      }));
      element.reset();
    } catch (err) {
      setError(
        err instanceof Error ? err.message : "Could not record ledger entry",
      );
    } finally {
      setSaving(false);
    }
  }
  const isReceipt = direction === "receipt";
  const title = isReceipt ? "Customer receipts" : "Supplier payments";
  const partyLabel = isReceipt ? "Customer" : "Supplier";
  const canCreate = hasPermission(
    isReceipt ? "cash_receipts.create" : "supplier_payments.create",
  );
  return (
    <div className="page-enter">
      <PageHeading
        eyebrow="Cash ledger"
        title={title}
        description={
          isReceipt
            ? "Record money received from customers and issue a printable receipt."
            : "Record outgoing payments made to suppliers and issue a payment voucher."
        }
      />
      {canCreate && (
        <Card className="mb-5">
          <CardHeader>
            <div>
              <CardTitle>
                {isReceipt
                  ? "Record a customer receipt"
                  : "Record a supplier payment"}
              </CardTitle>
              <p className="mt-1 text-xs text-slate-400">
                Each entry has a unique retry key and is saved with its audit
                event.
              </p>
            </div>
            <Badge
              className={
                isReceipt
                  ? "bg-emerald-50 text-emerald-700"
                  : "bg-amber-50 text-amber-700"
              }
            >
              {isReceipt ? "Money in" : "Money out"}
            </Badge>
          </CardHeader>
          <CardContent>
            <Notice error={error} />
            <form
              onSubmit={submit}
              className="grid gap-3 sm:grid-cols-2 xl:grid-cols-4"
            >
              <label className="text-xs font-semibold text-slate-600">
                {partyLabel}
                <Select name="partyId" required className="mt-1.5">
                  <option value="">Choose {partyLabel.toLowerCase()}</option>
                  {parties.map((p) => (
                    <option key={String(p.id)} value={String(p.id)}>
                      {String(p.name)}
                    </option>
                  ))}
                </Select>
              </label>
              <label className="text-xs font-semibold text-slate-600">
                Amount (minor units)
                <Input
                  name="amountMinor"
                  type="number"
                  min="1"
                  required
                  className="mt-1.5"
                  placeholder="e.g. 25000"
                />
              </label>
              <label className="text-xs font-semibold text-slate-600">
                Method
                <Select name="paymentMethod" className="mt-1.5">
                  <option value="">Please select a method</option>
                  <option value="cash">Cash</option>
                  <option value="upi">UPI</option>
                  <option value="bank_transfer">Bank transfer</option>
                  <option value="card">Card</option>
                  <option value="cheque">Cheque</option>
                  <option value="other">Other</option>
                </Select>
              </label>
              <label className="text-xs font-semibold text-slate-600">
                Date & time
                <Input
                  name="occurredAt"
                  type="datetime-local"
                  className="mt-1.5"
                />
              </label>
              <label className="text-xs font-semibold text-slate-600">
                Currency
                <Input
                  name="currency"
                  defaultValue="INR"
                  className="mt-1.5"
                  maxLength={3}
                  disabled={true}
                />
              </label>
              <label className="text-xs font-semibold text-slate-600">
                Reference
                <Input
                  name="reference"
                  className="mt-1.5"
                  placeholder="Optional reference"
                />
              </label>
              <label className="text-xs font-semibold text-slate-600 sm:col-span-2">
                Description
                <Input
                  name="description"
                  className="mt-1.5"
                  placeholder="Optional description"
                />
              </label>
              <div className="flex items-end">
                <Button disabled={saving}>
                  {saving
                    ? "Saving…"
                    : isReceipt
                      ? "Save and issue receipt"
                      : "Save supplier payment"}
                </Button>
              </div>
            </form>
          </CardContent>
        </Card>
      )}
      <Card>
        <CardHeader>
          <div>
            <CardTitle>
              {isReceipt ? "Recent receipts" : "Recent supplier payments"}
            </CardTitle>
            <p className="mt-1 text-xs text-slate-400">Latest 200 entries</p>
          </div>
          <Button variant="outline" size="sm" onClick={() => void load()}>
            <RefreshCw size={14} />
            Refresh
          </Button>
        </CardHeader>
        <Notice error={error} onRetry={() => void load()} />
        {loading ? (
          <Loading />
        ) : (
          <DataTable
            rows={rows}
            columns={[
              "entryNumber",
              "partyName",
              "occurredAt",
              "amountMinor",
              "currency",
              "paymentMethod",
              "reference",
            ]}
            actions={(row) => (
              <a
                href={`/receipt?id=${row.id}&kind=financial`}
                target="_blank"
                rel="noreferrer"
                className="text-xs font-semibold text-indigo-600"
              >
                {isReceipt ? "Receipt" : "Voucher"}
              </a>
            )}
            empty={`No ${isReceipt ? "customer receipts" : "supplier payments"} recorded yet`}
          />
        )}
      </Card>
    </div>
  );
}

