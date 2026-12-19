import { RefreshCw } from "lucide-react";
import { Button } from "../components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "../components/ui/card";
import { type Row, titleize, useLoad, PageHeading, Notice, Loading } from "./shared";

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

