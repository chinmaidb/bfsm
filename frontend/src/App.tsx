import {
  lazy,
  Suspense,
  useEffect,
  useId,
  useState,
  type SubmitEvent,
} from "react";
import {
  ArrowDownToLine,
  BriefcaseBusiness,
  Building2,
  ChartNoAxesCombined,
  Database,
  CircleDollarSign,
  ClipboardList,
  FileClock,
  Gift,
  LayoutDashboard,
  LogOut,
  Menu,
  ShieldCheck,
  TicketCheck,
  Users,
  WalletCards,
  Store,
  Receipt,
  HandCoins,
  UserCog,
  KeyRound,
  Settings,
  Languages,
  Landmark,
  X,
  ChevronRight,
  ChevronDown,
} from "lucide-react";
import {
  api,
  getSession,
  login,
  registerCustomer,
  saveSession,
  type Session,
} from "./lib/api";
import { storeApi } from "./ecommerce/ecommerce-api";
import { Button } from "./components/ui/button";
import { Input } from "./components/ui/input";

const AccessControlPage = lazy(() =>
  import("./access-control").then((module) => ({
    default: module.AccessControlPage,
  })),
);
const AuditPage = lazy(() =>
  import("./screens").then((module) => ({ default: module.AuditPage })),
);
const Dashboard = lazy(() =>
  import("./screens").then((module) => ({ default: module.Dashboard })),
);
const DrawPage = lazy(() =>
  import("./screens").then((module) => ({ default: module.DrawPage })),
);
const EnrollmentPage = lazy(() =>
  import("./screens").then((module) => ({ default: module.EnrollmentPage })),
);
const FinancialLedgerPage = lazy(() =>
  import("./screens").then((module) => ({
    default: module.FinancialLedgerPage,
  })),
);
const FirmSettingsPage = lazy(() =>
  import("./screens").then((module) => ({ default: module.FirmSettingsPage })),
);
const IncentivePage = lazy(() =>
  import("./screens").then((module) => ({ default: module.IncentivePage })),
);
const LogsPage = lazy(() =>
  import("./screens").then((module) => ({ default: module.LogsPage })),
);
const MemberProfilePage = lazy(() =>
  import("./screens").then((module) => ({ default: module.MemberProfilePage })),
);
const PartyPage = lazy(() =>
  import("./screens").then((module) => ({ default: module.PartyPage })),
);
const PaymentPage = lazy(() =>
  import("./screens").then((module) => ({ default: module.PaymentPage })),
);
const PromoterCustomersPage = lazy(() =>
  import("./screens").then((module) => ({
    default: module.PromoterCustomersPage,
  })),
);
const ReceiptPage = lazy(() =>
  import("./receipt-page").then((module) => ({ default: module.ReceiptPage })),
);
const PrintTranslationsPage = lazy(() =>
  import("./print-translations").then((module) => ({
    default: module.PrintTranslationsPage,
  })),
);
const ReportsPage = lazy(() =>
  import("./screens").then((module) => ({ default: module.ReportsPage })),
);
const ResourcePage = lazy(() =>
  import("./screens").then((module) => ({ default: module.ResourcePage })),
);
const StorefrontPage = lazy(() =>
  import("./ecommerce/storefront").then((module) => ({
    default: module.StorefrontPage,
  })),
);
const EcommerceAdminPage = lazy(() =>
  import("./ecommerce/ecommerce-admin").then((module) => ({
    default: module.EcommerceAdminPage,
  })),
);

type Page =
  | "overview"
  | "members"
  | "promoters"
  | "schemes"
  | "enrollments"
  | "payments"
  | "draws"
  | "incentives"
  | "reports"
  | "audit"
  | "logs"
  | "profile"
  | "customers"
  | "suppliers"
  | "customerReceipts"
  | "supplierPayments"
  | "accounts"
  | "roles"
  | "firmSettings"
  | "printTranslations"
  | "store"
  | "ecommerceAdmin";
