import { useEffect, useState, type SyntheticEvent } from "react";
import { Plus, RefreshCw } from "lucide-react";
import { api } from "../lib/api";
import { Button } from "../components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "../components/ui/card";
import { Input } from "../components/ui/input";
import { Modal } from "../components/ui/modal";
import { type Row, useLoad, PageHeading, Notice, Loading, DataTable, KycDocumentsModal } from "./shared";

export function PromoterCustomersPage() {
  const { data, error, loading, refresh, setData } =
    useLoad<Row[]>("/members/mine");
  const [open, setOpen] = useState(false);
  const [saving, setSaving] = useState(false);
  const [formError, setFormError] = useState("");
  const [kycMember, setKycMember] = useState<Row | null>(null);
  async function submit(event: SyntheticEvent<HTMLFormElement>) {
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

export function PromoterCollectionSchedule() {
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

