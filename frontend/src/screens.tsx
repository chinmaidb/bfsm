import {
  useEffect,
  useId,
  useMemo,
  useState,
  type FormEvent,
  type ReactNode,
  type SubmitEvent,
} from "react";
import {
  ArrowDownToLine,
  Check,
  CircleAlert,
  Database,
  FileText,
  LoaderCircle,
  Plus,
  RefreshCw,
  Search,
  Trash2,
  Upload,
  X,
} from "lucide-react";
import { api, hasPermission } from "./lib/api";
import { Badge } from "./components/ui/badge";
import { Button } from "./components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "./components/ui/card";
import { Input } from "./components/ui/input";
import { Select } from "./components/ui/select";
import { Modal } from "./components/ui/modal";
import {
  optimisticCreate,
  optimisticRemove,
  optimisticUpdate,
} from "./lib/optimistic";

export type Row = Record<string, unknown>;
type Field = {
  name: string;
  label: string;
  type?: string;
  required?: boolean;
  options?: { value: string; label: string }[];
  hint?: string;
};

const todayDt = new Date();
const today = todayDt.toISOString().slice(0, 10);
const monthStart = `${today.slice(0, 7)}-01`;

type Greeting = "Good morning" | "Good afternoon" | "Good evening";

function getGreeting(date: Date = new Date()): Greeting {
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
function dateText(value: unknown) {
  if (!value) return "—";
  const date = new Date(String(value));
  return Number.isNaN(date.valueOf())
    ? String(value)
    : new Intl.DateTimeFormat("en-IN", { dateStyle: "medium" }).format(date);
}
function dateTimeText(value: unknown) {
  if (!value) return "—";
  const date = new Date(String(value));
  return Number.isNaN(date.valueOf())
    ? String(value)
    : new Intl.DateTimeFormat("en-IN", {
        dateStyle: "medium",
        timeStyle: "short",
      }).format(date);
}
function titleize(key: string) {
  return key.replace(/([A-Z])/g, " $1").replace(/^./, (c) => c.toUpperCase());
}
function display(value: unknown, key = ""): ReactNode {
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

function useLoad<T>(path: string | null, deps: unknown[] = []) {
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

function Notice({ error, onRetry }: { error: string; onRetry?: () => void }) {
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
function Loading() {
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

function KycFilePicker({ name, accept }: { name: string; accept: string }) {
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

function KycDocumentRows() {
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

function ModalForm({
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

async function uploadKYCDocument(
  memberId: string,
  file: File,
  title: string,
  kycType: string,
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
  const parts: { partNumber: number; etag: string }[] = [];
  for (let partNumber = 1; partNumber <= started.partCount; partNumber++) {
    const { url } = await api<{ url: string }>(
      `/members/${memberId}/kyc-uploads/${started.slug}/parts/url?partNumber=${partNumber}`,
      { method: "POST" },
    );
    const chunk = file.slice(
      (partNumber - 1) * started.partSize,
      Math.min(partNumber * started.partSize, file.size),
    );
    const uploaded = await fetch(url, { method: "PUT", body: chunk });
    if (!uploaded.ok)
      throw new Error(`Could not upload KYC file part ${partNumber}`);
    const etag = uploaded.headers.get("ETag");
    if (!etag)
      throw new Error(
        "S3 must expose the ETag response header in its CORS settings",
      );
    parts.push({ partNumber, etag });
  }
  await api(`/members/${memberId}/kyc-uploads/${started.slug}/complete`, {
    method: "POST",
    body: JSON.stringify({ parts }),
  });
}

function KycDocumentsModal({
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
  const [message, setMessage] = useState("");
  async function download(slug: string) {
    try {
      const result = await api<{ url: string }>(
        `/members/${memberId}/kyc-documents/${slug}/download`,
      );
      window.open(result.url, "_blank", "noopener,noreferrer");
    } catch (err) {
      setMessage(
        err instanceof Error ? err.message : "Could not download document",
      );
    }
  }
  async function upload(event: FormEvent<HTMLFormElement>) {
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
      );
      element.reset();
      await refresh();
    } catch (err) {
      setMessage(
        err instanceof Error ? err.message : "Could not upload document",
      );
    } finally {
      setBusy(false);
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
              {busy ? "Uploading…" : "Upload KYC document"}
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

const resourceConfig: Record<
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
  async function submit(event: FormEvent<HTMLFormElement>) {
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

export function PromoterCustomersPage() {
  const { data, error, loading, refresh, setData } =
    useLoad<Row[]>("/members/mine");
  const [open, setOpen] = useState(false);
  const [saving, setSaving] = useState(false);
  const [formError, setFormError] = useState("");
  const [kycMember, setKycMember] = useState<Row | null>(null);
  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setSaving(true);
    setFormError("");
    const form = new FormData(event.currentTarget);
    const payload = {
      name: String(form.get("name")),
      phone: String(form.get("phone")),
      email: String(form.get("email") || ""),
      address: String(form.get("address") || ""),
      username: String(form.get("username")),
      password: String(form.get("password")),
    };
    try {
      const created = await api<Row>("/members/mine", {
        method: "POST",
        body: JSON.stringify(payload),
      });
      setData((rows) => [created, ...(rows || [])]);
      setOpen(false);
    } catch (err) {
      setFormError(
        err instanceof Error ? err.message : "Could not create customer",
      );
    } finally {
      setSaving(false);
    }
  }
  return (
    <div className="page-enter">
      <PageHeading
        eyebrow="Your customers"
        title="Customer directory"
        description="Create customer access and manage customers assigned to your promoter account."
        action={
          <Button
            onClick={() => {
              setFormError("");
              setOpen(true);
            }}
          >
            <Plus size={15} />
            Add customer
          </Button>
        }
      />
      <PromoterCollectionSchedule />
      <Card>
        <CardHeader>
          <div>
            <CardTitle>My customers</CardTitle>
            <p className="mt-1 text-xs text-slate-400">
              Only customers assigned to your account are listed.
            </p>
          </div>
          <Button variant="outline" size="sm" onClick={() => void refresh()}>
            <RefreshCw size={14} />
            Refresh
          </Button>
        </CardHeader>
        <Notice error={error} />
        {loading ? (
          <Loading />
        ) : (
          <DataTable
            rows={data || []}
            columns={[
              "memberNumber",
              "name",
              "phone",
              "email",
              "createdAt",
              "active",
            ]}
            actions={(row) => (
              <Button
                variant="ghost"
                size="sm"
                onClick={() => setKycMember(row)}
              >
                KYC files
              </Button>
            )}
            empty="No customers yet. Add a customer to get started."
          />
        )}
      </Card>
      {open && (
        <Modal
          ariaLabel="Add customer"
          onClose={() => setOpen(false)}
          className="sm:max-w-xl"
        >
          <div className="border-b border-slate-100 px-6 py-5">
            <p className="text-[10px] font-bold uppercase tracking-[.16em] text-indigo-600">
              Customer access
            </p>
            <h2 className="mt-1 text-xl font-bold">Add a customer</h2>
            <p className="mt-1 text-xs text-slate-500">
              The customer signs in with their email and initial password.
            </p>
          </div>
          <form onSubmit={submit} className="flex min-h-0 flex-1 flex-col">
            <div className="min-h-0 flex-1 space-y-4 overflow-y-auto px-6 py-5">
              <Notice error={formError} />
              <label className="block text-xs font-semibold text-slate-600">
                Full name
                <Input
                  name="name"
                  required
                  minLength={2}
                  maxLength={120}
                  className="mt-1.5"
                />
              </label>
              <label className="block text-xs font-semibold text-slate-600">
                Phone
                <Input
                  name="phone"
                  type="tel"
                  required
                  minLength={5}
                  maxLength={32}
                  className="mt-1.5"
                />
              </label>
              <label className="block text-xs font-semibold text-slate-600">
                Email used to sign in
                <Input name="email" type="email" required className="mt-1.5" />
              </label>
              <label className="block text-xs font-semibold text-slate-600">
                Address
                <Input name="address" className="mt-1.5" />
              </label>
              <label className="block text-xs font-semibold text-slate-600">
                Login account identifier
                <Input
                  name="username"
                  required
                  minLength={3}
                  maxLength={80}
                  autoComplete="off"
                  className="mt-1.5"
                />
              </label>
              <label className="block text-xs font-semibold text-slate-600">
                Initial password
                <Input
                  name="password"
                  type="password"
                  required
                  minLength={12}
                  autoComplete="new-password"
                  className="mt-1.5"
                />
                <span className="mt-1 block text-[11px] font-normal text-slate-400">
                  At least 12 characters. The customer can sign in immediately.
                </span>
              </label>
            </div>
            <div className="flex justify-end gap-2 border-t border-slate-100 px-6 py-4">
              <Button
                type="button"
                variant="outline"
                onClick={() => setOpen(false)}
              >
                Cancel
              </Button>
              <Button disabled={saving}>
                {saving ? "Creating…" : "Create customer"}
              </Button>
            </div>
          </form>
        </Modal>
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

function PromoterCollectionSchedule() {
  const { data, error, loading, refresh } = useLoad<Row[]>("/enrollments/mine");
  useEffect(() => {
    const refreshSchedule = () => void refresh();
    window.addEventListener("schemeapp:payment-recorded", refreshSchedule);
    return () =>
      window.removeEventListener("schemeapp:payment-recorded", refreshSchedule);
  }, []);
  const rows = (data || []).filter((item) => item.status === "active");
  return (
    <Card className="mb-5">
      <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-4">
        <div>
          <CardTitle>Next collections</CardTitle>
          <p className="mt-1 text-xs text-slate-400">
            Upcoming collection dates for your active customer schemes.
          </p>
        </div>
        <Button
          variant="outline"
          size="sm"
          onClick={() => void refresh()}
          disabled={loading}
        >
          <RefreshCw
            className={`mr-2 h-3.5 w-3.5 ${loading ? "animate-spin" : ""}`}
          />
          Refresh
        </Button>
      </CardHeader>

      <CardContent>
        {error && <Notice error={error} />}
        {loading ? (
          <Loading />
        ) : (
          <DataTable
            rows={rows}
            columns={[
              "memberName",
              "schemeName",
              "nextDueOn",
              "endsOn",
              "paymentFrequency",
              "contributionMinor",
            ]}
            empty="No active collection schedule"
          />
        )}
      </CardContent>
    </Card>
  );
}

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
  async function create(event: FormEvent<HTMLFormElement>) {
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

export function DrawPage() {
  const [schemes, setSchemes] = useState<Row[]>([]);
  const [members, setMembers] = useState<Row[]>([]);
  const [rows, setRows] = useState<Row[]>([]);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const canRecord = hasPermission("draws.create");
  useEffect(() => {
    void Promise.all([
      api<Row[]>("/schemes?limit=200"),
      api<Row[]>("/members?limit=200"),
      api<Row[]>(
        `/reports/draw-results?from=${new Date().getFullYear()}-01-01&to=${today}`,
      ),
    ])
      .then(([s, m, r]) => {
        setSchemes(s);
        setMembers(m);
        setRows(r);
      })
      .catch((err) =>
        setError(
          err instanceof Error ? err.message : "Could not load draw records",
        ),
      );
  }, []);
  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setBusy(true);
    setError("");
    const element = event.currentTarget;
    const f = new FormData(element);
    const scheme = schemes.find((item) => item.id === f.get("schemeId"));
    const member = members.find((item) => item.id === f.get("memberId"));
    const payload = {
      schemeId: String(f.get("schemeId")),
      memberId: String(f.get("memberId")),
      drawMonth: String(f.get("drawMonth")),
      notes: String(f.get("notes") || ""),
    };
    try {
      await optimisticCreate(
        setRows,
        {
          ...payload,
          schemeName: scheme?.name,
          memberName: member?.name,
          memberNumber: member?.memberNumber,
          chosenAt: new Date().toISOString(),
        },
        async () => ({
          ...(await api<Row>("/draw-results", {
            method: "POST",
            body: JSON.stringify(payload),
          })),
          schemeName: scheme?.name,
          memberName: member?.name,
          memberNumber: member?.memberNumber,
        }),
      );
      element.reset();
    } catch (err) {
      setError(
        err instanceof Error ? err.message : "Could not record chosen member",
      );
    } finally {
      setBusy(false);
    }
  }
  return (
    <div className="page-enter">
      <PageHeading
        eyebrow="Monthly scheme"
        title="Draw results"
        description="Record the person chosen for each scheme month. The application does not conduct a virtual lottery."
      />
      {canRecord && (
        <Card className="mb-5">
          <CardHeader>
            <div>
              <CardTitle>Record who was chosen</CardTitle>
              <p className="mt-1 text-xs text-slate-400">
                Only actively enrolled members are accepted.
              </p>
            </div>
            <Badge className="bg-violet-50 text-violet-700">
              Manual record
            </Badge>
          </CardHeader>
          <CardContent>
            <Notice error={error} />
            <form
              onSubmit={submit}
              className="grid gap-3 sm:grid-cols-2 xl:grid-cols-4"
            >
              <label className="text-xs font-semibold text-slate-600">
                Scheme
                <Select className="mt-1.5" name="schemeId" required>
                  <option value="">Choose scheme</option>
                  {schemes.map((s) => (
                    <option key={String(s.id)} value={String(s.id)}>
                      {String(s.name)}
                    </option>
                  ))}
                </Select>
              </label>
              <label className="text-xs font-semibold text-slate-600">
                Chosen member
                <Select className="mt-1.5" name="memberId" required>
                  <option value="">Choose member</option>
                  {members.map((m) => (
                    <option key={String(m.id)} value={String(m.id)}>
                      {String(m.name)} · #{String(m.memberNumber)}
                    </option>
                  ))}
                </Select>
              </label>
              <label className="text-xs font-semibold text-slate-600">
                Draw month
                <Input
                  className="mt-1.5"
                  name="drawMonth"
                  type="month"
                  defaultValue={today.slice(0, 7)}
                  required
                />
              </label>
              <label className="text-xs font-semibold text-slate-600">
                Notes
                <Input
                  className="mt-1.5"
                  name="notes"
                  placeholder="Optional record notes"
                />
              </label>
              <Button disabled={busy}>
                {busy ? "Saving…" : "Save draw result"}
              </Button>
            </form>
          </CardContent>
        </Card>
      )}
      <Card>
        <CardHeader>
          <div>
            <CardTitle>Recorded results</CardTitle>
            <p className="mt-1 text-xs text-slate-400">
              Draw records are immutable and auditable.
            </p>
          </div>
        </CardHeader>
        <DataTable
          rows={rows}
          columns={[
            "drawMonth",
            "schemeName",
            "memberName",
            "chosenAt",
            "notes",
          ]}
          empty="No draw results have been recorded"
        />
      </Card>
    </div>
  );
}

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
  async function submit(event: FormEvent<HTMLFormElement>) {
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

export function AuditPage() {
  const { data, error, loading, refresh } = useLoad<Row[]>("/audit?limit=100");
  return (
    <div className="page-enter">
      <PageHeading
        eyebrow="Change history"
        title="Audit trail"
        description="Every recorded write includes the actor, timestamp, entity, and state change."
        action={
          <Button variant="outline" onClick={() => void refresh()}>
            <RefreshCw size={15} />
            Refresh
          </Button>
        }
      />
      <Card>
        <CardHeader>
          <div>
            <CardTitle>Recent changes</CardTitle>
            <p className="mt-1 text-xs text-slate-400">
              Newest entries first · snapshots redact passwords and full
              government IDs.
            </p>
          </div>
          <Badge className="bg-emerald-50 text-emerald-700">Append only</Badge>
        </CardHeader>
        <Notice error={error} onRetry={() => void refresh()} />
        {loading ? (
          <Loading />
        ) : (
          <DataTable
            rows={data || []}
            columns={[
              "occurredAt",
              "actorUserId",
              "action",
              "entityType",
              "entityId",
              "requestId",
            ]}
            empty="No audit entries yet"
            actions={(row) => (
              <details className="text-right">
                <summary className="cursor-pointer text-xs font-semibold text-indigo-600">
                  Details
                </summary>
                <pre className="fixed right-4 top-20 z-40 max-h-[70vh] max-w-[80vw] overflow-auto rounded-xl bg-slate-950 p-4 text-left text-xs text-slate-100 shadow-xl">
                  {JSON.stringify(
                    { before: row.beforeState, after: row.afterState },
                    null,
                    2,
                  )}
                </pre>
              </details>
            )}
          />
        )}
      </Card>
    </div>
  );
}

type StoredLog = { id: number; record: Record<string, unknown> };
type StoredLogsPage = {
  items: StoredLog[];
  total: number;
  limit: number;
  offset: number;
  dropped: number;
  writeErrors: number;
};

export function LogsPage() {
  const [offset, setOffset] = useState(0);
  const [refreshKey, setRefreshKey] = useState(0);
  const [data, setData] = useState<StoredLogsPage | null>(null);
  const [loading, setLoading] = useState(true);
  const [truncating, setTruncating] = useState(false);
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");
  const canTruncate = hasPermission("logs.truncate");
  const pageSize = 50;

  useEffect(() => {
    let mounted = true;
    setLoading(true);
    setError("");
    api<StoredLogsPage>(`/logs?limit=${pageSize}&offset=${offset}`)
      .then((result) => {
        if (mounted) setData(result);
      })
      .catch((err) => {
        if (mounted)
          setError(
            err instanceof Error
              ? err.message
              : "Could not load application logs",
          );
      })
      .finally(() => {
        if (mounted) setLoading(false);
      });
    return () => {
      mounted = false;
    };
  }, [offset, refreshKey]);

  async function truncate() {
    if (
      !window.confirm(
        "Delete all stored application logs? This cannot be undone.",
      )
    )
      return;
    setTruncating(true);
    setError("");
    setNotice("");
    try {
      await api<void>("/logs", { method: "DELETE" });
      setOffset(0);
      setRefreshKey((key) => key + 1);
      setNotice(
        "Stored logs were cleared. The truncate request itself may be recorded as a new log entry.",
      );
    } catch (err) {
      setError(
        err instanceof Error
          ? err.message
          : "Could not truncate application logs",
      );
    } finally {
      setTruncating(false);
    }
  }

  const total = data?.total ?? 0;
  const currentPage = total === 0 ? 0 : Math.floor(offset / pageSize) + 1;
  const pageCount = Math.ceil(total / pageSize);

  return (
    <div className="page-enter">
      <PageHeading
        eyebrow="Operations"
        title="Application logs"
        description="Review recent structured API logs stored outside the application database."
        action={
          <div className="flex flex-wrap gap-2">
            <Button
              variant="outline"
              onClick={() => setRefreshKey((key) => key + 1)}
              disabled={loading}
            >
              <RefreshCw size={15} className={loading ? "animate-spin" : ""} />
              Refresh
            </Button>
            {canTruncate && (
              <Button
                variant="danger"
                onClick={() => void truncate()}
                disabled={truncating}
              >
                <Trash2 size={15} />
                {truncating ? "Clearing…" : "Truncate logs"}
              </Button>
            )}
          </div>
        }
      />
      <Notice error={error} onRetry={() => setRefreshKey((key) => key + 1)} />
      {notice && (
        <p
          role="status"
          className="mb-4 rounded-xl border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm text-emerald-800"
        >
          {notice}
        </p>
      )}

      <div className="mb-5 grid gap-3 sm:grid-cols-3">
        <Card>
          <CardContent className="flex items-center gap-3 p-4">
            <span className="flex size-10 items-center justify-center rounded-xl bg-indigo-50 text-indigo-600">
              <Database size={18} />
            </span>
            <div>
              <p className="text-xs font-medium text-slate-500">
                Stored entries
              </p>
              <p className="mt-1 text-xl font-bold text-slate-950">
                {loading && !data ? "—" : total.toLocaleString("en-IN")}
              </p>
            </div>
          </CardContent>
        </Card>
        <Card>
          <CardContent className="p-4">
            <p className="text-xs font-medium text-slate-500">
              Dropped from SQLite queue
            </p>
            <p className="mt-1 text-xl font-bold text-slate-950">
              {data?.dropped.toLocaleString("en-IN") ?? "—"}
            </p>
            <p className="mt-1 text-[11px] text-slate-400">
              Records remain on stdout.
            </p>
          </CardContent>
        </Card>
        <Card>
          <CardContent className="p-4">
            <p className="text-xs font-medium text-slate-500">Write errors</p>
            <p
              className={`mt-1 text-xl font-bold ${(data?.writeErrors ?? 0) > 0 ? "text-rose-700" : "text-slate-950"}`}
            >
              {data?.writeErrors.toLocaleString("en-IN") ?? "—"}
            </p>
            <p className="mt-1 text-[11px] text-slate-400">
              Since the API process started.
            </p>
          </CardContent>
        </Card>
      </div>

      <Card>
        <CardHeader>
          <div>
            <CardTitle>Recent activity</CardTitle>
            <p className="mt-1 text-xs text-slate-400">
              Newest first · {pageSize} entries per page
            </p>
          </div>
          <Badge className="bg-slate-100 text-slate-600">
            {total.toLocaleString("en-IN")} total
          </Badge>
        </CardHeader>
        {loading && !data ? (
          <Loading />
        ) : data?.items.length ? (
          <div className="divide-y divide-slate-100">
            {data.items.map(({ id, record }) => {
              const level = String(record.level || "INFO").toUpperCase();
              const tone =
                level === "ERROR" || level === "FATAL"
                  ? "bg-rose-50 text-rose-700"
                  : level === "WARN"
                    ? "bg-amber-50 text-amber-700"
                    : level === "INFO"
                      ? "bg-emerald-50 text-emerald-700"
                      : "bg-slate-100 text-slate-600";
              return (
                <article
                  key={id}
                  className="px-5 py-4 transition hover:bg-slate-50/70"
                >
                  <div className="flex flex-col gap-3 sm:flex-row sm:items-start">
                    <div className="flex shrink-0 items-center gap-2 sm:w-44">
                      <Badge className={tone}>{level}</Badge>
                      <time className="text-xs text-slate-500">
                        {dateTimeText(record.time)}
                      </time>
                    </div>
                    <div className="min-w-0 flex-1">
                      <p className="wrap-break-word text-sm font-semibold text-slate-800">
                        {String(record.msg || "(no message)")}
                      </p>
                      <div className="mt-1 flex flex-wrap gap-x-3 gap-y-1 text-[11px] text-slate-400">
                        <span>Entry #{id}</span>
                        {typeof record.request_id === "string" && (
                          <span>Request {record.request_id}</span>
                        )}
                        {typeof record.route === "string" && (
                          <span className="break-all">{record.route}</span>
                        )}
                      </div>
                      <details className="mt-3">
                        <summary className="w-fit cursor-pointer text-xs font-semibold text-indigo-600 hover:text-indigo-800">
                          View structured record
                        </summary>
                        <pre className="mt-2 max-h-72 overflow-auto rounded-xl bg-slate-950 p-4 text-[11px] leading-relaxed text-slate-100">
                          {JSON.stringify(record, null, 2)}
                        </pre>
                      </details>
                    </div>
                  </div>
                </article>
              );
            })}
          </div>
        ) : (
          <div className="px-5 py-14 text-center">
            <span className="mx-auto flex size-11 items-center justify-center rounded-2xl bg-slate-100 text-slate-400">
              <FileText size={19} />
            </span>
            <p className="mt-3 text-sm font-semibold text-slate-700">
              No stored logs
            </p>
            <p className="mt-1 text-xs text-slate-400">
              New production logs will appear here as they are written.
            </p>
          </div>
        )}
        <div className="flex flex-col gap-3 border-t border-slate-100 px-5 py-4 sm:flex-row sm:items-center sm:justify-between">
          <p className="text-xs text-slate-500">
            {total === 0
              ? "No entries"
              : `Page ${currentPage} of ${pageCount} · ${offset + 1}–${Math.min(offset + pageSize, total)} of ${total.toLocaleString("en-IN")}`}
          </p>
          <div className="flex gap-2">
            <Button
              variant="outline"
              size="sm"
              disabled={loading || offset === 0}
              onClick={() =>
                setOffset((value) => Math.max(0, value - pageSize))
              }
            >
              Previous
            </Button>
            <Button
              variant="outline"
              size="sm"
              disabled={loading || offset + pageSize >= total}
              onClick={() => setOffset((value) => value + pageSize)}
            >
              Next
            </Button>
          </div>
        </div>
      </Card>
    </div>
  );
}

export function MemberProfilePage() {
  const { data, error, loading, refresh } = useLoad<Row>("/member/me");
  return (
    <div className="page-enter">
      <PageHeading
        eyebrow="Account"
        title="My profile"
        description="Your member information, securely connected to the scheme."
      />
      <Card>
        <CardHeader>
          <div>
            <CardTitle>Profile details</CardTitle>
            <p className="mt-1 text-xs text-slate-400">
              Contact your promoter if anything needs updating.
            </p>
          </div>
          <Button variant="outline" size="sm" onClick={() => void refresh()}>
            <RefreshCw size={14} />
            Refresh
          </Button>
        </CardHeader>
        <Notice error={error} />
        {loading ? (
          <Loading />
        ) : (
          <CardContent className="grid gap-4 sm:grid-cols-2">
            {Object.entries(data || {})
              .filter(
                ([key]) =>
                  !["id", "userId", "active", "promoterId"].includes(key),
              )
              .map(([key, value]) => (
                <div key={key} className="rounded-xl bg-slate-50 px-4 py-3">
                  <p className="text-[10px] font-bold uppercase tracking-wider text-slate-400">
                    {titleize(key)}
                  </p>
                  <p className="mt-1 text-sm font-semibold text-slate-800">
                    {String(value || "—")}
                  </p>
                </div>
              ))}
          </CardContent>
        )}
      </Card>
    </div>
  );
}

export function FirmSettingsPage() {
  const { data, error, loading, refresh } = useLoad<Row>("/firm-profile");
  const [saving, setSaving] = useState(false);
  const [message, setMessage] = useState("");
  async function submit(event: SubmitEvent<HTMLFormElement>) {
    event.preventDefault();
    const form = new FormData(event.currentTarget);
    setSaving(true);
    setMessage("");
    const value = (key: string) => String(form.get(key) || "");
    try {
      await api("/firm-profile", {
        method: "PUT",
        body: JSON.stringify({
          companyName: value("companyName"),
          address: value("address"),
          city: value("city"),
          district: value("district"),
          state: value("state"),
          stateCode: value("stateCode"),
          pinCode: value("pinCode"),
          phone: value("phone"),
          email: value("email"),
          gstin: value("gstin"),
          cin: value("cin"),
          pan: value("pan"),
        }),
      });
      setMessage("Firm details saved.");
      window.dispatchEvent(new Event("schemeapp:firm-profile-updated"));
      await refresh();
    } catch (err) {
      setMessage(
        err instanceof Error ? err.message : "Could not save firm details",
      );
    } finally {
      setSaving(false);
    }
  }
  const field = (
    name: string,
    label: string,
    maxLength = 200,
    placeholder = "",
    type = "text",
  ) => (
    <label className="text-xs font-semibold text-slate-600">
      {label}
      <Input
        name={name}
        type={type}
        maxLength={maxLength}
        defaultValue={String(data?.[name] || "")}
        className="mt-1.5"
        placeholder={placeholder}
      />
    </label>
  );
  return (
    <div className="page-enter">
      <PageHeading
        eyebrow="Configuration"
        title="Firm settings"
        description="Maintain the company identity and tax registration details used on printed receipts."
      />
      <Card>
        <CardHeader>
          <div>
            <CardTitle>Company details</CardTitle>
            <p className="mt-1 text-xs text-slate-400">
              GSTIN, PAN, and CIN are optional when they do not apply. Updates
              are audited.
            </p>
          </div>
        </CardHeader>
        {loading ? (
          <Loading />
        ) : (
          <CardContent>
            <Notice error={error} />
            {message && (
              <p role="status" className="mb-4 text-sm text-emerald-700">
                {message}
              </p>
            )}
            <form
              onSubmit={submit}
              className="grid max-w-3xl gap-4 sm:grid-cols-2"
            >
              <label className="text-xs font-semibold text-slate-600 sm:col-span-2">
                Registered company name
                <Input
                  name="companyName"
                  required
                  maxLength={200}
                  defaultValue={String(data?.companyName || "")}
                  className="mt-1.5"
                />
              </label>
              <label className="text-xs font-semibold text-slate-600 sm:col-span-2">
                Registered address
                <Input
                  name="address"
                  required
                  maxLength={500}
                  defaultValue={String(data?.address || "")}
                  className="mt-1.5"
                />
              </label>
              {field("city", "City")}
              {field("district", "District")}
              {field("state", "State")}
              {field("stateCode", "GST state code", 2, "e.g. 29")}
              {field("pinCode", "PIN code", 6, "6-digit PIN")}
              {field("phone", "Business phone", 32, "", "tel")}
              {field("email", "Business email", 200, "", "email")}
              {field("gstin", "GSTIN", 15)}
              {field("pan", "PAN", 10)}
              {field("cin", "CIN", 21)}
              <div className="sm:col-span-2">
                <Button disabled={saving}>
                  {saving ? "Saving…" : "Save firm details"}
                </Button>
              </div>
            </form>
          </CardContent>
        )}
      </Card>
    </div>
  );
}
