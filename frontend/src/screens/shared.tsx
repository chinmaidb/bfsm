import { useEffect, useId, useState, type ReactNode, type SubmitEvent, type SyntheticEvent } from "react";
import { ArrowDownToLine, CircleAlert, FileText, LoaderCircle, Plus, Upload, X } from "lucide-react";
import { api, apiBlob } from "../lib/api";
import { Badge } from "../components/ui/badge";
import { Button } from "../components/ui/button";
import { Input } from "../components/ui/input";
import { Select } from "../components/ui/select";
import { Modal } from "../components/ui/modal";

export type Row = Record<string, unknown>;
export type Field = {
  name: string;
  label: string;
  type?: string;
  required?: boolean;
  options?: { value: string; label: string }[];
  hint?: string;
};

export const todayDt = new Date();
export const today = todayDt.toISOString().slice(0, 10);
export const monthStart = `${today.slice(0, 7)}-01`;

export type Greeting = "Good morning" | "Good afternoon" | "Good evening";

export function getGreeting(date: Date = new Date()): Greeting {
  const hour = date.getHours();

  if (hour < 12) {
    return "Good morning";
  }
  if (hour < 17) {
    return "Good afternoon";
  }
  return "Good evening";
}

export function money(value: unknown, currency = "INR") {
  const minor = Number(value || 0);
  return new Intl.NumberFormat("en-IN", {
    style: "currency",
    currency,
    maximumFractionDigits: 2,
  }).format(minor / 100);
}
export function dateText(value: unknown) {
  if (!value) return "—";
  const date = new Date(String(value));
  return Number.isNaN(date.valueOf())
    ? String(value)
    : new Intl.DateTimeFormat("en-IN", { dateStyle: "medium" }).format(date);
}
export function dateTimeText(value: unknown) {
  if (!value) return "—";
  const date = new Date(String(value));
  return Number.isNaN(date.valueOf())
    ? String(value)
    : new Intl.DateTimeFormat("en-IN", {
        dateStyle: "medium",
        timeStyle: "short",
      }).format(date);
}
export function titleize(key: string) {
  return key.replace(/([A-Z])/g, " $1").replace(/^./, (c) => c.toUpperCase());
}
export function display(value: unknown, key = ""): ReactNode {
  if (value === null || value === undefined || value === "")
    return <span className="text-slate-400">—</span>;
  if (
    key.toLowerCase().includes("minor") ||
    key === "amountMinor" ||
    key === "totalMinor"
  )
    return money(value);
  if (
    key.toLowerCase().endsWith("at") ||
    key === "period" ||
    key === "startMonth" ||
    key === "drawMonth"
  )
    return dateText(value);
  if (typeof value === "boolean")
    return (
      <Badge
        className={
          value
            ? "bg-emerald-50 text-emerald-700"
            : "bg-slate-100 text-slate-500"
        }
      >
        {value ? "Active" : "Inactive"}
      </Badge>
    );
  if (typeof value === "object")
    return (
      <span className="font-mono text-xs text-slate-500">
        {JSON.stringify(value)}
      </span>
    );
  if (key.toLowerCase().includes("id") && String(value).length > 22)
    return <span title={String(value)}>{String(value).slice(0, 8)}…</span>;
  return String(value);
}