const icons: Record<Page, typeof LayoutDashboard> = {
  overview: LayoutDashboard,
  members: Users,
  promoters: BriefcaseBusiness,
  schemes: Building2,
  enrollments: ClipboardList,
  payments: WalletCards,
  draws: TicketCheck,
  incentives: Gift,
  reports: ChartNoAxesCombined,
  audit: FileClock,
  logs: Database,
  profile: ShieldCheck,
  customers: Users,
  suppliers: Store,
  customerReceipts: Receipt,
  supplierPayments: HandCoins,
  accounts: UserCog,
  roles: KeyRound,
  firmSettings: Settings,
  printTranslations: Languages,
  store: Store,
  ecommerceAdmin: Receipt,
};
const adminNav: { id: Page; label: string; section: string }[] = [
  { id: "overview", label: "Overview", section: "Workspace" },
  { id: "members", label: "Members", section: "Workspace" },
  { id: "promoters", label: "Promoters", section: "Workspace" },
  { id: "schemes", label: "Schemes", section: "Scheme operations" },
  { id: "enrollments", label: "Enrollments", section: "Scheme operations" },
  {
    id: "payments",
    label: "Member contributions",
    section: "Scheme operations",
  },
  { id: "draws", label: "Draw results", section: "Scheme operations" },
  { id: "incentives", label: "Incentives", section: "Scheme operations" },
  { id: "customers", label: "Customers", section: "Cash ledger" },
  { id: "suppliers", label: "Suppliers", section: "Cash ledger" },
  {
    id: "customerReceipts",
    label: "Customer receipts",
    section: "Cash ledger",
  },
  {
    id: "supplierPayments",
    label: "Supplier payments",
    section: "Cash ledger",
  },
  { id: "reports", label: "Reports", section: "Insights" },
  { id: "audit", label: "Audit trail", section: "Insights" },
  { id: "logs", label: "Application logs", section: "Insights" },
  { id: "accounts", label: "Accounts", section: "Access control" },
  { id: "roles", label: "Roles & permissions", section: "Access control" },
  { id: "firmSettings", label: "Firm settings", section: "Configuration" },
  {
    id: "printTranslations",
    label: "Print translations",
    section: "Configuration",
  },
  { id: "store", label: "Storefront", section: "E-commerce" },
  {
    id: "ecommerceAdmin",
    label: "E-commerce admin",
    section: "E-commerce",
  },
];
const nav: Record<
  Session["accountType"],
  { id: Page; label: string; section: string }[]
> = {
  company: adminNav,
  promoter: [
    { id: "overview", label: "Overview", section: "Workspace" },
    { id: "members", label: "My customers", section: "Workspace" },
    { id: "enrollments", label: "Scheme assignments", section: "Operations" },
    { id: "payments", label: "Collections & receipts", section: "Operations" },
    { id: "incentives", label: "My incentives", section: "Earnings" },
    { id: "store", label: "Storefront", section: "E-commerce" },
  ],
  member: [
    { id: "overview", label: "Overview", section: "My scheme" },
    { id: "profile", label: "My profile", section: "My scheme" },
    { id: "enrollments", label: "My assigned schemes", section: "My scheme" },
    { id: "payments", label: "My payments & receipts", section: "My scheme" },
    { id: "store", label: "Storefront", section: "E-commerce" },
  ],
};
const pagePermissions: Partial<Record<Page, string[]>> = {
  overview: [
    "dashboard.read",
    "payments.read",
    "enrollments.read",
    "members.read",
    "promoters.read",
    "collections.schedule.read",
  ],
  members: ["members.read"],
  promoters: ["promoters.read"],
  schemes: ["schemes.read"],
  enrollments: ["enrollments.read"],
  payments: ["payments.read"],
  draws: ["draws.read", "schemes.read", "members.read"],
  incentives: ["incentives.read"],
  customers: ["parties.read"],
  suppliers: ["parties.read"],
  customerReceipts: ["cash_receipts.read", "parties.read"],
  supplierPayments: ["supplier_payments.read", "parties.read"],
  reports: ["reports.read"],
  audit: ["audit.read"],
  logs: ["logs.read"],
  accounts: ["accounts.read"],
  roles: ["roles.read"],
  profile: ["dashboard.read"],
  firmSettings: ["firm_settings.update"],
  printTranslations: ["firm_settings.update"],
  store: ["ecommerce.store.use"],
  ecommerceAdmin: [
    "ecommerce.catalog.read",
    "ecommerce.catalog.manage",
    "ecommerce.inventory.manage",
    "ecommerce.orders.read",
    "ecommerce.orders.manage",
  ],
};

