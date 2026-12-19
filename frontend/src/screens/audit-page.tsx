import { RefreshCw } from "lucide-react";
import { Badge } from "../components/ui/badge";
import { Button } from "../components/ui/button";
import { Card, CardHeader, CardTitle } from "../components/ui/card";
import { type Row, useLoad, PageHeading, Notice, Loading, DataTable } from "./shared";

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

