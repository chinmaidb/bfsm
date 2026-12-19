import { useEffect, useState, type SyntheticEvent } from "react";
import { RefreshCw } from "lucide-react";
import { api, hasPermission } from "../lib/api";
import { Button } from "../components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "../components/ui/card";
import { Input } from "../components/ui/input";
import { Select } from "../components/ui/select";
import { optimisticCreate, optimisticUpdate } from "../lib/optimistic";
import { type Row, today, money, PageHeading, Notice, Loading, DataTable } from "./shared";

export function EnrollmentPage({ accountType }: { accountType: string }) {
  const [rows, setRows] = useState<Row[]>([]);
  const [members, setMembers] = useState<Row[]>([]);
  const [schemes, setSchemes] = useState<Row[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const companyAccount = accountType === "company";
  const canCreate =
    hasPermission("enrollments.create") &&
    (accountType === "promoter" ||
      (hasPermission("members.read") && hasPermission("schemes.read")));
  const canUpdate = hasPermission("enrollments.update");
  async function load() {
    setLoading(true);
    setError("");
    try {
      const [e, m, s] = await Promise.all([
        api<Row[]>(
          companyAccount
            ? "/enrollments"
            : accountType === "member"
              ? "/member/enrollments"
              : "/enrollments/mine",
        ),
        companyAccount
          ? hasPermission("members.read")
            ? api<Row[]>("/members?limit=200")
            : Promise.resolve([] as Row[])
          : accountType === "promoter"
            ? api<Row[]>("/members/mine")
            : Promise.resolve([] as Row[]),
        companyAccount && hasPermission("schemes.read")
          ? api<Row[]>("/schemes?limit=200")
          : api<Row[]>("/catalog/schemes"),
      ]);
      setRows(e);
      setMembers(m);
      setSchemes(s);
    } catch (err) {
      setError(
        err instanceof Error ? err.message : "Could not load enrollments",
      );
    } finally {
      setLoading(false);
    }
  }
  useEffect(() => {
    void load();
  }, [accountType]);
  async function create(event: SyntheticEvent<HTMLFormElement>) {
    event.preventDefault();
    setBusy(true);
    setError("");
    const element = event.currentTarget;
    const form = new FormData(element);
    const member = members.find((item) => item.id === form.get("memberId"));
    const scheme = schemes.find((item) => item.id === form.get("schemeId"));
    const payload = {
      memberId: String(form.get("memberId")),
      schemeId: String(form.get("schemeId")),
      startMonth: String(form.get("startMonth")),
      endsOn: String(form.get("endsOn")),
    };
    const path =
      accountType === "promoter" ? "/promoter/enrollments" : "/enrollments";
    try {
      await optimisticCreate(
        setRows,
        {
          ...payload,
          status: "active",
          paymentFrequency: "monthly",
          memberName: member?.name,
          schemeName: scheme?.name,
          contributionMinor: scheme?.contributionMinor,
          currency: scheme?.currency,
          nextDueOn: payload.startMonth + "-01",
        },
        async () => {
          const saved = await api<Row>(path, {
            method: "POST",
            body: JSON.stringify(payload),
          });
          return {
            ...saved,
            memberName: member?.name,
            schemeName: scheme?.name,
            contributionMinor: scheme?.contributionMinor,
            currency: scheme?.currency,
          };
        },
      );
      element.reset();
    } catch (err) {
      setError(
        err instanceof Error ? err.message : "Could not create enrollment",
      );
    } finally {
      setBusy(false);
    }
  }
  async function updateFrequency(row: Row, frequency: string) {
    setError("");
    try {
      await optimisticUpdate(
        setRows,
        rows,
        String(row.id),
        { paymentFrequency: frequency },
        async () => ({
          ...row,
          ...(await api<Row>(`/member/enrollments/${row.id}/frequency`, {
            method: "PUT",
            body: JSON.stringify({ frequency }),
          })),
        }),
      );
    } catch (err) {
      setError(
        err instanceof Error
          ? err.message
          : "Could not update payment frequency",
      );
    }
  }
  async function update(row: Row, status: string) {
    setError("");
    try {
      await optimisticUpdate(
        setRows,
        rows,
        String(row.id),
        { status },
        async () => ({
          ...row,
          ...(await api<Row>(`/enrollments/${row.id}/status`, {
            method: "PATCH",
            body: JSON.stringify({ status }),
          })),
        }),
      );
    } catch (err) {
      setError(
        err instanceof Error ? err.message : "Could not update enrollment",
      );
    }
  }
  return (
    <div className="page-enter">
      <PageHeading
        eyebrow="Participation"
        title={
          accountType === "member"
            ? "My assigned schemes"
            : "Scheme assignments"
        }
        description={
          accountType === "member"
            ? "Review your assigned scheme and choose how often you plan to pay."
            : "Assign customers to schemes and set the active period; customers choose their payment frequency."
        }
      />
      {canCreate && (
        <Card className="mb-5">
          <CardHeader>
            <div>
              <CardTitle>Assign a customer to a scheme</CardTitle>
              <p className="mt-1 text-xs text-slate-400">
                Set the scheme start and end dates. The customer can choose
                their payment frequency after assignment.
              </p>
            </div>
          </CardHeader>
          <CardContent>
            <form
              onSubmit={create}
              className="grid gap-3 sm:grid-cols-2 xl:grid-cols-5"
            >
              <label className="text-xs font-semibold text-slate-600">
                Customer
                <Select className="mt-1.5" name="memberId" required>
                  <option value="">Choose customer</option>
                  {members.map((m) => (
                    <option key={String(m.id)} value={String(m.id)}>
                      {String(m.name)} · #{String(m.memberNumber)}
                    </option>
                  ))}
                </Select>
              </label>
              <label className="text-xs font-semibold text-slate-600">
                Scheme
                <Select className="mt-1.5" name="schemeId" required>
                  <option value="">Choose scheme</option>
                  {schemes.map((s) => (
                    <option key={String(s.id)} value={String(s.id)}>
                      {String(s.name)} · {money(s.contributionMinor)}
                    </option>
                  ))}
                </Select>
              </label>
              <label className="text-xs font-semibold text-slate-600">
                Start month
                <Input
                  className="mt-1.5"
                  name="startMonth"
                  type="month"
                  defaultValue={today.slice(0, 7)}
                  required
                />
              </label>
              <label className="text-xs font-semibold text-slate-600">
                Active until
                <Input className="mt-1.5" name="endsOn" type="date" required />
              </label>
              <div className="flex items-end">
                <Button disabled={busy}>
                  {busy ? "Saving…" : "Assign scheme"}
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
              {accountType === "member"
                ? "My schemes"
                : "Customer scheme schedule"}
            </CardTitle>
            <p className="mt-1 text-xs text-slate-400">
              {rows.length} assigned schemes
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
                    "schemeName",
                    "startMonth",
                    "endsOn",
                    "paymentFrequency",
                    "nextDueOn",
                    "status",
                    "contributionMinor",
                  ]
                : [
                    "memberName",
                    "schemeName",
                    "startMonth",
                    "endsOn",
                    "paymentFrequency",
                    "nextDueOn",
                    "paymentsCollected",
                    "status",
                    "contributionMinor",
                  ]
            }
            actions={
              accountType === "member"
                ? (row) => (
                    <Select
                      aria-label="Choose payment frequency"
                      className="h-8 w-32"
                      value={String(row.paymentFrequency || "monthly")}
                      onChange={(e) =>
                        void updateFrequency(row, e.target.value)
                      }
                    >
                      <option value="weekly">Weekly</option>
                      <option value="biweekly">Every 2 weeks</option>
                      <option value="monthly">Monthly</option>
                      <option value="quarterly">Quarterly</option>
                    </Select>
                  )
                : canUpdate
                  ? (row) => (
                      <Select
                        aria-label="Change enrollment status"
                        className="h-8 w-32"
                        value={String(row.status)}
                        onChange={(e) => void update(row, e.target.value)}
                      >
                        <option value="active">Active</option>
                        <option value="paused">Paused</option>
                        <option value="completed">Completed</option>
                        <option value="cancelled">Cancelled</option>
                      </Select>
                    )
                  : undefined
            }
            empty="No enrollments yet"
          />
        )}
      </Card>
    </div>
  );
}

