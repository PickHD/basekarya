import type { ReactElement } from "react";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { MemoryRouter } from "react-router-dom";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { AssetAssignmentDetailDialog } from "@/features/asset/components/AssetAssignmentDetailDialog";
import { AssetAssignmentList } from "@/features/asset/components/AssetAssignmentList";
import { AssetCategoryDialog } from "@/features/asset/components/AssetCategoryDialog";
import { AssetDetailDialog } from "@/features/asset/components/AssetDetailDialog";
import { AssetList } from "@/features/asset/components/AssetList";
import { ContractDetailDialog } from "@/features/contract/components/ContractDetailDialog";
import type { Contract } from "@/features/contract/types";
import { FinanceCategoryManager } from "@/features/finance/components/FinanceCategoryManager";
import { FinanceDashboardView } from "@/features/finance/components/FinanceDashboard";
import { FinanceTransactionDetailDialog } from "@/features/finance/components/FinanceTransactionDetailDialog";
import { FinanceTransactionList } from "@/features/finance/components/FinanceTransactionList";
import { LeaveDetailDialog } from "@/features/leave/components/LeaveDetailDialog";
import { LeaveList } from "@/features/leave/components/LeaveList";
import { LoanDetailDialog } from "@/features/loan/components/LoanDetailDialog";
import { LoanList } from "@/features/loan/components/LoanList";
import { OnboardingDetailDialog } from "@/features/onboarding/components/OnboardingDetailDialog";
import { OnboardingWorkflowList } from "@/features/onboarding/components/OnboardingWorkflowList";
import { OvertimeDetailDialog } from "@/features/overtime/components/OvertimeDetailDialog";
import { OvertimeList } from "@/features/overtime/components/OvertimeList";
import { PayrollDetailDialog } from "@/features/payroll/components/PayrollDetailDialog";
import PayrollList from "@/features/payroll/components/PayrollList";
import { PtkpTable } from "@/features/pph21-config/components/PtkpTable";
import { TerBracketsTable } from "@/features/pph21-config/components/TerBracketsTable";
import { ApplicantDetailDialog } from "@/features/recruitment/components/ApplicantDetailDialog";
import { ApplicantKanbanBoard } from "@/features/recruitment/components/ApplicantKanbanBoard";
import { RequisitionDetailDialog } from "@/features/recruitment/components/RequisitionDetailDialog";
import { ReimbursementDetailDialog } from "@/features/reimbursement/components/ReimbursementDetailDialog";
import { ReimbursementList } from "@/features/reimbursement/components/ReimbursementList";
import { RoleList } from "@/features/role/components/RoleList";
import { RolePermissionsDialog } from "@/features/role/components/RolePermissionsDialog";
import type { Role } from "@/features/role/types";
import AttendanceRecapPage from "@/pages/admin/AttendanceRecapPage";
import BpjsConfigPage from "@/pages/admin/BpjsConfigPage";
import CompaniesPage from "@/pages/admin/CompaniesPage";
import CompanySettingsPage from "@/pages/admin/CompanySettingsPage";
import ContractListPage from "@/pages/admin/ContractListPage";
import DepartmentListPage from "@/pages/admin/DepartmentListPage";
import EmployeeListPage from "@/pages/admin/EmployeeListPage";
import PlatformAdminDashboard from "@/pages/admin/PlatformAdminDashboard";
import RequisitionListPage from "@/pages/admin/RequisitionListPage";
import SubscriptionAdminPage from "@/pages/admin/SubscriptionAdminPage";
import SubscriptionHistoryPage from "@/pages/admin/SubscriptionHistoryPage";
import AttendanceHistoryPage from "@/pages/dashboard/AttendanceHistoryPage";
import DashboardPage from "@/pages/dashboard/DashboardPage";
import ProfilePage from "@/pages/profile/ProfilePage";
import { createQueryWrapper } from "./utils";

vi.mock("@/lib/axios", () => ({ api: { get: vi.fn() } }));

import { api } from "@/lib/axios";

const get = api.get as ReturnType<typeof vi.fn>;
const dialog = { open: true, onOpenChange: () => {} };

