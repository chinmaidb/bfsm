import { useEffect, useState, type ReactNode, type SyntheticEvent } from "react";
import { CheckCircle2, Circle, ClipboardList, Gift, Banknote, Package, Paperclip, UploadCloud, Save, Loader2 } from "lucide-react";
import { api, apiBlob, hasPermission } from "../lib/api";
import { Badge } from "../components/ui/badge";
import { Button } from "../components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "../components/ui/card";
import { Input } from "../components/ui/input";
import { Select } from "../components/ui/select";
import { Modal } from "../components/ui/modal";
import { type Row, today, money, PageHeading, Notice, DataTable } from "./shared";

export function DrawPage() {
  const [schemes, setSchemes] = useState<Row[]>([]);
  const [members, setMembers] = useState<Row[]>([]);
  const [rows, setRows] = useState<Row[]>([]);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const [awardType, setAwardType] = useState<"cash" | "in_kind">("cash");
  const [imageFile, setImageFile] = useState<File | null>(null);
  const [selectedDraw, setSelectedDraw] = useState<Row | null>(null);
  const [previewUrl, setPreviewUrl] = useState("");
  const [uploadBusy, setUploadBusy] = useState(false);
  const canRecord = hasPermission("draws.create");
  async function loadAll() {
    const [s, m, r] = await Promise.all([
      api<Row[]>("/schemes?limit=200"),
      api<Row[]>("/members?limit=200"),
      api<Row[]>(
        `/reports/draw-results?from=${new Date().getFullYear()}-01-01&to=${today}`,
      ),
    ]);
    setSchemes(s);
    setMembers(m);
    setRows(r);
  }
  useEffect(() => {
    void loadAll().catch((err) =>
      setError(
        err instanceof Error ? err.message : "Could not load draw records",
      ),
    );
  }, []);
  useEffect(() => {
    let active = true;
    let objectUrl = "";
    setPreviewUrl("");
    if (selectedDraw?.id && selectedDraw.imageObjectKey) {
      apiBlob(`/draw-results/${String(selectedDraw.id)}/image`)
        .then(({ blob }) => {
          if (!active) return;
          objectUrl = URL.createObjectURL(blob);
          setPreviewUrl(objectUrl);
        })
        .catch(() => undefined);
    }
    return () => {
      active = false;
      if (objectUrl) URL.revokeObjectURL(objectUrl);
    };
  }, [selectedDraw?.id, selectedDraw?.imageObjectKey]);
  async function uploadImageForDraw(drawId: string, file: File) {
    const fd = new FormData();
    fd.append("file", file);
    return api<Row>(`/draw-results/${drawId}/image`, {
      method: "POST",
      body: fd,
    });
  }
  async function submit(event: SyntheticEvent<HTMLFormElement>) {
    event.preventDefault();
    setBusy(true);
    setError("");
    const element = event.currentTarget;
    const f = new FormData(element);
    const scheme = schemes.find((item) => item.id === f.get("schemeId"));
    const member = members.find((item) => item.id === f.get("memberId"));
    const rawAmount = String(f.get("awardAmount") || "").trim();
    const parsedAmount =
      awardType === "cash" && rawAmount !== ""
        ? Math.round(Number(rawAmount) * 100)
        : undefined;
    const payload: Record<string, unknown> = {
      schemeId: String(f.get("schemeId")),
      memberId: String(f.get("memberId")),
      drawMonth: String(f.get("drawMonth")),
      awardType,
      awardDescription:
        awardType === "in_kind" ? String(f.get("awardDescription") || "") : "",
      notes: String(f.get("notes") || ""),
    };
    if (parsedAmount !== undefined && Number.isFinite(parsedAmount)) {
      payload.awardAmountMinor = parsedAmount;
    }
    try {
      let created = await api<Row>("/draw-results", {
        method: "POST",
        body: JSON.stringify(payload),
      });
      if (imageFile && created.id) {
        created = await uploadImageForDraw(String(created.id), imageFile);
      }
      setRows((current) => [
        {
          ...created,
          schemeName: scheme?.name,
          memberName: member?.name,
          memberNumber: member?.memberNumber,
        },
        ...current,
      ]);
      element.reset();
      setAwardType("cash");
      setImageFile(null);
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
        description="Record the person chosen for each scheme month and whether the award is cash or an item in kind."
      />
      {canRecord && (
        <Card className="mb-5">
          <CardHeader>
            <div>
              <CardTitle>Record who was chosen</CardTitle>
              <p className="mt-1 text-xs text-slate-400">
                Only actively enrolled members are accepted. Optionally attach a
                photo of the item or receipt.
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
  aria-busy={busy}
  className="
    overflow-hidden rounded-lg
    border border-slate-200 bg-white
  "
>
  {/* Form heading */}
  <div className="border-b border-slate-200 px-5 py-4">
    <h2 className="text-base font-semibold tracking-tight text-slate-900">
      Record draw result
    </h2>

    <p className="mt-1 text-xs leading-relaxed text-slate-500">
      Register the selected member and award details
      for a scheme draw.
    </p>
  </div>

  <fieldset
    disabled={busy}
    className="min-w-0 divide-y divide-slate-200"
  >
    {/* 01 — Draw details */}
    <section className="space-y-4 px-5 py-5">
      <SectionHeading
        icon={ClipboardList}
        title="Draw details"
        description="Identify the scheme, member and draw period."
      />

      <div className="grid gap-x-5 gap-y-4 md:grid-cols-2 xl:grid-cols-3">
        <FormField label="Scheme" required>
          <Select name="schemeId" required>
            <option value="">Select scheme</option>

            {schemes.map((s) => (
              <option
                key={String(s.id)}
                value={String(s.id)}
              >
                {String(s.name)}
              </option>
            ))}
          </Select>
        </FormField>

        <FormField label="Selected member" required>
          <Select name="memberId" required>
            <option value="">Select member</option>

            {members.map((m) => (
              <option
                key={String(m.id)}
                value={String(m.id)}
              >
                {String(m.name)} · #{String(m.memberNumber)}
              </option>
            ))}
          </Select>
        </FormField>

        <FormField label="Draw month" required>
          <Input
            name="drawMonth"
            type="month"
            defaultValue={today.slice(0, 7)}
            required
          />
        </FormField>
      </div>
    </section>

    {/* 02 — Award details */}
    <section className="space-y-4 px-5 py-5">
      <SectionHeading
        icon={Gift}
        title="Award details"
        description="Specify the benefit awarded to the selected member."
      />

      <div className="grid items-start gap-5 xl:grid-cols-2">
        <fieldset className="min-w-0 space-y-2">
          <legend className="text-xs font-medium text-slate-700">
            Award type
          </legend>

          <div className="grid grid-cols-1 gap-2 sm:grid-cols-2">
            <AwardOption
              icon={Banknote}
              title="Cash award"
              description="Monetary benefit"
              value="cash"
              selected={awardType === "cash"}
              onSelect={() => setAwardType("cash")}
            />

            <AwardOption
              icon={Package}
              title="Item in kind"
              description="Physical item or prize"
              value="in_kind"
              selected={awardType === "in_kind"}
              onSelect={() => setAwardType("in_kind")}
            />
          </div>
        </fieldset>

        <div className="min-w-0">
          {awardType === "cash" ? (
            <FormField label="Award amount" optional>
              <div className="relative">
                <span
                  className="
                    pointer-events-none absolute inset-y-0
                    left-0 flex w-10 items-center justify-center
                    border-r border-slate-200
                    text-sm font-medium text-slate-500
                  "
                >
                  ₹
                </span>

                <Input
                  className="pl-13 tabular-nums"
                  name="awardAmount"
                  type="number"
                  min="0"
                  step="0.01"
                  placeholder="0.00"
                />
              </div>

              <p className="text-[11px] text-slate-500">
                Amount payable in Indian rupees (INR).
              </p>
            </FormField>
          ) : (
            <FormField label="Item description" required>
              <Input
                name="awardDescription"
                placeholder="e.g. Gold coin 4g, television, bike"
                required
              />

              <p className="text-[11px] text-slate-500">
                Specify the item awarded to the member.
              </p>
            </FormField>
          )}
        </div>
      </div>
    </section>

    {/* 03 — Supporting information */}
    <section className="space-y-4 px-5 py-5">
      <SectionHeading
        icon={Paperclip}
        title="Supporting information"
        description="Attach additional information for record keeping."
        optional
      />

      <div className="grid items-start gap-5 md:grid-cols-2">
        <FormField label="Notes" optional>
          <textarea
            name="notes"
            rows={3}
            placeholder="Enter additional record notes..."
            className="
              block min-h-25 w-full resize-y
              rounded-md border border-slate-300
              bg-white px-3 py-2.5
              text-sm leading-relaxed text-slate-900
              placeholder:text-slate-400
              outline-none transition-colors duration-150
              focus:border-slate-500
              focus:ring-2 focus:ring-slate-200
            "
          />
        </FormField>

        <FormField label="Supporting image" optional>
          <div className="relative">
            <input
              name="image"
              type="file"
              accept="image/*"
              aria-label="Upload supporting image"
              onChange={(e) =>
                setImageFile(e.target.files?.[0] || null)
              }
              className="
                peer absolute inset-0 z-10
                h-full w-full cursor-pointer opacity-0
              "
            />

            <div
              className="
                flex min-h-25 flex-col items-center
                justify-center gap-1 rounded-md
                border border-dashed border-slate-300
                bg-slate-50 px-4 py-3 text-center
                transition-colors duration-150
                peer-hover:border-slate-400
                peer-hover:bg-slate-100
                peer-focus-visible:ring-2
                peer-focus-visible:ring-slate-400
              "
            >
              <UploadCloud
                size={21}
                strokeWidth={1.5}
                className="text-slate-500"
              />

              <span
                className="
                  max-w-full truncate text-xs
                  font-medium text-slate-700
                "
              >
                {imageFile
                  ? imageFile.name
                  : "Choose an image"}
              </span>

              <span className="text-[11px] text-slate-400">
                {imageFile
                  ? `${(imageFile.size / 1024).toFixed(1)} KB · Click to replace`
                  : "Select an image attachment"}
              </span>
            </div>
          </div>
        </FormField>
      </div>
    </section>
  </fieldset>

  {/* Action footer */}
  <div
    className="
      flex flex-wrap items-center justify-between
      gap-3 border-t border-slate-200
      bg-slate-50 px-5 py-3.5
    "
  >
    <p className="text-[11px] text-slate-500">
      <span className="font-medium text-rose-500">*</span>
      {" "}Required fields
    </p>

    <Button
      type="submit"
      disabled={busy}
      className="
        inline-flex min-w-40 items-center
        justify-center gap-2
      "
    >
      {busy ? (
        <Loader2 size={15} className="animate-spin" />
      ) : (
        <Save size={15} strokeWidth={1.75} />
      )}

      {busy ? "Saving…" : "Save draw result"}
    </Button>
  </div>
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
            "awardType",
            "chosenAt",
            "notes",
          ]}
          actions={(row) => (
            <Button
              size="sm"
              variant="outline"
              onClick={() => setSelectedDraw(row)}
            >
              Details
            </Button>
          )}
          empty="No draw results have been recorded"
        />
      </Card>
      {selectedDraw && (
        <Modal
          ariaLabel="Draw result details"
          onClose={() => setSelectedDraw(null)}
          className="max-w-lg p-6"
        >
          <div className="space-y-4">
            <div className="flex items-start justify-between gap-3">
              <div>
                <h2 className="text-lg font-extrabold text-slate-950">
                  {String(selectedDraw.schemeName || "Draw Result")}
                </h2>
                <p className="text-xs text-slate-500">
                  {String(selectedDraw.drawMonth || "")} ·{" "}
                  {String(selectedDraw.memberName || "")}
                </p>
              </div>
              <Button
                size="sm"
                variant="outline"
                onClick={() => setSelectedDraw(null)}
              >
                Close
              </Button>
            </div>
            <div className="grid grid-cols-2 gap-3 rounded-lg bg-slate-50 p-3 text-xs">
              <div>
                <p className="text-slate-500">Award Type</p>
                <p className="font-semibold text-slate-900">
                  {selectedDraw.awardType === "in_kind"
                    ? "Item in Kind"
                    : "Amount (Cash)"}
                </p>
              </div>
              <div>
                <p className="text-slate-500">
                  {selectedDraw.awardType === "in_kind" ? "Item" : "Amount"}
                </p>
                <p className="font-semibold text-slate-900">
                  {selectedDraw.awardType === "in_kind"
                    ? String(selectedDraw.awardDescription || "—")
                    : selectedDraw.awardAmountMinor != null
                      ? money(Number(selectedDraw.awardAmountMinor))
                      : "—"}
                </p>
              </div>
              <div className="col-span-2">
                <p className="text-slate-500">Notes</p>
                <p className="font-medium text-slate-800">
                  {String(selectedDraw.notes || "—")}
                </p>
              </div>
            </div>
            {previewUrl ? (
              <div className="overflow-hidden rounded-lg border border-slate-200">
                <img
                  src={previewUrl}
                  alt={String(selectedDraw.imageFileName || "Draw award")}
                  className="max-h-80 w-full object-contain bg-slate-50"
                />
              </div>
            ) : (
              <p className="text-xs text-slate-400">
                {selectedDraw.imageObjectKey
                  ? "Loading image…"
                  : "No image uploaded for this draw result."}
              </p>
            )}
            {canRecord && (
              <label className="block text-xs font-semibold text-slate-600">
                {selectedDraw.imageObjectKey ? "Replace image" : "Upload image"}
                <Input
                  className="mt-1.5"
                  type="file"
                  accept="image/*"
                  disabled={uploadBusy}
                  onChange={async (e) => {
                    const file = e.target.files?.[0];
                    if (!file || !selectedDraw.id) return;
                    setUploadBusy(true);
                    setError("");
                    try {
                      const updated = await uploadImageForDraw(
                        String(selectedDraw.id),
                        file,
                      );
                      const merged = { ...selectedDraw, ...updated };
                      setSelectedDraw(merged);
                      setRows((curr) =>
                        curr.map((r) => (r.id === merged.id ? merged : r)),
                      );
                    } catch (err) {
                      setError(
                        err instanceof Error
                          ? err.message
                          : "Could not upload image",
                      );
                    } finally {
                      setUploadBusy(false);
                    }
                  }}
                />
              </label>
            )}
          </div>
        </Modal>
      )}
    </div>
  );
}

function AwardOption({
  icon: Icon,
  title,
  description,
  value,
  selected,
  onSelect,
}: {
  icon: LucideIcon;
  title: string;
  description: string;
  value: "cash" | "in_kind";
  selected: boolean;
  onSelect: () => void;
}) {
  return (
    <label
      className={`
        relative flex min-w-0 cursor-pointer
        items-center gap-3 rounded-md border
        px-3 py-3 transition-colors duration-150
        has-[:focus-visible]:ring-2
        has-[:focus-visible]:ring-slate-400
        ${
          selected
            ? "border-slate-500 bg-slate-100"
            : "border-slate-200 bg-white hover:border-slate-400 hover:bg-slate-50"
        }
      `}
    >
      <input
        type="radio"
        name="awardType"
        value={value}
        checked={selected}
        onChange={onSelect}
        className="sr-only"
      />

      <Icon
        size={20}
        strokeWidth={1.5}
        aria-hidden="true"
        className={`
          shrink-0
          ${selected ? "text-slate-800" : "text-slate-500"}
        `}
      />

      <span className="min-w-0 flex-1">
        <span className="block text-xs font-semibold text-slate-800">
          {title}
        </span>

        <span className="mt-0.5 block text-[11px] text-slate-500">
          {description}
        </span>
      </span>

      {selected ? (
        <CheckCircle2
          size={16}
          aria-hidden="true"
          className="shrink-0 text-slate-800"
        />
      ) : (
        <Circle
          size={16}
          aria-hidden="true"
          className="shrink-0 text-slate-300"
        />
      )}
    </label>
  );
}

import type { LucideIcon } from "lucide-react";

function SectionHeading({
  icon: Icon,
  title,
  description,
  optional = false,
}: {
  icon: LucideIcon;
  title: string;
  description?: string;
  optional?: boolean;
}) {
  return (
    <div className="space-y-1">
      <div className="flex items-center gap-2">
        <Icon
          size={16}
          strokeWidth={1.75}
          className="shrink-0 text-slate-500"
          aria-hidden="true"
        />

        <h3 className="text-[13px] font-semibold text-slate-900">
          {title}
        </h3>

        {optional && (
          <span className="ml-auto text-[11px] text-slate-400">
            Optional
          </span>
        )}
      </div>

      {description && (
        <p className="text-xs leading-relaxed text-slate-500">
          {description}
        </p>
      )}
    </div>
  );
}

function FormField({
  label,
  required = false,
  optional = false,
  children,
}: {
  label: string;
  required?: boolean;
  optional?: boolean;
  children: ReactNode;
}) {
  return (
    <label className="block min-w-0 space-y-1.5">
      <span className="flex items-center justify-between gap-2">
        <span className="text-xs font-medium text-slate-700">
          {label}

          {required && (
            <span className="ml-1 text-rose-500">*</span>
          )}
        </span>

        {optional && !required && (
          <span className="text-[10px] font-normal text-slate-400">
            Optional
          </span>
        )}
      </span>

      {children}
    </label>
  );
}
