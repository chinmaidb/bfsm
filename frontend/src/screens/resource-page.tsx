import { useEffect, useMemo, useState } from "react";
import { Plus, Search } from "lucide-react";
import { api, hasPermission } from "../lib/api";
import { Button } from "../components/ui/button";
import { Card } from "../components/ui/card";
import { Input } from "../components/ui/input";
import { optimisticCreate, optimisticRemove, optimisticUpdate } from "../lib/optimistic";
import { type Row, PageHeading, Notice, Loading, DataTable, ModalForm, uploadKYCDocument, KycDocumentsModal, resourceConfig } from "./shared";

export function ResourcePage({ kind }: { kind: keyof typeof resourceConfig }) {
  const config = resourceConfig[kind];
  const [rows, setRows] = useState<Row[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [form, setForm] = useState<Row | null>(null);
  const [saving, setSaving] = useState(false);
  const [query, setQuery] = useState("");
  const [promoters, setPromoters] = useState<Row[]>([]);
  const [promoterAccounts, setPromoterAccounts] = useState<Row[]>([]);
  const [kycMember, setKycMember] = useState<Row | null>(null);
  const canCreate = hasPermission(`${kind}.create`);
  const canUpdate = hasPermission(`${kind}.update`);
  const canDelete = hasPermission(`${kind}.delete`);
  const load = async () => {
    setLoading(true);
    setError("");
    try {
      setRows(await api<Row[]>(config.endpoint));
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not load records");
    } finally {
      setLoading(false);
    }
  };
  useEffect(() => {
    void load();
    if (kind === "members")
      void api<Row[]>("/promoters?limit=200")
        .then(setPromoters)
        .catch(() => undefined);
    if (kind === "promoters")
      void api<Row[]>("/portal-accounts/promoter")
        .then(setPromoterAccounts)
        .catch(() => setPromoterAccounts([])); // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [kind]);
  const fields = config.fields.map((field) =>
    kind === "promoters" && field.name === "userId"
      ? {
          ...field,
          options: promoterAccounts
            .filter(
              (account) =>
                (!account.linkedProfileId && account.active) ||
                String(account.linkedProfileId) === String(form?.id || ""),
            )
            .map((account) => ({
              value: String(account.id),
              label: `${String(account.username)}${account.active ? "" : " · inactive"}`,
            })),
        }
      : kind === "members" && field.name === "promoterId"
        ? {
            ...field,
            options: promoters.map((p) => ({
              value: String(p.id),
              label: String(p.name),
            })),
          }
        : field,
  );
  const visible = useMemo(
    () =>
      rows.filter((row) =>
        JSON.stringify(row).toLowerCase().includes(query.toLowerCase()),
      ),
    [rows, query],
  );
  async function submit(values: Row) {
    setSaving(true);
    setError("");
    const kycDocuments = Array.isArray(values.kycDocuments)
      ? (values.kycDocuments as { file: File; kycType: string }[])
      : [];
    delete values.kycDocuments;
    values.active = form?.id ? Boolean(form.active) : true;
    const pending = form?.id
      ? optimisticUpdate(setRows, rows, String(form.id), values, () =>
          api<Row>(`/${kind}/${form.id}`, {
            method: "PUT",
            body: JSON.stringify(values),
          }),
        )
      : optimisticCreate(setRows, values, () =>
          api<Row>(`/${kind}`, {
            method: "POST",
            body: JSON.stringify(values),
          }),
        );
    try {
      const saved = await pending;
      if (kind === "members" && kycDocuments.length) {
        setForm(saved);
        for (const doc of kycDocuments) {
          const title =
            doc.kycType === "aadhaar"
              ? "Aadhaar"
              : doc.kycType === "pan"
                ? "PAN"
                : "Voter ID";
          await uploadKYCDocument(
            String(saved.id),
            doc.file,
            title,
            doc.kycType,
          );
        }
      }
      setForm(null);
    } catch (err) {
      setError(
        err instanceof Error ? err.message : "Could not save the record",
      );
      throw err;
    } finally {
      setSaving(false);
    }
  }
  async function deactivate(row: Row) {
    if (!window.confirm(`Deactivate ${String(row.name || "this record")}?`))
      return;
    setError("");
    try {
      await optimisticRemove(setRows, rows, String(row.id), () =>
        api(`/${kind}/${row.id}`, { method: "DELETE" }),
      );
    } catch (err) {
      setError(
        err instanceof Error ? err.message : "Could not deactivate record",
      );
    }
  }
  return (
    <div className="page-enter">
      <PageHeading
        eyebrow="Administration · Master data"
        title={config.title}
        description={`Manage ${config.title.toLowerCase()} and keep scheme records organized.`}
        action={
          canCreate && (
            <Button onClick={() => setForm({})}>
              <Plus size={16} />
              Add{" "}
              {kind === "schemes"
                ? "scheme"
                : kind === "members"
                  ? "member"
                  : "promoter"}
            </Button>
          )
        }
      />
      <Card>
        <div className="flex flex-col gap-3 border-b border-slate-100 px-5 py-4 sm:flex-row sm:items-center sm:justify-between">
          <div className="relative w-full sm:max-w-xs">
            <Search
              className="absolute left-3 top-1/2 -translate-y-1/2 text-slate-400"
              size={15}
            />
            <Input
              aria-label="Search records"
              className="pl-9"
              placeholder={`Search ${config.title.toLowerCase()}`}
              value={query}
              onChange={(e) => setQuery(e.target.value)}
            />
          </div>
          <span className="text-xs text-slate-400">
            {visible.length} records
          </span>
        </div>
        <Notice error={error} onRetry={() => void load()} />
        {loading ? (
          <Loading />
        ) : (
          <DataTable
            rows={visible}
            columns={config.columns}
            actions={
              canUpdate || canDelete || kind === "members"
                ? (row) => (
                    <div className="flex justify-end gap-1">
                      {kind === "members" && (
                        <Button
                          variant="ghost"
                          size="sm"
                          onClick={() => setKycMember(row)}
                        >
                          KYC files
                        </Button>
                      )}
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
          />
        )}
      </Card>
      {form && (
        <ModalForm
          title={
            form.id ? `Edit ${kind.slice(0, -1)}` : `Add ${kind.slice(0, -1)}`
          }
          fields={fields}
          initial={form}
          onClose={() => setForm(null)}
          onSubmit={submit}
          busy={saving}
        />
      )}
      {kycMember && (
        <KycDocumentsModal
          member={kycMember}
          onClose={() => setKycMember(null)}
        />
      )}
    </div>
  );
}

