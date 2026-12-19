import { useEffect, useState, type SyntheticEvent } from "react";
import { api, hasPermission } from "../lib/api";
import { Badge } from "../components/ui/badge";
import { Button } from "../components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "../components/ui/card";
import { Input } from "../components/ui/input";
import { Select } from "../components/ui/select";
import { optimisticCreate, optimisticUpdate } from "../lib/optimistic";
import { type Row, today, PageHeading, Notice, Loading, DataTable } from "./shared";

export function IncentivePage({ accountType }: { accountType: string }) {
  const [rows, setRows] = useState<Row[]>([]);
  const [promoters, setPromoters] = useState<Row[]>([]);
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(true);
  const [busy, setBusy] = useState(false);
  const path =
    accountType === "promoter"
      ? "/promoter/incentives/mine"
      : `/reports/incentives?from=${new Date().getFullYear()}-01-01&to=${today}`;
  const isCompanyAccount = accountType === "company";
  const canCreate =
    hasPermission("incentives.create") && hasPermission("promoters.read");
  const canUpdate = hasPermission("incentives.update");
  async function load() {
    setLoading(true);
    setError("");
    try {
      const data = await api<Row[]>(path);
      setRows(data);
      if (canCreate) setPromoters(await api<Row[]>("/promoters?limit=200"));
    } catch (err) {
      setError(
        err instanceof Error ? err.message : "Could not load incentives",
      );
    } finally {
      setLoading(false);
    }
  }
  useEffect(() => {
    void load();
  }, [path, accountType]);
  async function submit(event: SyntheticEvent<HTMLFormElement>) {
    event.preventDefault();
    setBusy(true);
    setError("");
    const element = event.currentTarget;
    const f = new FormData(element);
    const promoter = promoters.find((p) => p.id === f.get("promoterId"));
    const payload = {
      promoterId: String(f.get("promoterId")),
      period: String(f.get("period")),
      amountMinor: Number(f.get("amountMinor")),
      commissionMinor: Number(f.get("commissionMinor") || 0),
      currency: String(f.get("currency") || "INR"),
      description: String(f.get("description") || ""),
    };
    const draft = {
      ...payload,
      promoterName: promoter?.name,
      totalMinor: payload.amountMinor + payload.commissionMinor,
      status: "draft",
    };
    try {
      await optimisticCreate(setRows, draft, async () => ({
        ...(await api<Row>("/promoter-incentives", {
          method: "POST",
          body: JSON.stringify(payload),
        })),
        promoterName: promoter?.name,
        totalMinor: payload.amountMinor + payload.commissionMinor,
      }));
      element.reset();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not save incentive");
    } finally {
      setBusy(false);
    }
  }
  async function setStatus(row: Row, status: string) {
    setError("");
    try {
      await optimisticUpdate(
        setRows,
        rows,
        String(row.id),
        { status },
        async () => ({
          ...row,
          ...(await api<Row>(`/promoter-incentives/${row.id}/status`, {
            method: "PATCH",
            body: JSON.stringify({ status }),
          })),
        }),
      );
    } catch (err) {
      setError(
        err instanceof Error
          ? err.message
          : "Could not update incentive status",
      );
    }
  }
  return (
    <div className="page-enter">
      <PageHeading
        eyebrow="Promoter earnings"
        title={
          isCompanyAccount
            ? "Incentives & commission"
            : "My incentive statement"
        }
        description="Track monthly incentive and commission entries, approvals, and payouts."
      />
      {canCreate && (
        <Card className="mb-5">
          <CardHeader>
            <div>
              <CardTitle>Add monthly earnings</CardTitle>
              <p className="mt-1 text-xs text-slate-400">
                Amounts are entered by an authorized user; calculation rules are
                not configured yet.
              </p>
            </div>
          </CardHeader>
          <CardContent>
            <Notice error={error} />
            <form
              onSubmit={submit}
              className="grid gap-3 sm:grid-cols-2 xl:grid-cols-5"
            >
              <label className="text-xs font-semibold text-slate-600">
                Promoter
                <Select name="promoterId" required className="mt-1.5">
                  <option value="">Choose promoter</option>
                  {promoters.map((p) => (
                    <option key={String(p.id)} value={String(p.id)}>
                      {String(p.name)}
                    </option>
                  ))}
                </Select>
              </label>
              <label className="text-xs font-semibold text-slate-600">
                Period
                <Input
                  name="period"
                  type="month"
                  defaultValue={today.slice(0, 7)}
                  required
                  className="mt-1.5"
                />
              </label>
              <label className="text-xs font-semibold text-slate-600">
                Incentive (paise)
                <Input
                  name="amountMinor"
                  type="number"
                  min="0"
                  required
                  className="mt-1.5"
                  placeholder="0"
                />
              </label>
              <label className="text-xs font-semibold text-slate-600">
                Commission (paise)
                <Input
                  name="commissionMinor"
                  type="number"
                  min="0"
                  className="mt-1.5"
                  placeholder="0"
                />
              </label>
              <label className="text-xs font-semibold text-slate-600">
                Description
                <Input
                  name="description"
                  className="mt-1.5"
                  placeholder="Monthly incentive"
                />
              </label>
              <Button disabled={busy}>
                {busy ? "Saving…" : "Add earnings"}
              </Button>
            </form>
          </CardContent>
        </Card>
      )}
      <Card>
        <CardHeader>
          <div>
            <CardTitle>
              {isCompanyAccount ? "Monthly earnings" : "Earnings history"}
            </CardTitle>
            <p className="mt-1 text-xs text-slate-400">
              Incentive and commission amounts are shown separately.
            </p>
          </div>
        </CardHeader>
        <Notice error={error} onRetry={() => void load()} />
        {loading ? (
          <Loading />
        ) : (
          <DataTable
            rows={rows}
            columns={
              isCompanyAccount
                ? [
                    "promoterName",
                    "period",
                    "amountMinor",
                    "commissionMinor",
                    "totalMinor",
                    "status",
                  ]
                : [
                    "period",
                    "amountMinor",
                    "commissionMinor",
                    "totalMinor",
                    "status",
                  ]
            }
            actions={
              canUpdate
                ? (row) =>
                    row.status === "draft" ? (
                      <Button
                        size="sm"
                        variant="outline"
                        onClick={() => void setStatus(row, "approved")}
                      >
                        Approve
                      </Button>
                    ) : row.status === "approved" ? (
                      <Button
                        size="sm"
                        variant="outline"
                        onClick={() => void setStatus(row, "paid")}
                      >
                        Mark paid
                      </Button>
                    ) : (
                      <Badge className="bg-emerald-50 text-emerald-700">
                        Paid
                      </Badge>
                    )
                : undefined
            }
            empty="No incentive entries for this period"
          />
        )}
      </Card>
    </div>
  );
}

