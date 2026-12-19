import { useState, type SubmitEvent } from "react";
import { api } from "../lib/api";
import { Button } from "../components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "../components/ui/card";
import { Input } from "../components/ui/input";
import { type Row, useLoad, PageHeading, Notice, Loading } from "./shared";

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
