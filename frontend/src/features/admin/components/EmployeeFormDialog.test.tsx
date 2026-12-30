import { describe, it, expect, beforeEach, vi } from "vitest";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { createQueryWrapper } from "@/test/utils";
import { EmployeeFormDialog } from "@/features/admin/components/EmployeeFormDialog";
import type { Employee } from "@/features/admin/types";

vi.mock("@/lib/axios", () => ({
  api: { get: vi.fn(), post: vi.fn(), put: vi.fn(), delete: vi.fn() },
}));

import { api } from "@/lib/axios";

const employee: Employee = {
  id: 1,
  full_name: "Siti",
  nik: "EMP001",
  username: "siti",
  department_id: 1,
  department_name: "HR",
  shift_id: 1,
  shift_name: "Pagi",
  role_id: "1",
  base_salary: 5000000,
  email: "siti@example.com",
  position: "Staff",
  marital_status: "TK",
  dependents_count: 0,
  join_date: "2026-08-10",
  last_working_date: "2026-08-31",
};

function renderDialog(employeeToEdit: Employee | null) {
  const onSubmit = vi.fn();
  const { wrapper } = createQueryWrapper();
  render(
    <EmployeeFormDialog open onOpenChange={vi.fn()} employeeToEdit={employeeToEdit} onSubmit={onSubmit} isLoading={false} />,
    { wrapper },
  );
  return onSubmit;
}

describe("EmployeeFormDialog last working date", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    (api.get as ReturnType<typeof vi.fn>).mockResolvedValue({ data: { data: [] } });
  });

  it.each([
    ["changed", "2026-09-15"],
    ["cleared", ""],
  ])("should send the %s date", async (_name, value) => {
    const onSubmit = renderDialog(employee);
    const input = screen.getByLabelText("Last Working Date");
    expect(input).toHaveValue("2026-08-31");

    fireEvent.change(input, { target: { value } });
    fireEvent.click(screen.getByRole("button", { name: "Save Changes" }));

    await waitFor(() => expect(onSubmit).toHaveBeenCalled());
    expect(onSubmit.mock.calls[0][0]).toMatchObject({ full_name: "Siti", last_working_date: value });
  });

  it("should not ask for it on a new employee", () => {
    renderDialog(null);

    expect(screen.queryByLabelText("Last Working Date")).not.toBeInTheDocument();
  });
});

describe("EmployeeFormDialog join date", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    (api.get as ReturnType<typeof vi.fn>).mockResolvedValue({ data: { data: [] } });
  });

  it.each([
    ["changed", "2026-08-05"],
    ["cleared", ""],
  ])("should send the %s date", async (_name, value) => {
    const onSubmit = renderDialog(employee);
    const input = screen.getByLabelText("Join Date");
    expect(input).toHaveValue("2026-08-10");

    fireEvent.change(input, { target: { value } });
    fireEvent.click(screen.getByRole("button", { name: "Save Changes" }));

    await waitFor(() => expect(onSubmit).toHaveBeenCalled());
    expect(onSubmit.mock.calls[0][0]).toMatchObject({ join_date: value, last_working_date: "2026-08-31" });
  });

  it("should start empty on a new employee", () => {
    renderDialog(null);

    expect(screen.getByLabelText("Join Date")).toHaveValue("");
  });

  it("should reject a last working date before it", async () => {
    const onSubmit = renderDialog(employee);

    fireEvent.change(screen.getByLabelText("Last Working Date"), { target: { value: "2026-08-09" } });
    fireEvent.click(screen.getByRole("button", { name: "Save Changes" }));

    expect(await screen.findByText("Tanggal terakhir bekerja tidak boleh sebelum tanggal bergabung")).toBeInTheDocument();
    expect(onSubmit).not.toHaveBeenCalled();
  });
});
