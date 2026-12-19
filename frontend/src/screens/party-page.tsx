import { useEffect, useState, type SubmitEvent } from "react";
import { Plus, X } from "lucide-react";
import { api, hasPermission } from "../lib/api";
import { Badge } from "../components/ui/badge";
import { Button } from "../components/ui/button";
import { Card, CardHeader, CardTitle } from "../components/ui/card";
import { Input } from "../components/ui/input";
import { Select } from "../components/ui/select";
import { Modal } from "../components/ui/modal";
import { optimisticCreate, optimisticRemove, optimisticUpdate } from "../lib/optimistic";
import { type Row, PageHeading, Notice, Loading, DataTable } from "./shared";

export function PartyPage({
  partyType,
}: {
  partyType: "customer" | "supplier";
}) {
  const [rows, setRows] = useState<Row[]>([]);
  const [members, setMembers] = useState<Row[]>([]);
  const [form, setForm] = useState<Row | null>(null);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");
  const canCreate = hasPermission("parties.create"),
    canUpdate = hasPermission("parties.update"),
    canDelete = hasPermission("parties.delete");
  async function load() {
    setLoading(true);
    setError("");
    try {
      const [p, m] = await Promise.all([
        api<Row[]>(`/parties?type=${partyType}`),
        partyType === "customer" && hasPermission("members.read")
          ? api<Row[]>("/members?limit=200")
          : Promise.resolve([] as Row[]),
      ]);
      setRows(p);
      setMembers(m);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not load parties");
    } finally {
      setLoading(false);
    }
  }
  useEffect(() => {
    void load();
  }, [partyType]);
  async function submit(event: SubmitEvent<HTMLFormElement>) {
    event.preventDefault();
    setSaving(true);
    setError("");
    const f = new FormData(event.currentTarget);
    const values: Row = {
      partyType,
      name: f.get("name"),
      phone: f.get("phone"),
      email: f.get("email"),
      address: f.get("address"),
      memberId: f.get("memberId") || "",
      active: form?.id ? Boolean(form.active) : true,
    };
    const pending = form?.id
      ? optimisticUpdate(setRows, rows, String(form.id), values, () =>
          api<Row>(`/parties/${form.id}`, {
            method: "PUT",
            body: JSON.stringify(values),
          }),
        )
      : optimisticCreate(setRows, values, () =>
          api<Row>("/parties", {
            method: "POST",
            body: JSON.stringify(values),
          }),
        );
    setForm(null);
    try {
      await pending;
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not save party");
    } finally {
      setSaving(false);
    }
  }
  async function deactivate(row: Row) {
    if (!window.confirm(`Deactivate ${String(row.name)}?`)) return;
    setError("");
    try {
      await optimisticRemove(setRows, rows, String(row.id), () =>
        api(`/parties/${row.id}`, { method: "DELETE" }),
      );
    } catch (err) {
      setError(
        err instanceof Error ? err.message : "Could not deactivate party",
      );
    }
  }
  const label = partyType === "customer" ? "Customer" : "Supplier";
  return (
    <div className="page-enter">
      <PageHeading
        eyebrow="Cash ledger · master data"
        title={`${label}s`}
        description={`Manage the ${partyType} accounts used by receipts and ${partyType === "supplier" ? "outgoing payments" : "collections"}.`}
        action={
          canCreate && (
            <Button onClick={() => setForm({})}>
              <Plus size={16} />
              Add {label.toLowerCase()}
            </Button>
          )
        }
      />
      <Card>
        <CardHeader>
          <div>
            <CardTitle>{label} directory</CardTitle>
            <p className="mt-1 text-xs text-slate-400">
              Linked member customers remain separate from scheme contribution
              entries.
            </p>
          </div>
          <Badge className="bg-indigo-50 text-indigo-700">
            {rows.length} accounts
          </Badge>
        </CardHeader>
        <Notice error={error} onRetry={() => void load()} />
        {loading ? (
          <Loading />
        ) : (
          <DataTable
            rows={rows}
            columns={
              partyType === "customer"
                ? ["name", "phone", "email", "memberId", "active"]
                : ["name", "phone", "email", "address", "active"]
            }
            actions={
              canUpdate || canDelete
                ? (row) => (
                    <div className="flex justify-end gap-1">
                      {canUpdate && (
                        <Button
                          variant="ghost"
                          size="sm"
                          onClick={() => setForm(row)}
                        >
                          Edit
                        </Button>
                      )}
                      {canDelete && (
                        <Button
                          variant="ghost"
                          size="sm"
                          className="text-rose-600"
                          onClick={() => void deactivate(row)}
                        >
                          Deactivate
                        </Button>
                      )}
                    </div>
                  )
                : undefined
            }
            empty={`No ${partyType} accounts yet`}
          />
        )}
      </Card>
      {form && (
        <Modal
          ariaLabel={`${form.id ? "Edit" : "Add"} ${label}`}
          onClose={() => setForm(null)}
          className="sm:max-w-xl"
        >
          <div className="flex shrink-0 items-center justify-between border-b border-slate-100 px-6 py-5">
            <div>
              <p className="text-[10px] font-bold uppercase tracking-[.16em] text-indigo-600">
                Cash ledger
              </p>
              <h2 className="mt-1 text-xl font-bold">
                {form.id ? "Edit" : "Add"} {label.toLowerCase()}
              </h2>
            </div>
            <Button
              variant="ghost"
              size="icon"
              onClick={() => setForm(null)}
              aria-label="Close"
            >
              <X size={18} />
            </Button>
          </div>
          <form onSubmit={submit} className="flex min-h-0 flex-1 flex-col">
            <div className="min-h-0 flex-1 space-y-4 overflow-y-auto px-6 py-5">
              <Notice error={error} />
              <label className="block text-xs font-semibold text-slate-600">
                Name
                <Input
                  name="name"
                  required
                  defaultValue={String(form.name || "")}
                  className="mt-1.5"
                />
              </label>
              <label className="block text-xs font-semibold text-slate-600">
                Phone
                <Input
                  name="phone"
                  type="tel"
                  defaultValue={String(form.phone || "")}
                  className="mt-1.5"
                />
              </label>
              <label className="block text-xs font-semibold text-slate-600">
                Email
                <Input
                  name="email"
                  type="email"
                  defaultValue={String(form.email || "")}
                  className="mt-1.5"
                />
              </label>
              <label className="block text-xs font-semibold text-slate-600">
                Address
                <Input
                  name="address"
                  defaultValue={String(form.address || "")}
                  className="mt-1.5"
                />
              </label>
              {partyType === "customer" && (
                <label className="block text-xs font-semibold text-slate-600">
                  Link to a scheme member (optional)
                  <Select
                    name="memberId"
                    defaultValue={String(form.memberId || "")}
                    className="mt-1.5"
                  >
                    <option value="">Independent customer</option>
                    {members.map((member) => (
                      <option key={String(member.id)} value={String(member.id)}>
                        {String(member.name)} · #{String(member.memberNumber)}
                      </option>
                    ))}
                  </Select>
                </label>
              )}
            </div>
            <div className="flex shrink-0 justify-end gap-2 border-t border-slate-100 bg-white px-6 py-4">
              <Button
                type="button"
                variant="outline"
                onClick={() => setForm(null)}
              >
                Cancel
              </Button>
              <Button disabled={saving}>
                {saving ? "Saving…" : "Save party"}
              </Button>
            </div>
          </form>
        </Modal>
      )}
    </div>
  );
}

