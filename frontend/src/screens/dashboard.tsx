import { useEffect, useState } from "react";
import { ArrowDownToLine, Check, Plus, RefreshCw, Search } from "lucide-react";
import { api, hasPermission } from "../lib/api";
import { Badge } from "../components/ui/badge";
import { Button } from "../components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "../components/ui/card";
import { type Row, todayDt, getGreeting, money, dateText, PageHeading, Notice, DataTable } from "./shared";

export function Dashboard({ accountType }: { accountType: string }) {
  const companyAccount = accountType === "company";
  const [stats, setStats] = useState<{
    members: number;
    promoters: number;
    payments: Row[];
    enrollments: Row[];
    loading: boolean;
    error: string;
  }>({
    members: 0,
    promoters: 0,
    payments: [],
    enrollments: [],
    loading: true,
    error: "",
  });
  const [duePage, setDuePage] = useState(1);
  const [dueData, setDueData] = useState<{
    items: Row[];
    page: number;
    pageSize: number;
    total: number;
    currentViewAmountMinor: number;
  }>({ items: [], page: 1, pageSize: 10, total: 0, currentViewAmountMinor: 0 });
  const [dueLoading, setDueLoading] = useState(false);
  const [dueError, setDueError] = useState("");
  const canReadDueCollections = hasPermission("collections.schedule.read");
  useEffect(() => {
    let mounted = true;
    const load = async () => {
      try {
        const [members, promoters, payments, enrollments] = await Promise.all([
          companyAccount
            ? hasPermission("members.read")
              ? api<Row[]>("/members?limit=200")
              : Promise.resolve([] as Row[])
            : accountType === "promoter"
              ? api<Row[]>("/members/mine")
              : api<Row[]>("/member/me").then((x) => [x]),
          companyAccount && hasPermission("promoters.read")
            ? api<Row[]>("/promoters?limit=200")
            : Promise.resolve([] as Row[]),
          hasPermission("payments.read")
            ? accountType === "member"
              ? api<Row[]>("/member/payments")
              : api<Row[]>("/payments/mine")
            : Promise.resolve([] as Row[]),
          hasPermission("enrollments.read")
            ? accountType === "member"
              ? api<Row[]>("/member/enrollments")
              : api<Row[]>("/enrollments/mine")
            : Promise.resolve([] as Row[]),
        ]);
        if (mounted)
          setStats({
            members: members.length,
            promoters: promoters.length,
            payments,
            enrollments,
            loading: false,
            error: "",
          });
      } catch (err) {
        if (mounted)
          setStats((s) => ({
            ...s,
            loading: false,
            error:
              err instanceof Error ? err.message : "Could not load dashboard",
          }));
      }
    };
    void load();
    return () => {
      mounted = false;
    };
  }, [accountType, companyAccount]);
  useEffect(() => {
    let mounted = true;
    if (!canReadDueCollections) {
      setDueData({
        items: [],
        page: 1,
        pageSize: 10,
        total: 0,
        currentViewAmountMinor: 0,
      });
      setDueLoading(false);
      return () => {
        mounted = false;
      };
    }
    setDueLoading(true);
    setDueError("");
    api<{
      items: Row[];
      page: number;
      pageSize: number;
      total: number;
      currentViewAmountMinor: number;
    }>(`/collections/due?page=${duePage}&pageSize=10`)
      .then((result) => {
        if (mounted) setDueData(result);
      })
      .catch((err) => {
        if (mounted)
          setDueError(
            err instanceof Error
              ? err.message
              : "Could not load upcoming collections",
          );
      })
      .finally(() => {
        if (mounted) setDueLoading(false);
      });
    return () => {
      mounted = false;
    };
  }, [accountType, canReadDueCollections, duePage]);
  useEffect(() => {
    setDuePage(1);
  }, [accountType]);
  const collected = stats.payments.reduce(
    (sum, row) => sum + Number(row.amountMinor || 0),
    0,
  );
  const title = companyAccount
    ? "A clear view of every contribution."
    : accountType === "promoter"
      ? "Your member network, in sync."
      : "Your scheme activity, in one place.";
  return (
    <div className="page-enter">
      <PageHeading
        eyebrow="Your workspace"
        title={getGreeting(todayDt)}
        description={title}
      />
      <Notice error={stats.error} />
      <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
        <Metric
          label={
            companyAccount
              ? "Members shown"
              : accountType === "member"
                ? "Member profile"
                : "Your members"
          }
          value={stats.loading ? "—" : stats.members.toLocaleString("en-IN")}
          change={
            companyAccount
              ? "First page · up to 200 records"
              : "Connected to your account"
          }
          icon="members"
        />
        {companyAccount && (
          <Metric
            label="Promoters shown"
            value={
              stats.loading ? "—" : stats.promoters.toLocaleString("en-IN")
            }
            change="First page · up to 200 records"
            icon="promoters"
          />
        )}
        <Metric
          label="Recent payments"
          value={
            stats.loading ? "—" : stats.payments.length.toLocaleString("en-IN")
          }
          change="Latest 200 records at most"
          icon="payments"
        />
        <Metric
          label="Recent total"
          value={stats.loading ? "—" : money(collected)}
          change="Sum of the visible payment history"
          icon="total"
        />
        <Metric
          label="Active enrollments shown"
          value={
            stats.loading
              ? "—"
              : stats.enrollments
                  .filter((e) => e.status === "active")
                  .length.toLocaleString("en-IN")
          }
          change="Latest 200 records at most"
          icon="enrollments"
        />
      </div>
      <div className="mt-5 grid gap-4 xl:grid-cols-[1.3fr_.7fr]">
        <Card>
          <CardHeader>
            <div>
              <CardTitle>Recent payments</CardTitle>
              <p className="mt-1 text-xs text-slate-400">
                The latest recorded contributions
              </p>
            </div>
            <Badge className="bg-indigo-50 text-indigo-700">Live data</Badge>
          </CardHeader>
          <CardContent className="p-0">
            <DataTable
              rows={stats.payments.slice(0, 6)}
              columns={[
                "receiptNumber",
                ...(accountType === "member" ? ["schemeName"] : ["memberName"]),
                "amountMinor",
                "paidAt",
              ]}
              empty="No payments recorded yet"
            />
          </CardContent>
        </Card>
        <Card>
          <CardHeader>
            <div>
              <CardTitle>Enrollment snapshot</CardTitle>
              <p className="mt-1 text-xs text-slate-400">
                Recent scheme participation
              </p>
            </div>
          </CardHeader>
          <CardContent className="space-y-4">
            {stats.enrollments.slice(0, 5).map((row, index) => (
              <div
                key={String(row.id || index)}
                className="flex items-center justify-between gap-4 border-b border-slate-100 pb-3 last:border-0 last:pb-0"
              >
                <div className="min-w-0">
                  <p className="truncate text-sm font-medium text-slate-700">
                    {String(row.schemeName || row.name || "Benefit scheme")}
                  </p>
                  <p className="mt-1 text-[11px] text-slate-400">
                    {money(
                      row.contributionMinor,
                      String(row.currency || "INR"),
                    )}{" "}
                    · {String(row.paymentFrequency || "monthly")} · Started{" "}
                    {dateText(row.startMonth)}
                  </p>
                </div>
                <Badge
                  className={
                    row.status === "active"
                      ? "bg-emerald-50 text-emerald-700"
                      : "bg-amber-50 text-amber-700"
                  }
                >
                  {String(row.status || "active")}
                </Badge>
              </div>
            ))}
            {!stats.loading && stats.enrollments.length === 0 && (
              <p className="py-8 text-center text-sm text-slate-400">
                No enrollment activity yet
              </p>
            )}
          </CardContent>
        </Card>
      </div>
      {canReadDueCollections && (
        <div className="mt-5 grid gap-4 xl:grid-cols-[minmax(0,1fr)_17rem]">
          <Card>
            <CardHeader>
              <div>
                <CardTitle>Upcoming payments</CardTitle>
                <p className="mt-1 text-xs text-slate-400">
                  Scheduled collections over the next three months, up to each
                  scheme’s end date
                </p>
              </div>
              <Badge className="bg-amber-50 text-amber-700">
                Next 3 months
              </Badge>
            </CardHeader>
            <Notice error={dueError} />
            <CardContent className="space-y-3">
              {dueLoading && (
                <p className="py-5 text-center text-sm text-slate-400">
                  Loading payment schedule…
                </p>
              )}
              {!dueLoading &&
                dueData.items.map((row, index) => (
                  <div
                    key={`${String(row.enrollmentId)}-${String(row.dueDate)}-${index}`}
                    className="flex flex-col justify-between gap-2 rounded-xl border border-slate-100 bg-slate-50/70 px-4 py-3 sm:flex-row sm:items-center"
                  >
                    <div className="min-w-0">
                      <p className="truncate text-sm font-semibold text-slate-800">
                        {String(row.schemeName || "Benefit scheme")}
                      </p>
                      <p className="mt-1 text-xs text-slate-500">
                        {row.memberName ? `${String(row.memberName)} · ` : ""}
                        {money(
                          row.contributionMinor,
                          String(row.currency || "INR"),
                        )}{" "}
                        · {String(row.paymentFrequency || "monthly")}
                      </p>
                    </div>
                    <div className="flex shrink-0 items-center gap-2">
                      <span className="text-xs text-slate-500">Due</span>
                      <Badge className="bg-white text-slate-800 ring-1 ring-slate-200">
                        {dateText(row.dueDate)}
                      </Badge>
                    </div>
                  </div>
                ))}
              {!dueLoading && dueData.total === 0 && (
                <p className="py-5 text-center text-sm text-slate-400">
                  No active scheduled payments in the next three months
                </p>
              )}
              <div className="flex flex-col justify-between gap-3 border-t border-slate-100 pt-4 sm:flex-row sm:items-center">
                <p className="text-xs text-slate-500">
                  {dueData.total === 0
                    ? "No scheduled payments"
                    : `Showing ${(dueData.page - 1) * dueData.pageSize + 1}–${Math.min(dueData.page * dueData.pageSize, dueData.total)} of ${dueData.total}`}
                </p>
                <div className="flex gap-2">
                  <Button
                    variant="outline"
                    size="sm"
                    disabled={dueLoading || dueData.page <= 1}
                    onClick={() => setDuePage((page) => Math.max(1, page - 1))}
                  >
                    Previous
                  </Button>
                  <Button
                    variant="outline"
                    size="sm"
                    disabled={
                      dueLoading ||
                      dueData.page * dueData.pageSize >= dueData.total
                    }
                    onClick={() => setDuePage((page) => page + 1)}
                  >
                    Next
                  </Button>
                </div>
              </div>
            </CardContent>
          </Card>
          <Card>
            <CardHeader>
              <div>
                <CardTitle>To collect on this page</CardTitle>
                <p className="mt-1 text-xs text-slate-400">
                  Scheduled amount for the visible page
                </p>
              </div>
            </CardHeader>
            <CardContent>
              <p className="font-display text-3xl font-extrabold tracking-tight text-slate-950">
                {dueLoading ? "—" : money(dueData.currentViewAmountMinor)}
              </p>
              <p className="mt-2 text-xs text-slate-500">
                {dueData.items.length} scheduled{" "}
                {dueData.items.length === 1 ? "payment" : "payments"} · page{" "}
                {dueData.page}
              </p>
            </CardContent>
          </Card>
        </div>
      )}
      <div className="mt-5 rounded-2xl border border-indigo-100 bg-linear-to-r from-indigo-50 to-white p-5 sm:flex sm:items-center sm:justify-between">
        <div>
          <p className="text-sm font-bold text-indigo-950">
            Monthly draw records stay transparent.
          </p>
          <p className="mt-1 text-sm text-indigo-800/70">
            Record who was chosen and keep a clear history for every scheme
            month.
          </p>
        </div>
        <div className="mt-3 flex items-center gap-2 text-xs font-semibold text-indigo-700 sm:mt-0">
          <Check size={15} />
          Auditable by design
        </div>
      </div>
    </div>
  );
}

function Metric({
  label,
  value,
  change,
  icon,
}: {
  label: string;
  value: string;
  change: string;
  icon: string;
}) {
  const Icon =
    icon === "members"
      ? Search
      : icon === "promoters"
        ? Check
        : icon === "payments"
          ? ArrowDownToLine
          : icon === "total"
            ? RefreshCw
            : Plus;
  return (
    <Card className="relative overflow-hidden">
      <CardContent className="p-5">
        <div className="flex items-start justify-between">
          <p className="text-xs font-semibold text-slate-500">{label}</p>
          <span className="rounded-xl bg-indigo-50 p-2 text-indigo-600">
            <Icon size={16} />
          </span>
        </div>
        <p className="mt-4 font-display text-2xl font-extrabold tracking-tight text-slate-950">
          {value}
        </p>
        <p className="mt-1 text-xs text-slate-400">{change}</p>
      </CardContent>
    </Card>
  );
}

