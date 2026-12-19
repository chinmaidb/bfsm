import { useEffect, useState } from "react";
import { RefreshCw, Search } from "lucide-react";
import { api } from "../lib/api";
import { Button } from "../components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "../components/ui/card";
import { Input } from "../components/ui/input";
import { Select } from "../components/ui/select";
import { type Row, today, monthStart, PageHeading, Notice, Loading, DataTable } from "./shared";

export function ReportsPage() {
  const [kind, setKind] = useState("payments");
  const [from, setFrom] = useState(monthStart);
  const [to, setTo] = useState(today);
  const [partyId, setPartyId] = useState("");
  const [parties, setParties] = useState<Row[]>([]);
  const [rows, setRows] = useState<Row[]>([]);
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);
  async function load() {
    setLoading(true);
    setError("");
    try {
      const party =
        kind === "party-ledger" && partyId
          ? `&partyId=${encodeURIComponent(partyId)}`
          : "";
      setRows(
        await api<Row[]>(`/reports/${kind}?from=${from}&to=${to}${party}`),
      );
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not load report");
    } finally {
      setLoading(false);
    }
  }
  useEffect(() => {
    if (kind === "party-ledger") {
      setRows([]);
      setError("");
      void api<Row[]>("/parties")
        .then(setParties)
        .catch((err) =>
          setError(
            err instanceof Error ? err.message : "Could not load parties",
          ),
        );
    } else {
      void load();
    }
  }, [kind]);
  const columns: Record<string, string[]> = {
    payments: [
      "receiptNumber",
      "paidAt",
      "memberName",
      "promoterName",
      "amountMinor",
      "paymentMethod",
    ],
    daybook: ["date", "receiptCount", "totalMinor", "currency"],
    dues: [
      "promoterName",
      "memberName",
      "schemeName",
      "monthlyContributionMinor",
      "paidMinor",
      "totalDueMinor",
    ],
    incentives: [
      "promoterName",
      "period",
      "amountMinor",
      "commissionMinor",
      "totalMinor",
      "status",
    ],
    "draw-results": [
      "drawMonth",
      "schemeName",
      "memberName",
      "memberNumber",
      "chosenAt",
      "notes",
    ],
    cashbook: ["date", "receiptsMinor", "paymentsMinor", "currency"],
    "customer-receipts": [
      "entryNumber",
      "partyName",
      "occurredAt",
      "amountMinor",
      "currency",
      "paymentMethod",
    ],
    "supplier-payments": [
      "entryNumber",
      "partyName",
      "occurredAt",
      "amountMinor",
      "currency",
      "paymentMethod",
    ],
    "party-ledger": [
      "entryNumber",
      "direction",
      "occurredAt",
      "amountMinor",
      "currency",
      "paymentMethod",
      "partyName",
    ],
  };
  return (
    <div className="page-enter">
      <PageHeading
        eyebrow="Insights"
        title="Reports"
        description="Review scheme collections, the customer/supplier cashbook, promoter dues, and draw history."
      />
      <Card>
        <CardHeader>
          <div>
            <CardTitle>Report explorer</CardTitle>
            <p className="mt-1 text-xs text-slate-400">
              Choose a view and date range to query the ledger.
            </p>
          </div>
          <Button variant="outline" size="sm" onClick={() => void load()}>
            <RefreshCw size={14} />
            Refresh
          </Button>
        </CardHeader>
        <CardContent className="flex flex-col gap-3 border-b border-slate-100 sm:flex-row sm:items-end">
          <label className="text-xs font-semibold text-slate-600">
            Report
            <Select
              className="mt-1.5"
              value={kind}
              onChange={(e) => setKind(e.target.value)}
            >
              <option value="payments">Scheme member payments</option>
              <option value="daybook">Scheme daybook</option>
              <option value="dues">Promoter-wise dues</option>
              <option value="incentives">Monthly incentives</option>
              <option value="draw-results">Draw results</option>
              <option value="cashbook">Customer/supplier cashbook</option>
              <option value="customer-receipts">Customer receipts</option>
              <option value="supplier-payments">Supplier payments</option>
              <option value="party-ledger">Customer/supplier ledger</option>
            </Select>
          </label>
          <label className="text-xs font-semibold text-slate-600">
            From
            <Input
              className="mt-1.5"
              type="date"
              value={from}
              onChange={(e) => setFrom(e.target.value)}
            />
          </label>
          <label className="text-xs font-semibold text-slate-600">
            To
            <Input
              className="mt-1.5"
              type="date"
              value={to}
              onChange={(e) => setTo(e.target.value)}
            />
          </label>
          {kind === "party-ledger" && (
            <label className="text-xs font-semibold text-slate-600">
              Party
              <Select
                className="mt-1.5"
                value={partyId}
                onChange={(e) => setPartyId(e.target.value)}
              >
                <option value="">Choose party</option>
                {parties.map((p) => (
                  <option key={String(p.id)} value={String(p.id)}>
                    {String(p.name)} · {String(p.partyType)}
                  </option>
                ))}
              </Select>
            </label>
          )}
          <Button onClick={() => void load()}>
            <Search size={15} />
            Generate
          </Button>
        </CardContent>
        <Notice error={error} />
        {loading ? (
          <Loading />
        ) : (
          <DataTable
            rows={rows}
            columns={columns[kind]}
            empty="No report rows in this date range"
          />
        )}
      </Card>
    </div>
  );
}