export function useLoad<T>(path: string | null, deps: unknown[] = []) {
  const [data, setData] = useState<T | null>(null);
  const [loading, setLoading] = useState(Boolean(path));
  const [error, setError] = useState("");
  const refresh = async () => {
    if (!path) return;
    setLoading(true);
    setError("");
    try {
      setData(await api<T>(path));
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not load this data");
    } finally {
      setLoading(false);
    }
  };
  useEffect(() => {
    void refresh(); // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [path, ...deps]);
  return { data, loading, error, refresh, setData };
}

export function PageHeading({
  eyebrow,
  title,
  description,
  action,
}: {
  eyebrow?: string;
  title: string;
  description?: string;
  action?: ReactNode;
}) {
  return (
    <div className="mb-6 flex flex-col gap-4 sm:flex-row sm:items-end sm:justify-between">
      <div>
        {eyebrow && (
          <p className="mb-2 text-[10px] font-bold uppercase tracking-[.2em] text-indigo-600">
            {eyebrow}
          </p>
        )}
        <h1 className="font-display text-2xl font-extrabold tracking-tight text-slate-950 sm:text-[30px]">
          {title}
        </h1>
        {description && (
          <p className="mt-1.5 text-sm text-slate-500">{description}</p>
        )}
      </div>
      {action}
    </div>
  );
}

export function Notice({ error, onRetry }: { error: string; onRetry?: () => void }) {
  if (!error) return null;
  return (
    <div className="mb-4 flex items-center justify-between gap-3 rounded-xl border border-rose-200 bg-rose-50 px-4 py-3 text-sm text-rose-700">
      <span className="flex items-center gap-2">
        <CircleAlert size={16} />
        {error}
      </span>
      {onRetry && (
        <Button variant="ghost" size="sm" onClick={onRetry}>
          Retry
        </Button>
      )}
    </div>
  );
}
export function Loading() {
  return (
    <div className="flex min-h-40 items-center justify-center text-sm text-slate-400">
      <LoaderCircle size={18} className="mr-2 animate-spin" />
      Loading records
    </div>
  );
}

export function DataTable({
  rows,
  empty = "No records yet",
  columns,
  actions,
}: {
  rows: Row[];
  empty?: string;
  columns?: string[];
  actions?: (row: Row) => ReactNode;
}) {
  const keys =
    columns ||
    (rows[0]
      ? Object.keys(rows[0])
          .filter(
            (k) =>
              ![
                "userId",
                "kycLast4",
                "updatedAt",
                "createdAt",
                "_optimistic",
              ].includes(k),
          )
          .slice(0, 6)
      : []);
  return (
    <div className="overflow-x-auto">
      <table className="w-full min-w-170 text-left text-sm">
        <thead>
          <tr className="border-b border-slate-100 text-[10px] font-bold uppercase tracking-[.12em] text-slate-400">
            {keys.map((key) => (
              <th className="px-5 py-3" key={key}>
                {titleize(key)}
              </th>
            ))}
            {actions && <th className="px-5 py-3 text-right">Actions</th>}
          </tr>
        </thead>
        <tbody className="divide-y divide-slate-100">
          {rows.map((row, i) => (
            <tr
              key={String(row.id || i)}
              aria-busy={row._optimistic === true}
              className={`transition hover:bg-slate-50/80 ${row._optimistic === true ? "opacity-65" : ""}`}
            >
              {keys.map((key, index) => (
                <td key={key} className="max-w-64 px-5 py-3.5 text-slate-700">
                  {display(row[key], key)}
                  {row._optimistic === true && index === 0 && (
                    <Badge className="ml-2 bg-indigo-50 text-indigo-700">
                      Saving…
                    </Badge>
                  )}
                </td>
              ))}
              {actions && (
                <td className="px-5 py-3 text-right">
                  {row._optimistic === true ? (
                    <span className="text-xs text-slate-400">Saving…</span>
                  ) : (
                    actions(row)
                  )}
                </td>
              )}
            </tr>
          ))}
        </tbody>
      </table>
      {rows.length === 0 && (
        <div className="px-5 py-14 text-center text-sm text-slate-400">
          {empty}
        </div>
      )}
    </div>
  );
}

export function KycFilePicker({ name, accept }: { name: string; accept: string }) {
  const inputId = useId();
  const [file, setFile] = useState<File | null>(null);
  const size = file
    ? file.size < 1024 * 1024
      ? `${(file.size / 1024).toFixed(0)} KB`
      : `${(file.size / 1048576).toFixed(2)} MB`
    : "";
  return (
    <div className="rounded-xl border border-dashed border-slate-300 bg-slate-50/70 p-3 transition-colors hover:border-indigo-300 hover:bg-indigo-50/30 focus-within:border-indigo-400 focus-within:ring-4 focus-within:ring-indigo-50">
      <label
        htmlFor={inputId}
        className="flex cursor-pointer items-center gap-3 rounded-lg p-2 outline-none"
      >
        <input
          id={inputId}
          name={name}
          type="file"
          accept={accept}
          className="sr-only"
          onChange={(event) => setFile(event.currentTarget.files?.[0] || null)}
        />
        <span className="flex size-10 shrink-0 items-center justify-center rounded-xl border border-slate-200 bg-white text-indigo-600 shadow-sm">
          <Upload size={17} />
        </span>
        <span className="min-w-0 flex-1">
          <span className="block text-sm font-semibold text-slate-800">
            {file ? "Replace selected document" : "Choose a document"}
          </span>
          <span className="mt-0.5 block text-xs text-slate-500">
            PDF or image · up to 100 MB
          </span>
        </span>
        <span className="rounded-lg border border-slate-200 bg-white px-3 py-2 text-xs font-semibold text-slate-700 shadow-sm">
          Browse
        </span>
      </label>
      {file && (
        <div className="mt-2 flex items-center gap-2 border-t border-slate-200/80 px-2 pt-3">
          <FileText size={15} className="shrink-0 text-slate-400" />
          <span className="min-w-0 flex-1 truncate text-xs font-medium text-slate-700">
            {file.name}
          </span>
          <span className="shrink-0 text-[11px] text-slate-400">{size}</span>
        </div>
      )}
    </div>
  );
}

export function KycDocumentRows() {
  const [rows, setRows] = useState([0]);
  return (
    <div className="space-y-3">
      {rows.map((row, index) => (
        <div
          key={row}
          className="grid gap-3 rounded-xl border border-slate-200 bg-slate-50/50 p-3"
        >
          <div className="flex items-center justify-between">
            <p className="text-xs font-bold text-slate-700">
              KYC document {index + 1}
            </p>
            {rows.length > 1 && (
              <button
                type="button"
                className="text-xs font-semibold text-rose-600"
                onClick={() =>
                  setRows((current) => current.filter((key) => key !== row))
                }
              >
                Remove
              </button>
            )}
          </div>
          <Select name="kycDocumentType" required defaultValue="">
            <option value="">Choose document type</option>
            <option value="aadhaar">Aadhaar</option>
            <option value="pan">PAN</option>
            <option value="voter_id">Voter ID</option>
          </Select>
          <KycFilePicker
            name="kycDocumentFile"
            accept="image/*,application/pdf"
          />
        </div>
      ))}
      <Button
        type="button"
        variant="outline"
        size="sm"
        onClick={() =>
          setRows((current) => [...current, Math.max(0, ...current) + 1])
        }
      >
        <Plus size={14} />
        Add another KYC document
      </Button>
    </div>
  );
}

export function ModalForm({
  title,
  fields,
  initial,
  onClose,
  onSubmit,
  busy,
}: {
  title: string;
  fields: Field[];
  initial?: Row;
  onClose: () => void;
  onSubmit: (data: Row) => Promise<void>;
  busy: boolean;
}) {
  const [error, setError] = useState("");
  async function submit(event: SubmitEvent<HTMLFormElement>) {
    event.preventDefault();
    setError("");
    const form = new FormData(event.currentTarget);
    const value: Row = {};
    fields.forEach((field) => {
      if (field.name === "kycDocuments") {
        const types = form.getAll("kycDocumentType").map(String);
        const files = form.getAll("kycDocumentFile");
        value.kycDocuments = files
          .map((file, index) => ({ file, kycType: types[index] }))
          .filter(
            (item): item is { file: File; kycType: string } =>
              item.file instanceof File &&
              item.file.size > 0 &&
              Boolean(item.kycType),
          );
        return;
      }
      const raw = form.get(field.name);
      value[field.name] =
        field.type === "file"
          ? raw
          : field.type === "number"
            ? Number(raw || 0)
            : String(raw || "");
    });
    try {
      await onSubmit(value);
    } catch (err) {
      setError(
        err instanceof Error ? err.message : "Could not save the record",
      );
    }
  }
  return (
    <Modal ariaLabel={title} onClose={onClose} className="sm:max-w-xl">
      <div className="flex shrink-0 items-start justify-between border-b border-slate-100 px-6 py-5">
        <div>
          <p className="text-[10px] font-bold uppercase tracking-[.16em] text-indigo-600">
            Record details
          </p>
          <h2 className="mt-1 font-display text-xl font-bold text-slate-950">
            {title}
          </h2>
        </div>
        <Button
          variant="ghost"
          size="icon"
          aria-label="Close form"
          onClick={onClose}
        >
          <X size={18} />
        </Button>
      </div>
      <form onSubmit={submit} className="flex min-h-0 flex-1 flex-col">
        <div className="min-h-0 flex-1 space-y-4 overflow-y-auto px-6 py-5">
          <Notice error={error} />
          {fields.map((field) =>
            field.name === "kycDocuments" ? (
              <div className="block" key={field.name}>
                <span className="mb-1.5 block text-xs font-semibold text-slate-700">
                  {field.label}
                </span>
                <KycDocumentRows />
              </div>
            ) : (
              <label className="block" key={field.name}>
                <span className="mb-1.5 block text-xs font-semibold text-slate-700">
                  {field.label}
                  {field.required && <span className="text-rose-500"> *</span>}
                </span>
                {field.options ? (
                  <>
                    <Select
                      name={field.name}
                      required={field.required}
                      defaultValue={String(initial?.[field.name] || "")}
                    >
                      <option value="">
                        Choose {field.label.toLowerCase()}
                      </option>
                      {field.options.map((option) => (
                        <option value={option.value} key={option.value}>
                          {option.label}
                        </option>
                      ))}
                    </Select>
                    {field.hint && (
                      <span className="mt-1 block text-[11px] font-normal text-slate-400">
                        {field.hint}
                      </span>
                    )}
                  </>
                ) : field.type === "file" ? (
                  <KycFilePicker
                    name={field.name}
                    accept="image/*,application/pdf"
                  />
                ) : (
                  <Input
                    name={field.name}
                    required={field.required}
                    type={field.type || "text"}
                    min={field.type === "number" ? 0 : undefined}
                    step={
                      field.name.toLowerCase().includes("amount") ||
                      field.name.toLowerCase().includes("contribution")
                        ? 1
                        : undefined
                    }
                    defaultValue={String(initial?.[field.name] ?? "")}
                    placeholder={field.hint || field.label}
                  />
                )}
              </label>
            ),
          )}
        </div>
        <div className="flex shrink-0 justify-end gap-2 border-t border-slate-100 bg-white px-6 py-4">
          <Button type="button" variant="outline" onClick={onClose}>
            Cancel
          </Button>
          <Button disabled={busy}>{busy ? "Saving…" : "Save record"}</Button>
        </div>
      </form>
    </Modal>
  );
}

export async function uploadKYCDocument(
  memberId: string,
  file: File,
  title: string,
  kycType: string,
  onProgress?: (uploadedParts: number, totalParts: number) => void,
) {
  const started = await api<{
    slug: string;
    partSize: number;
    partCount: number;
  }>(`/members/${memberId}/kyc-uploads`, {
    method: "POST",
    body: JSON.stringify({
      title: title || "KYC document",
      kycType,
      fileName: file.name,
      contentType: file.type || "application/octet-stream",
      fileSize: file.size,
    }),
  });
  try {
    for (let partNumber = 1; partNumber <= started.partCount; partNumber++) {
      onProgress?.(partNumber - 1, started.partCount);
      const chunk = file.slice(
        (partNumber - 1) * started.partSize,
        Math.min(partNumber * started.partSize, file.size),
      );
      await api(
        `/members/${memberId}/kyc-uploads/${started.slug}/parts/${partNumber}`,
        {
          method: "PUT",
          headers: { "Content-Type": "application/octet-stream" },
          body: chunk,
        },
      );
      onProgress?.(partNumber, started.partCount);
    }
    await api(`/members/${memberId}/kyc-uploads/${started.slug}/complete`, {
      method: "POST",
    });
  } catch (err) {
    await api(`/members/${memberId}/kyc-uploads/${started.slug}`, {
      method: "DELETE",
    }).catch(() => undefined);
    throw err;
  }
}

export function KycDocumentsModal({
  member,
  onClose,
}: {
  member: Row;
  onClose: () => void;
}) {
  const memberId = String(member.id);
  const { data, loading, error, refresh } = useLoad<Row[]>(
    `/members/${memberId}/kyc-documents`,
  );
  const [busy, setBusy] = useState(false);
  const [uploadProgress, setUploadProgress] = useState("");
  const [message, setMessage] = useState("");
  async function download(slug: string) {
    try {
      const { blob, filename } = await apiBlob(
        `/members/${memberId}/kyc-documents/${slug}/download`,
      );
      const url = URL.createObjectURL(blob);
      const a = document.createElement("a");
      a.href = url;
      a.download = filename || `kyc-${slug}`;
      document.body.appendChild(a);
      a.click();
      a.remove();
      setTimeout(() => URL.revokeObjectURL(url), 10000);
    } catch (err) {
      setMessage(
        err instanceof Error ? err.message : "Could not download document",
      );
    }
  }
  async function upload(event: SyntheticEvent<HTMLFormElement>) {
    event.preventDefault();
    const element = event.currentTarget;
    const form = new FormData(element);
    const file = form.get("file");
    if (!(file instanceof File) || !file.size) return;
    setBusy(true);
    setMessage("");
    try {
      const type = String(form.get("kycType") || "");
      await uploadKYCDocument(
        memberId,
        file,
        String(form.get("title") || ""),
        type,
        (done, total) => setUploadProgress(`Uploading part ${Math.min(done + 1, total)} of ${total}…`),
      );
      element.reset();
      await refresh();
    } catch (err) {
      setMessage(
        err instanceof Error ? err.message : "Could not upload document",
      );
    } finally {
      setBusy(false);
      setUploadProgress("");
    }
  }
  return (
    <Modal ariaLabel="KYC documents" onClose={onClose} className="sm:max-w-2xl">
      <div className="flex items-center justify-between border-b border-slate-100 px-6 py-5">
        <div>
          <p className="text-[10px] font-bold uppercase tracking-[.16em] text-indigo-600">
            Member KYC
          </p>
          <h2 className="mt-1 text-xl font-bold">
            {String(member.name)} documents
          </h2>
        </div>
        <Button
          variant="ghost"
          size="icon"
          onClick={onClose}
          aria-label="Close"
        >
          <X size={18} />
        </Button>
      </div>
      <div className="min-h-0 flex-1 space-y-5 overflow-y-auto p-6">
        <Notice error={error || message} />
        <form
          onSubmit={upload}
          className="grid gap-3 rounded-xl border border-slate-200 p-4 sm:grid-cols-2"
        >
          <label className="text-xs font-semibold text-slate-600">
            Document type
            <Select name="kycType" required defaultValue="">
              <option value="">Choose document type</option>
              <option value="aadhaar">Aadhaar</option>
              <option value="pan">PAN</option>
              <option value="voter_id">Voter ID</option>
            </Select>
          </label>
          <label className="text-xs font-semibold text-slate-600">
            Document title
            <Input
              name="title"
              required
              maxLength={120}
              className="mt-1.5"
              placeholder="Identity proof"
            />
          </label>
          <div className="sm:col-span-2">
            <KycFilePicker name="file" accept="application/pdf,image/*" />
          </div>
          <div className="sm:col-span-2">
            <Button disabled={busy}>
              {busy ? (uploadProgress || "Uploading…") : "Upload KYC document"}
            </Button>
            <p className="mt-2 text-[11px] text-slate-400">
              Files upload in 8 MiB parts; maximum file size is 100 MiB.
            </p>
          </div>
        </form>
        <div>
          <h3 className="mb-3 text-sm font-bold">Uploaded documents</h3>
          {loading ? (
            <Loading />
          ) : !data?.length ? (
            <p className="text-sm text-slate-400">No KYC files uploaded.</p>
          ) : (
            <div className="divide-y divide-slate-100">
              {data.map((doc) => {
                const kycType =
                  typeof doc.kycType === "string" ? doc.kycType : "";
                return (
                  <div
                    key={String(doc.id)}
                    className="flex items-center justify-between gap-3 py-3"
                  >
                    <div className="min-w-0">
                      <p className="truncate text-sm font-semibold">
                        {String(doc.title)}{" "}
                        {kycType && (
                          <Badge className="ml-2 bg-indigo-50 text-indigo-700">
                            {titleize(kycType)}
                          </Badge>
                        )}
                      </p>
                      <p className="mt-1 text-xs text-slate-400">
                        {String(doc.fileName)} ·{" "}
                        {(Number(doc.fileSize) / 1048576).toFixed(2)} MiB ·{" "}
                        {dateText(doc.createdAt)}
                      </p>
                    </div>
                    <Button
                      variant="outline"
                      size="sm"
                      onClick={() => void download(String(doc.slug))}
                    >
                      <ArrowDownToLine size={14} />
                      Download
                    </Button>
                  </div>
                );
              })}
            </div>
          )}
        </div>
      </div>
    </Modal>
  );
}

export const resourceConfig: Record<
  string,
  { title: string; endpoint: string; fields: Field[]; columns: string[] }
> = {
  promoters: {
    title: "Promoters",
    endpoint: "/promoters?limit=200",
    columns: ["name", "phone", "email", "username", "createdAt", "active"],
    fields: [
      { name: "name", label: "Full name", required: true },
      { name: "phone", label: "Phone number", required: true, type: "tel" },
      {
        name: "email",
        label: "Email used to sign in",
        required: true,
        type: "email",
      },
      { name: "address", label: "Address" },
      {
        name: "userId",
        label: "Link existing promoter account",
        hint: "Choose an available login, or leave blank to create one below.",
      },
      { name: "username", label: "New login username" },
      {
        name: "password",
        label: "Initial password / reset password",
        type: "password",
        hint: "Promoters sign in with their email and this password.",
      },
    ],
  },
  members: {
    title: "Members",
    endpoint: "/members?limit=200",
    columns: [
      "memberNumber",
      "name",
      "phone",
      "promoterId",
      "username",
      "createdAt",
      "kycType",
      "active",
    ],
    fields: [
      { name: "promoterId", label: "Assigned promoter", required: true },
      { name: "name", label: "Full name", required: true },
      { name: "phone", label: "Phone number", required: true, type: "tel" },
      {
        name: "email",
        label: "Email used to sign in",
        required: true,
        type: "email",
      },
      { name: "address", label: "Address" },
      {
        name: "kycLast4",
        label: "Last four digits only",
        hint: "Never enter a full document number",
      },
      { name: "username", label: "Login account identifier", required: true },
      {
        name: "password",
        label: "Initial password / reset password",
        type: "password",
        hint: "Members sign in with their email. At least 12 characters; leave blank when editing to keep the current password.",
      },
      { name: "kycDocuments", label: "KYC documents" },
    ],
  },
  schemes: {
    title: "Schemes",
    endpoint: "/schemes?limit=200",
    columns: [
      "name",
      "contributionMinor",
      "durationMonths",
      "currency",
      "active",
    ],
    fields: [
      { name: "name", label: "Scheme name", required: true },
      { name: "description", label: "Description" },
      {
        name: "contributionMinor",
        label: "Monthly contribution (paise)",
        required: true,
        type: "number",
      },
      {
        name: "durationMonths",
        label: "Duration (months)",
        required: true,
        type: "number",
      },
      { name: "currency", label: "Currency", hint: "INR" },
    ],
  },
};

