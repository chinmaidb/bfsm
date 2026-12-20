import { PromoterCollectionSchedule } from "./promoter-customers-page";
import { useEffect, useState, type SubmitEvent } from "react";
import { Plus, RefreshCw } from "lucide-react";
import { api, hasPermission } from "../lib/api";
import { Button } from "../components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "../components/ui/card";
import { Input } from "../components/ui/input";
import { Select } from "../components/ui/select";
import { optimisticCreate } from "../lib/optimistic";
import { type Row, PageHeading, Notice, Loading, DataTable } from "./shared";

export function PaymentPage({ accountType }: { accountType: string }) {
  const [rows, setRows] = useState<Row[]>([]);
  const [enrollments, setEnrollments] = useState<Row[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const canCreate =
    hasPermission("payments.create") && hasPermission("enrollments.read");
  async function load() {
    setLoading(true);
    setError("");
    try {
      const [p, e] = await Promise.all([
        api<Row[]>(
          accountType === "member" ? "/member/payments" : "/payments/mine",
        ),
        !hasPermission("enrollments.read")
          ? Promise.resolve([] as Row[])
          : api<Row[]>(
              accountType === "member"
                ? "/member/enrollments"
                : "/enrollments/mine",
            ),
      ]);
      setRows(p);
      setEnrollments(e);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not load payments");
    } finally {
      setLoading(false);
    }
  }
  useEffect(() => {
    void load();
  }, []);
  async function submit(event: SubmitEvent<HTMLFormElement>) {
    event.preventDefault();
    setBusy(true);
    setError("");
    const element = event.currentTarget;
    const form = new FormData(element);
    const enrollment = enrollments.find(
      (item) => item.id === form.get("enrollmentId"),
    );
    if (!enrollment) {
      setError("Choose an active enrollment");
      setBusy(false);
      return;
    }
    const paidAtValue = String(form.get("paidAt") || "");
    const paidAt = paidAtValue
      ? new Date(paidAtValue).toISOString()
      : new Date().toISOString();
    const payload = {
      idempotencyKey: crypto.randomUUID(),
      memberId: enrollment.memberId,
      enrollmentId: enrollment.id,
      amountMinor: Number(form.get("amountMinor")),
      currency: enrollment.currency || "INR",
      paymentMethod: String(form.get("paymentMethod")),
      reference: String(form.get("reference") || ""),
      paidAt,
    };
    try {
      await optimisticCreate(
        setRows,
        {
          ...payload,
          receiptNumber: "Pending",
          memberName: enrollment.memberName,
          schemeName: enrollment.schemeName,
        },
        async () => {
          const saved = await api<Row>("/payments", {
            method: "POST",
            body: JSON.stringify(payload),
          });
          return {
            ...saved,
            memberName: enrollment.memberName,
            schemeName: enrollment.schemeName,
          };
        },
      );
      element.reset();
      window.dispatchEvent(new Event("schemeapp:payment-recorded"));
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not record payment");
    } finally {
      setBusy(false);
    }
  }
  return (
    <div className="page-enter">
      <PageHeading
        eyebrow="Collections"
        title="Payments & receipts"
        description="Record contributions and keep every receipt connected to its member and scheme."
      />
      {accountType === "promoter" && <PromoterCollectionSchedule />}
      {accountType !== "member" && canCreate && (
        <Card className="mb-5">
          <CardHeader>
            <div>
              <CardTitle>Record a contribution</CardTitle>
              <p className="mt-1 text-xs text-slate-400">
                A unique retry key prevents duplicate receipts.
              </p>
            </div>
            <span className="rounded-xl bg-indigo-50 p-2 text-indigo-600">
              <Plus size={16} />
            </span>
          </CardHeader>
          <CardContent>
            <form
              onSubmit={submit}
              className="grid gap-3 sm:grid-cols-2 xl:grid-cols-4"
            >
              <label className="text-xs font-semibold text-slate-600">
                Member · scheme
                <Select name="enrollmentId" className="mt-1.5" required>
                  <option value="">Select enrollment</option>
                  {enrollments
                    .filter((e) => e.status === "active")
                    .map((e) => (
                      <option key={String(e.id)} value={String(e.id)}>
                        {String(e.memberName)} · {String(e.schemeName)}
                      </option>
                    ))}
                </Select>
              </label>
              <label className="text-xs font-semibold text-slate-600">
                Amount (paise)
                <Input
                  name="amountMinor"
                  className="mt-1.5"
                  type="number"
                  min="1"
                  required
                  placeholder="e.g. 100000"
                />
              </label>
              <label className="text-xs font-semibold text-slate-600">
                Method
                <Select name="paymentMethod" className="mt-1.5">
                  <option value="">Please select a payment method</option>
                  <option value="cash">Cash</option>
                  <option value="upi">UPI</option>
                  <option value="bank_transfer">Bank transfer</option>
                  <option value="card">Card</option>
                  <option value="other">Other</option>
                </Select>
              </label>
              <label className="text-xs font-semibold text-slate-600">
                Date paid
                <Input
                  name="paidAt"
                  type="datetime-local"
                  required
                  defaultValue={new Date(
                    Date.now() - new Date().getTimezoneOffset() * 60000,
                  )
                    .toISOString()
                    .slice(0, 16)}
                  className="mt-1.5"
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
              <div className="sm:col-span-2 xl:col-span-4">
                <Button disabled={busy}>
                  {busy ? "Recording…" : "Record payment"}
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
              {accountType === "promoter"
                ? "Payments collected"
                : "Payment history"}
            </CardTitle>
            <p className="mt-1 text-xs text-slate-400">
              {accountType === "promoter"
                ? "Every contribution you have collected, with its receipt reference."
                : "Receipts are issued as soon as a payment is saved."}
            </p>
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
            columns={
              accountType === "member"
                ? [
                    "receiptNumber",
                    "schemeName",
                    "amountMinor",
                    "paidAt",
                    "paymentMethod",
                  ]
                : [
                    "receiptNumber",
                    "memberName",
                    "schemeName",
                    "amountMinor",
                    "paidAt",
                    "paymentMethod",
                  ]
            }
            actions={(row) => (
              <a
                href={`/receipt?id=${row.id}&kind=${accountType}`}
                target="_blank"
                rel="noreferrer"
                className="text-xs font-semibold text-indigo-600 hover:text-indigo-800"
              >
                Receipt
              </a>
            )}
            empty="No payments recorded for this account"
          />
        )}
      </Card>
    </div>
  );
}