const views: [string, ReactElement][] = [
  ["asset assignment detail", <AssetAssignmentDetailDialog {...dialog} assignmentId={1} />],
  ["asset assignments", <AssetAssignmentList />],
  ["asset categories", <AssetCategoryDialog {...dialog} />],
  ["asset detail", <AssetDetailDialog {...dialog} assetId={1} />],
  ["assets", <AssetList />],
  ["contract detail", <ContractDetailDialog {...dialog} contract={{ id: 1 } as Contract} />],
  ["contracts", <ContractListPage />],
  ["finance categories", <FinanceCategoryManager {...dialog} />],
  ["finance dashboard", <FinanceDashboardView />],
  ["finance transaction detail", <FinanceTransactionDetailDialog {...dialog} transactionId={1} />],
  ["finance transactions", <FinanceTransactionList />],
  ["leave detail", <LeaveDetailDialog {...dialog} leaveId={1} />],
  ["leaves", <LeaveList />],
  ["loan detail", <LoanDetailDialog {...dialog} loanId={1} />],
  ["loans", <LoanList />],
  ["onboarding detail", <OnboardingDetailDialog {...dialog} workflowId={1} canComplete />],
  ["onboarding workflows", <OnboardingWorkflowList onView={() => {}} onCreateNew={() => {}} canCreate />],
  ["overtime detail", <OvertimeDetailDialog {...dialog} overtimeId={1} />],
  ["overtimes", <OvertimeList />],
  ["payroll detail", <PayrollDetailDialog {...dialog} payrollId={1} />],
  ["payrolls", <PayrollList />],
  ["PTKP", <PtkpTable />],
  ["TER brackets", <TerBracketsTable />],
  ["applicant detail", <ApplicantDetailDialog {...dialog} applicantId={1} />],
  ["applicants", <ApplicantKanbanBoard requisitionId={1} />],
  ["requisition detail", <RequisitionDetailDialog {...dialog} requisitionId={1} />],
  ["requisitions", <RequisitionListPage />],
  ["reimbursement detail", <ReimbursementDetailDialog {...dialog} reimbursementId={1} />],
  ["reimbursements", <ReimbursementList />],
  ["roles", <RoleList />],
  ["permissions", <RolePermissionsDialog {...dialog} role={{ id: 1, name: "HR" } as Role} />],
  ["attendance recap", <AttendanceRecapPage />],
  ["BPJS rates", <BpjsConfigPage />],
  ["companies", <CompaniesPage />],
  ["company settings", <CompanySettingsPage />],
  ["departments", <DepartmentListPage />],
  ["employees", <EmployeeListPage />],
  ["platform dashboard", <PlatformAdminDashboard />],
  ["upgrade requests", <SubscriptionAdminPage />],
  ["upgrade history", <SubscriptionHistoryPage />],
  ["attendance history", <AttendanceHistoryPage />],
  ["dashboard", <DashboardPage />],
  ["profile", <ProfilePage />],
];

function renderView(view: ReactElement) {
  const { wrapper: Wrapper } = createQueryWrapper();
  render(<Wrapper><MemoryRouter>{view}</MemoryRouter></Wrapper>);
}

describe("when loading fails", () => {
  beforeEach(() => vi.clearAllMocks());

  it.each(views)("%s should say so and offer to try again", async (_, view) => {
    get.mockRejectedValue({ response: { status: 500 } });

    renderView(view);

    // jsdom shows the table and the mobile cards together, so there may be more than one
    expect((await screen.findAllByText("Gagal memuat data")).length).toBeGreaterThan(0);
    expect(screen.getAllByText("Terjadi gangguan di server. Coba lagi nanti.").length).toBeGreaterThan(0);
    expect(screen.getAllByRole("button", { name: "Coba lagi" }).length).toBeGreaterThan(0);
  });

  it("should show the data after trying again", async () => {
    get.mockRejectedValue({ code: "ERR_NETWORK" });
    renderView(<DepartmentListPage />);
    const retry = await screen.findByRole("button", { name: "Coba lagi" });

    get.mockResolvedValue({ data: { data: [{ id: 1, name: "Keuangan" }] } });
    fireEvent.click(retry);

    await waitFor(() => expect(screen.getAllByText("Keuangan").length).toBeGreaterThan(0));
    expect(screen.queryByText("Gagal memuat data")).not.toBeInTheDocument();
  });
});
