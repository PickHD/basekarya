import { fireEvent, render, screen } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import CompanySettingsPage from "./CompanySettingsPage";

const { company, requestUpgrade } = vi.hoisted(() => ({
  company: {
    name: "Test Co",
    subscription_plan_name: "Basic",
    subscription_status: "ACTIVE",
    max_employees: 50,
    plan_modules: "",
  },
  requestUpgrade: vi.fn(),
}));

vi.mock("@/features/company/hooks/useCompany", () => ({
  useCompanyProfile: () => ({ data: company, isLoading: false, isError: false }),
}));
vi.mock("@/features/company/components/CompanyProfileForm", () => ({
  CompanyProfileForm: () => null,
}));
vi.mock("@/features/auth/hooks/useAuth", () => ({
  useSubscriptionPlans: () => ({
    data: {
      data: [
        { id: 2, name: "Basic", slug: "basic", price_monthly: 99000, max_employees: 50 },
      ],
    },
  }),
}));
vi.mock("@/features/subscription/hooks/useSubscription", () => ({
  useRequestUpgrade: () => ({ mutate: requestUpgrade, isPending: false }),
}));

describe("CompanySettingsPage current plan button", () => {
  beforeEach(() => requestUpgrade.mockClear());

  it("is disabled while the subscription is active", () => {
    company.subscription_status = "ACTIVE";
    render(<CompanySettingsPage />);

    expect(screen.getByRole("button", { name: "Paket Saat Ini" })).toBeDisabled();
  });

  it.each([
    ["PENDING_PAYMENT", "Ajukan Pembayaran"],
    ["EXPIRED", "Perpanjang Paket"],
  ])("requests the current plan when the status is %s", (status, label) => {
    company.subscription_status = status;
    render(<CompanySettingsPage />);

    fireEvent.click(screen.getByRole("button", { name: label }));

    expect(requestUpgrade).toHaveBeenCalledWith({ plan_slug: "basic" });
  });
});