export function App() {
  const [session, setSession] = useState<Session | null>(() => getSession());
  const [companyName, setCompanyName] = useState(
    "BIG DEAL VENTURES PRIVATE LIMITED",
  );
  const [page, setPage] = useState<Page>("overview");
  const [menuOpen, setMenuOpen] = useState(false);
  const [guestStore, setGuestStore] = useState(
    () => window.location.pathname === "/store",
  );
  const [authModalOpen, setAuthModalOpen] = useState(false);
  useEffect(() => {
    const clear = () => setSession(null);
    window.addEventListener("schemeapp:unauthorized", clear);
    return () => window.removeEventListener("schemeapp:unauthorized", clear);
  }, []);
  useEffect(() => {
    if (!session) return;
    const loadFirm = () => {
      void api<{ companyName?: string }>("/firm-profile")
        .then((profile) => {
          if (profile.companyName) setCompanyName(profile.companyName);
        })
        .catch(() => undefined);
    };
    loadFirm();
    window.addEventListener("schemeapp:firm-profile-updated", loadFirm);
    return () =>
      window.removeEventListener("schemeapp:firm-profile-updated", loadFirm);
  }, [session?.userId]);
  useEffect(() => {
    if (!session) return;
    const refreshAccess = () => {
      void api<{ permissions: string[]; isSuperAdmin: boolean }>("/auth/me")
        .then((access) => {
          setSession((current) => {
            if (!current) return current;
            const next = { ...current, ...access };
            saveSession(next);
            return next;
          });
        })
        .catch(() => undefined);
    };
    void refreshAccess();
    window.addEventListener("schemeapp:access-changed", refreshAccess);
    return () =>
      window.removeEventListener("schemeapp:access-changed", refreshAccess);
  }, [session?.userId]);
  async function onLogin(username: string, password: string) {
    const value = await login(username, password);
    await storeApi.mergeGuestCart().catch(() => undefined);
    setSession(value);
    setAuthModalOpen(false);
    setPage(guestStore ? "store" : "overview");
  }
  async function onRegister(payload: {
    name: string;
    phone: string;
    email: string;
    username: string;
    password: string;
  }) {
    const value = await registerCustomer(payload);
    await storeApi.mergeGuestCart().catch(() => undefined);
    setSession(value);
    setAuthModalOpen(false);
    setPage("store");
  }
  function onLogout() {
    saveSession(null);
    setSession(null);
    setPage("overview");
  }
  if (!session && guestStore) {
    return (
      <div className="min-h-screen bg-[#f7f8fb] text-slate-900">
        <header className="border-b border-slate-200 bg-white">
          <div className="mx-auto flex max-w-400 items-center justify-between px-4 py-3 sm:px-6 lg:px-8">
            <div className="flex items-center gap-3">
              <div className="flex size-9 items-center justify-center rounded-xl bg-indigo-600 text-white">
                <Store size={18} />
              </div>
              <div>
                <p className="text-sm font-extrabold text-slate-950">
                  {companyName}
                </p>
                <p className="text-[11px] text-slate-500">Online Storefront</p>
              </div>
            </div>
            <div className="flex items-center gap-2">
              <Button
                variant="outline"
                onClick={() => {
                  window.history.pushState({}, "", "/");
                  setGuestStore(false);
                }}
              >
                Portal Login
              </Button>
              <Button onClick={() => setAuthModalOpen(true)}>
                Sign In / Register
              </Button>
            </div>
          </div>
        </header>
        <main className="mx-auto max-w-400 px-4 py-6 sm:px-6 lg:px-8">
          <Suspense fallback={<PageLoading />}>
            <StorefrontPage
              isAuthenticated={false}
              onRequireAuth={() => setAuthModalOpen(true)}
            />
          </Suspense>
        </main>
        {authModalOpen && (
          <GuestAuthModal
            onClose={() => setAuthModalOpen(false)}
            onLogin={onLogin}
            onRegister={onRegister}
          />
        )}
      </div>
    );
  }
  if (!session)
    return (
      <Login
        onLogin={onLogin}
        onBrowseStore={() => {
          window.history.pushState({}, "", "/store");
          setGuestStore(true);
        }}
      />
    );
  if (window.location.pathname === "/receipt")
    return (
      <Suspense fallback={<PageLoading />}>
        <ReceiptPage accountType={session.accountType} />
      </Suspense>
    );
  const baseItems = nav[session.accountType];
  const items = baseItems.filter((item) => {
    const required = pagePermissions[item.id] || [];
    return (
      session.isSuperAdmin ||
      (item.id === "overview"
        ? required.some((permission) =>
            session.permissions?.includes(permission),
          )
        : required.every((permission) =>
            session.permissions?.includes(permission),
          ))
    );
  });
  const current = items.find((item) => item.id === page) ||
    items[0] || { id: "overview" as Page, label: "No access", section: "" };
  const Icon = icons[current.id];
  const set = (next: Page) => {
    setPage(next);
    setMenuOpen(false);
  };
  return (
    <div className="min-h-screen bg-[#f5f6f8] text-slate-900">
      {/* Desktop sidebar */}
      <aside
        className="
        fixed inset-y-0 left-0 z-30 hidden w-62
        flex-col border-r border-white/10
        bg-[#111827] text-white lg:flex
      "
      >
        <div className="shrink-0 border-b border-white/10">
          <Brand companyName={companyName} />
        </div>

        <div className="flex min-h-0 flex-1 flex-col overflow-y-auto">
          <div className="px-5 pb-2 pt-6">
            <p className="text-[10px] font-semibold uppercase tracking-[0.14em] text-slate-500">
              Workspace
            </p>
          </div>

          <Nav items={items} active={page} onSelect={set} />
        </div>

        {/* Account section */}
        <div className="shrink-0 border-t border-white/10 px-3 py-3">
          <Account session={session} onLogout={onLogout} />
        </div>
      </aside>

      {/* Mobile navigation drawer */}
      {menuOpen && (
        <div
          className="fixed inset-0 z-40 bg-slate-950/50 lg:hidden"
          onClick={() => setMenuOpen(false)}
        >
          <aside
            role="dialog"
            aria-modal="true"
            aria-label="Main navigation"
            onClick={(e) => e.stopPropagation()}
            className="
            flex h-dvh w-70 max-w-[85vw] flex-col
            border-r border-white/10
            bg-[#111827] text-white
          "
          >
            <div className="shrink-0 border-b border-white/10">
              <Brand companyName={companyName} />
            </div>

            <div className="min-h-0 flex-1 overflow-y-auto">
              <div className="px-5 pb-2 pt-6">
                <p className="text-[10px] font-semibold uppercase tracking-[0.14em] text-slate-500">
                  Workspace
                </p>
              </div>

              <Nav
                items={items}
                active={page}
                onSelect={(id) => {
                  set(id);
                  setMenuOpen(false);
                }}
              />
            </div>

            <div className="shrink-0 border-t border-white/10 px-3 py-3">
              <Account session={session} onLogout={onLogout} />
            </div>
          </aside>
        </div>
      )}

      {/* Application workspace */}
      <div className="flex min-h-screen flex-col lg:pl-62">
        {/* Top application bar */}
        <header
          className="
          sticky top-0 z-20 flex h-16 shrink-0
          items-center justify-between
          border-b border-slate-200
          bg-white px-4 sm:px-6
        "
        >
          {/* Breadcrumb */}
          <div className="flex min-w-0 items-center gap-3">
            <Button
              variant="ghost"
              size="icon"
              className="shrink-0 rounded-sm lg:hidden"
              onClick={() => setMenuOpen(true)}
              aria-label="Open navigation"
              aria-expanded={menuOpen}
            >
              <Menu size={20} />
            </Button>

            <nav
              aria-label="Breadcrumb"
              className="flex min-w-0 items-center gap-3"
            >
              <span className="hidden text-[13px] text-slate-500 sm:block">
                Benefit scheme
              </span>

              <svg
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                strokeWidth="1.5"
                className="hidden size-3.5 shrink-0 text-slate-400 sm:block"
                aria-hidden="true"
              >
                <path d="m9 18 6-6-6-6" />
              </svg>

              <div
                aria-current="page"
                className="flex min-w-0 items-center gap-2"
              >
                <Icon size={16} className="shrink-0 text-slate-500" />

                <span className="truncate text-[13px] font-semibold text-slate-900">
                  {current.label}
                </span>
              </div>
            </nav>
          </div>

          {/* Session information */}
          <div className="flex shrink-0 items-center gap-4">
            <div className="hidden items-center gap-2 md:flex">
              <span
                className={`size-1.5 rounded-full ${
                  session.isSuperAdmin ? "bg-amber-500" : "bg-slate-400"
                }`}
              />

              <span className="text-[11px] font-medium text-slate-500">
                {session.isSuperAdmin
                  ? "Super administrator"
                  : session.accountType === "company"
                    ? "Company workspace"
                    : `${session.accountType} workspace`}
              </span>
            </div>

            <div className="hidden h-7 w-px bg-slate-200 md:block" />

            <div className="flex items-center gap-3">
              <div className="hidden text-right sm:block">
                <p className="text-xs font-semibold text-slate-800">
                  {session.username}
                </p>

                <p className="mt-0.5 text-[11px] text-slate-500">
                  {session.isSuperAdmin ? "Full access" : "Role-based access"}
                </p>
              </div>

              <Avatar name={session.username} />
            </div>
          </div>
        </header>

        {/* Page content */}
        <main className="mx-auto w-full max-w-400 flex-1 px-4 py-6 sm:px-6 lg:px-8">
          {items.length ? (
            <Suspense fallback={<PageLoading />}>
              <PageContent
                page={
                  items.some((item) => item.id === page)
                    ? page
                    : (items[0]?.id ?? "overview")
                }
                accountType={session.accountType}
              />
            </Suspense>
          ) : (
            <div className="rounded-sm border border-slate-200 bg-white p-8">
              <p className="text-sm font-semibold text-slate-900">
                No operations available
              </p>

              <p className="mt-2 max-w-lg text-[13px] leading-relaxed text-slate-500">
                No operations are assigned to this account. Contact your company
                administrator to update your role and access permissions.
              </p>
            </div>
          )}
        </main>

        {/* Application footer */}
        <footer
          className="
          flex flex-col gap-2 border-t border-slate-200
          px-4 py-4 text-[11px] text-slate-500
          sm:flex-row sm:items-center
          sm:justify-between sm:px-6 lg:px-8
        "
        >
          <p>
            <span className="font-medium text-slate-700">{companyName}</span>
            <span className="mx-2 text-slate-300">/</span>
            Benefit scheme management
          </p>

          <p className="flex flex-wrap items-center gap-1">
            Developed by
            <a
              className="font-medium text-slate-700 transition-colors hover:text-indigo-600"
              href="https://chinmaidb.github.io/portfolio-v1/"
              target="_blank"
              rel="noreferrer"
            >
              Chinmaidb
            </a>
            <span className="mx-1 text-slate-300">·</span>
            With
            <a
              className="font-medium text-slate-700 transition-colors hover:text-indigo-600"
              href="https://shreshtasmg.in"
              target="_blank"
              rel="noreferrer"
            >
              ShreshtaSMG
            </a>
          </p>
        </footer>
      </div>
    </div>
  );
}

function PageContent({
  page,
  accountType,
}: {
  page: Page;
  accountType: Session["accountType"];
}) {
  if (page === "accounts") return <AccessControlPage view="accounts" />;
  if (page === "roles") return <AccessControlPage view="roles" />;
  if (page === "firmSettings") return <FirmSettingsPage />;
  if (page === "printTranslations") return <PrintTranslationsPage />;
  if (page === "overview") return <Dashboard accountType={accountType} />;
  if (page === "promoters") return <ResourcePage kind="promoters" />;
  if (page === "members" && accountType === "company")
    return <ResourcePage kind="members" />;
  if (page === "members" && accountType === "promoter") return <MyMembers />;
  if (page === "schemes") return <ResourcePage kind="schemes" />;
  if (page === "enrollments")
    return <EnrollmentPage accountType={accountType} />;
  if (page === "payments") return <PaymentPage accountType={accountType} />;
  if (page === "customers") return <PartyPage partyType="customer" />;
  if (page === "suppliers") return <PartyPage partyType="supplier" />;
  if (page === "customerReceipts")
    return <FinancialLedgerPage direction="receipt" />;
  if (page === "supplierPayments")
    return <FinancialLedgerPage direction="payment" />;
  if (page === "draws") return <DrawPage />;
  if (page === "incentives") return <IncentivePage accountType={accountType} />;
  if (page === "reports") return <ReportsPage />;
  if (page === "audit") return <AuditPage />;
  if (page === "logs") return <LogsPage />;
  if (page === "profile") return <MemberProfilePage />;
  if (page === "store") return <StorefrontPage />;
  if (page === "ecommerceAdmin") return <EcommerceAdminPage />;
  return <Dashboard accountType={accountType} />;
}

function PageLoading() {
  return (
    <div
      className="flex min-h-40 items-center justify-center text-sm text-slate-400"
      role="status"
    >
      Loading page…
    </div>
  );
}

function MyMembers() {
  return <PromoterCustomersPage />;
}
function Brand({
  companyName = "BIG DEAL VENTURES PRIVATE LIMITED",
}: {
  companyName?: string;
}) {
  return (
    <div className="flex h-16 items-center gap-3 px-4">
      <div
        className="
          flex size-9 shrink-0 items-center
          justify-center rounded-sm
          bg-white text-slate-900
        "
      >
        <Landmark size={19} strokeWidth={1.8} />
      </div>

      <div className="min-w-0">
        <p className="truncate text-[13px] font-semibold tracking-tight text-white">
          {companyName}
        </p>

        <p className="mt-0.5 truncate text-[9px] font-medium uppercase tracking-widest text-slate-400">
          Benefit management
        </p>
      </div>
    </div>
  );
}

function Nav({
  items,
  active,
  onSelect,
}: {
  items: { id: Page; label: string; section: string }[];
  active: Page;
  onSelect: (page: Page) => void;
}) {
  const navId = useId();

  const sections = [...new Set(items.map((item) => item.section))];

  const [openSection, setOpenSection] = useState<string | null>(
    () =>
      items.find((item) => item.id === active)?.section ?? sections[0] ?? null,
  );

  return (
    <nav aria-label="Main navigation" className="flex flex-col gap-2 px-2">
      {sections.map((section, index) => {
        const sectionItems = items.filter((item) => item.section === section);

        const isOpen = openSection === section;

        const hasActive = sectionItems.some((item) => item.id === active);

        const triggerId = `${navId}-trigger-${index}`;
        const panelId = `${navId}-panel-${index}`;

        return (
          <div key={section} className="flex flex-col">
            {/* Section header */}
            <button
              id={triggerId}
              type="button"
              aria-expanded={isOpen}
              aria-controls={panelId}
              onClick={() =>
                setOpenSection((current) =>
                  current === section ? null : section,
                )
              }
              className={`
                group flex h-9 w-full items-center
                justify-between gap-2 rounded-sm px-3
                text-left text-[10px] font-semibold
                uppercase tracking-[0.12em]
                transition-colors duration-200
                focus-visible:outline-2
                focus-visible:outline-indigo-400
                focus-visible:outline-offset-1
                hover:bg-white/5 hover:text-slate-200
                ${isOpen || hasActive ? "text-slate-200" : "text-slate-500"}
              `}
            >
              <span className="min-w-0 flex-1 truncate">{section}</span>

              {/* Collapsed section active indicator */}
              {hasActive && !isOpen && (
                <span
                  aria-hidden="true"
                  className="size-1.5 shrink-0 rounded-full bg-indigo-400"
                />
              )}

              <ChevronDown
                size={14}
                strokeWidth={1.75}
                aria-hidden="true"
                className={`
                  shrink-0 text-slate-500
                  transition-transform duration-200
                  ${isOpen ? "rotate-0" : "-rotate-90"}
                `}
              />
            </button>

            {/* Animated accordion panel */}
            <div
              id={panelId}
              role="group"
              aria-labelledby={triggerId}
              inert={!isOpen}
              className={`
                grid transition-[grid-template-rows,opacity]
                duration-200 ease-in-out
                motion-reduce:transition-none
                ${
                  isOpen
                    ? "grid-rows-[1fr] opacity-100"
                    : "grid-rows-[0fr] opacity-0"
                }
              `}
            >
              <div className="min-h-0 overflow-hidden">
                <div
                  className="
                    ml-3 flex flex-col gap-0.5
                    border-l border-white/10
                    py-1 pl-2 pr-0.5
                  "
                >
                  {sectionItems.map((item) => {
                    const NavIcon = icons[item.id];
                    const isActive = active === item.id;

                    return (
                      <button
                        key={item.id}
                        type="button"
                        onClick={() => onSelect(item.id)}
                        aria-current={isActive ? "page" : undefined}
                        className={`
                          group relative flex h-9 w-full
                          items-center gap-2.5 rounded-sm px-3
                          text-left text-[13px] font-medium
                          transition-colors duration-200
                          focus-visible:outline-2
                          focus-visible:outline-indigo-400
                          focus-visible:-outline-offset-2
                          ${
                            isActive
                              ? "bg-[#283344] text-white"
                              : "text-slate-400 hover:bg-white/5 hover:text-white"
                          }
                        `}
                      >
                        {isActive && (
                          <span
                            aria-hidden="true"
                            className="
                              absolute inset-y-1.5 left-0
                              w-0.75 rounded-full
                              bg-indigo-400
                            "
                          />
                        )}

                        <NavIcon
                          size={16}
                          strokeWidth={1.75}
                          aria-hidden="true"
                          className={`
                            shrink-0
                            transition-colors duration-200
                            ${
                              isActive
                                ? "text-white"
                                : "text-slate-400 group-hover:text-white"
                            }
                          `}
                        />

                        <span className="min-w-0 flex-1 truncate">
                          {item.label}
                        </span>

                        {isActive && (
                          <ChevronRight
                            size={13}
                            strokeWidth={1.5}
                            aria-hidden="true"
                            className="shrink-0 text-slate-400"
                          />
                        )}
                      </button>
                    );
                  })}
                </div>
              </div>
            </div>
          </div>
        );
      })}
    </nav>
  );
}

function Account({
  session,
  onLogout,
}: {
  session: Session;
  onLogout: () => void;
}) {
  return (
    <div className="mt-4 flex items-center gap-3 border-t border-white/10 px-2 pt-4">
      <Avatar name={session.username} dark />
      <div className="min-w-0 flex-1">
        <p className="truncate text-xs font-bold text-white">
          {session.username}
        </p>
        <p className="text-[10px] capitalize text-slate-500">
          {session.accountType}
        </p>
      </div>
      <button
        aria-label="Sign out"
        onClick={onLogout}
        className="rounded-lg p-2 text-slate-500 hover:bg-white/10 hover:text-white"
      >
        <LogOut size={15} />
      </button>
    </div>
  );
}
function Avatar({ name, dark = false }: { name: string; dark?: boolean }) {
  const initials = name
    .split(/[\s@._-]+/)
    .filter(Boolean)
    .slice(0, 2)
    .map((part) => part[0])
    .join("")
    .toUpperCase();
  return (
    <div
      className={`flex size-9 shrink-0 items-center justify-center rounded-full text-xs font-extrabold ${dark ? "bg-indigo-500/20 text-indigo-200" : "bg-linear-to-br from-amber-100 to-orange-200 text-orange-800 ring-2 ring-white"}`}
    >
      {initials || "U"}
    </div>
  );
}

function Login({
  onLogin,
  onBrowseStore,
}: {
  onLogin: (username: string, password: string) => Promise<void>;
  onBrowseStore: () => void;
}) {
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  async function submit(event: SubmitEvent<HTMLFormElement>) {
    event.preventDefault();
    setError("");
    setBusy(true);
    try {
      await onLogin(username, password);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not sign in");
    } finally {
      setBusy(false);
    }
  }
  return (
    <div className="relative flex min-h-screen items-center justify-center overflow-hidden bg-[#f7f8fb] px-4 py-10">
      <div className="absolute -left-40 -top-48 size-130 rounded-full bg-indigo-200/45 blur-[100px]" />
      <div className="absolute -bottom-48 -right-32 size-120 rounded-full bg-violet-200/40 blur-[110px]" />
      <div className="relative grid w-full max-w-5xl overflow-hidden rounded-[30px] border border-white/80 bg-white shadow-[0_32px_100px_rgba(35,42,74,.12)] lg:grid-cols-[1.08fr_.92fr]">
        <section className="relative hidden min-h-155 flex-col justify-between overflow-hidden bg-[#11182b] p-10 text-white lg:flex">
          <div className="absolute -right-28 -top-10 size-96 rounded-full border border-white/5" />
          <div className="absolute -right-4 top-28 size-72 rounded-full border border-white/5" />
          <Brand />
          <div className="relative z-10 max-w-md">
            <BadgeUI />
            <h1 className="mt-6 font-display text-4xl font-extrabold leading-[1.12] tracking-tight">
              Every contribution.
              <br />
              <span className="text-indigo-300">Clearly accounted for.</span>
            </h1>
            <p className="mt-5 max-w-sm text-sm leading-7 text-slate-400">
              One considered workspace for member records, monthly payments,
              draw outcomes, and promoter earnings.
            </p>
            <div className="mt-10 space-y-4">
              {[
                ["01", "A clear member ledger"],
                ["02", "Receipts that are easy to trace"],
                ["03", "Every important change recorded"],
              ].map(([n, label]) => (
                <div className="flex items-center gap-3" key={n}>
                  <span className="font-mono text-[10px] text-indigo-300">
                    {n}
                  </span>
                  <span className="h-px w-6 bg-slate-700" />
                  <span className="text-xs font-medium text-slate-300">
                    {label}
                  </span>
                </div>
              ))}
            </div>
          </div>
          <p className="relative z-10 text-[10px] font-semibold tracking-wide text-slate-500">
            Big deal Ventures Private Limited
          </p>
        </section>
        <section className="flex min-h-150 flex-col justify-center p-6 sm:p-10 lg:p-12">
          <div className="mb-10 lg:hidden">
            <div className="mb-5 flex size-10 items-center justify-center rounded-xl bg-indigo-600 text-white">
              <CircleDollarSign size={21} />
            </div>
            <p className="font-display text-lg font-extrabold">
              Big deal Ventures Private Limited
            </p>
            <p className="mt-1 text-xs text-slate-500">
              Benefit scheme management
            </p>
          </div>
          <p className="text-[10px] font-extrabold uppercase tracking-[.2em] text-indigo-600">
            Welcome back
          </p>
          <h2 className="mt-2 font-display text-3xl font-extrabold tracking-tight text-slate-950">
            Sign in to your account
          </h2>
          <p className="mt-2 text-sm leading-6 text-slate-500">
            Company accounts use a username. Promoters and members use their
            email address.
          </p>
          {error && (
            <div
              role="alert"
              className="mt-6 rounded-xl border border-rose-200 bg-rose-50 px-4 py-3 text-sm text-rose-700"
            >
              {error}
            </div>
          )}
          <form className="mt-8 space-y-5" onSubmit={submit}>
            <label className="block">
              <span className="mb-2 block text-xs font-bold text-slate-700">
                Username or email address
              </span>
              <Input
                autoComplete="username"
                value={username}
                onChange={(e) => setUsername(e.target.value)}
                required
                placeholder="Company username or portal email"
              />
            </label>
            <label className="block">
              <span className="mb-2 block text-xs font-bold text-slate-700">
                Password
              </span>
              <Input
                type="password"
                autoComplete="current-password"
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                required
                placeholder="Your password"
              />
            </label>
            <Button className="mt-2 h-11 w-full rounded-xl" disabled={busy}>
              {busy ? "Signing in…" : "Continue securely"}
              <ArrowDownToLine size={15} className="-rotate-45" />
            </Button>
          </form>
          <div className="mt-6 text-center">
            <Button
              type="button"
              variant="outline"
              className="w-full rounded-xl"
              onClick={onBrowseStore}
            >
              <Store size={15} />
              Browse Storefront as Guest
            </Button>
          </div>
          <div className="mt-6 flex items-center justify-center gap-2 text-[11px] text-slate-400">
            <ShieldCheck size={14} className="text-emerald-600" />
            Your session is protected with signed access tokens
          </div>
          <p className="mt-auto pt-10 text-center text-[10px] text-slate-400">
            Need access? Ask your scheme administrator to provision an account.
          </p>
        </section>
      </div>
    </div>
  );
}
function GuestAuthModal({
  onClose,
  onLogin,
  onRegister,
}: {
  onClose: () => void;
  onLogin: (u: string, p: string) => Promise<void>;
  onRegister: (payload: {
    name: string;
    phone: string;
    email: string;
    username: string;
    password: string;
  }) => Promise<void>;
}) {
  const [mode, setMode] = useState<"login" | "register">("login");
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  const [name, setName] = useState("");
  const [phone, setPhone] = useState("");
  const [email, setEmail] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  async function submit(e: SubmitEvent<HTMLFormElement>) {
    e.preventDefault();
    setError("");
    setBusy(true);
    try {
      if (mode === "login") {
        await onLogin(username, password);
      } else {
        await onRegister({ name, phone, email, username, password });
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : "Authentication failed");
    } finally {
      setBusy(false);
    }
  }

  return (
    <div
      className="fixed inset-0 z-50 flex items-center justify-center bg-slate-950/40 p-4"
      role="dialog"
      aria-modal="true"
    >
      <div className="w-full max-w-md rounded-2xl bg-white p-6 shadow-xl">
        <div className="mb-4 flex items-center justify-between">
          <div className="flex gap-2">
            <Button
              type="button"
              variant={mode === "login" ? "default" : "outline"}
              onClick={() => setMode("login")}
            >
              Sign In
            </Button>
            <Button
              type="button"
              variant={mode === "register" ? "default" : "outline"}
              onClick={() => setMode("register")}
            >
              Create Account
            </Button>
          </div>
          <Button type="button" variant="ghost" onClick={onClose}>
            <X size={16} />
          </Button>
        </div>

        {error && (
          <p className="mb-3 rounded-md bg-rose-50 px-3 py-2 text-xs text-rose-700">
            {error}
          </p>
        )}

        <form className="space-y-3" onSubmit={submit}>
          {mode === "register" && (
            <>
              <Input
                required
                placeholder="Full Name"
                value={name}
                onChange={(e) => setName(e.target.value)}
              />
              <Input
                required
                placeholder="Phone Number"
                value={phone}
                onChange={(e) => setPhone(e.target.value)}
              />
              <Input
                type="email"
                placeholder="Email (optional)"
                value={email}
                onChange={(e) => setEmail(e.target.value)}
              />
            </>
          )}
          <Input
            required
            placeholder={
              mode === "login" ? "Username or email" : "Choose a username"
            }
            value={username}
            onChange={(e) => setUsername(e.target.value)}
          />
          <Input
            required
            type="password"
            minLength={mode === "register" ? 8 : undefined}
            placeholder={
              mode === "register" ? "Password (min 8 characters)" : "Password"
            }
            value={password}
            onChange={(e) => setPassword(e.target.value)}
          />
          <Button className="w-full" disabled={busy}>
            {busy
              ? "Please wait..."
              : mode === "login"
                ? "Sign In & Continue Checkout"
                : "Register & Continue Checkout"}
          </Button>
        </form>
      </div>
    </div>
  );
}

function BadgeUI() {
  return (
    <span className="inline-flex items-center gap-2 rounded-full border border-indigo-400/20 bg-indigo-400/10 px-3 py-1.5 text-[10px] font-bold uppercase tracking-[.14em] text-indigo-200">
      <span className="size-1.5 rounded-full bg-emerald-400" />A calmer way to
      manage schemes
    </span>
  );
}
