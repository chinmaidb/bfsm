import { useEffect, useState } from "react";
import { Database, FileText, RefreshCw, Trash2 } from "lucide-react";
import { api, hasPermission } from "../lib/api";
import { Badge } from "../components/ui/badge";
import { Button } from "../components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "../components/ui/card";
import { dateTimeText, PageHeading, Notice, Loading } from "./shared";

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

