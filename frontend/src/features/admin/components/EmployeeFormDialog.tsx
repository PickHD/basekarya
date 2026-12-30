import { useEffect } from "react";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import * as z from "zod";
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogFooter,
} from "@/components/ui/dialog";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import {
  Form,
  FormControl,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from "@/components/ui/form";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { Loader2 } from "lucide-react";
import type { Employee, CreateEmployeePayload } from "@/features/admin/types";
import {
  useDepartments,
  useShifts,
} from "@/features/admin/hooks/useMasterData";
import { useRoles } from "@/features/role/hooks/useRole";

const formSchema = z.object({
  full_name: z.string().min(1, "Nama lengkap wajib diisi").trim(),

  nik: z.string().min(1, "NIK wajib diisi"),

  department_id: z.string().min(1, "Departemen wajib dipilih"),

  shift_id: z.string().min(1, "Shift wajib dipilih"),

  role_id: z.string().min(1, "Role wajib dipilih"),

  base_salary: z.preprocess(
    (val) => {
      if (!val) return 0;
      if (typeof val === "string") {
        return parseInt(val.replace(/\D/g, ""), 10);
      }
      return val;
    },
    z
      .number()
      .min(0, "Gaji pokok tidak boleh minus")
      .max(1000000000, "Gaji pokok terlalu besar"),
  ),
  email: z
    .string()
    .min(5, "Email minimal 5 karakter")
    .regex(
      /^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$/,
      "Format email tidak valid",
    ),

  position: z.string().min(1, "Jabatan wajib diisi"),
  marital_status: z.string().min(1, "Status perkawinan wajib dipilih"),
  dependents_count: z.string().min(1, "Jumlah tanggungan wajib diisi"),
  join_date: z.string(),
  last_working_date: z.string(),
}).refine(
  ({ join_date, last_working_date }) =>
    !join_date || !last_working_date || last_working_date >= join_date,
  {
    path: ["last_working_date"],
    message: "Tanggal terakhir bekerja tidak boleh sebelum tanggal bergabung",
  },
);

interface EmployeeFormDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  employeeToEdit?: Employee | null;
  onSubmit: (values: CreateEmployeePayload) => void;
  isLoading: boolean;
}

export function EmployeeFormDialog({
  open,
  onOpenChange,
  employeeToEdit,
  onSubmit,
  isLoading,
}: EmployeeFormDialogProps) {
  const isEdit = !!employeeToEdit;

  const { data: departments, isLoading: deptLoading } = useDepartments();
  const { data: shifts, isLoading: shiftLoading } = useShifts();
  const { data: roles, isLoading: roleLoading } = useRoles();

  const form = useForm<any>({
    resolver: zodResolver(formSchema),
    defaultValues: {
      full_name: "",
      nik: "",
      department_id: "",
      shift_id: "",
      role_id: "",
      base_salary: 0,
      email: "",
      position: "",
      marital_status: "",
      dependents_count: "0",
      join_date: "",
      last_working_date: "",
    },
  });

  useEffect(() => {
    if (open) {
      if (employeeToEdit) {
        form.reset({
          full_name: employeeToEdit.full_name,
          nik: employeeToEdit.nik,
          department_id: employeeToEdit.department_id
            ? String(employeeToEdit.department_id)
            : "",
          role_id: employeeToEdit.role_id ? String(employeeToEdit.role_id) : "",
          shift_id: employeeToEdit.shift_id
            ? String(employeeToEdit.shift_id)
            : "",
          base_salary: employeeToEdit.base_salary,
          email: employeeToEdit.email,
          position: employeeToEdit.position,
          marital_status: employeeToEdit.marital_status,
          dependents_count: String(employeeToEdit.dependents_count ?? 0),
          join_date: employeeToEdit.join_date ?? "",
          last_working_date: employeeToEdit.last_working_date ?? "",
        });
      } else {
        form.reset({
          full_name: "",
          nik: "",
          department_id: "",
          shift_id: "",
          role_id: "",
          base_salary: 0,
          email: "",
          position: "",
          marital_status: "",
          dependents_count: "0",
          join_date: "",
          last_working_date: "",
        });
      }
    }
  }, [open, employeeToEdit, form]);

  const formatCurrency = (value: string) => {
    if (!value) return "";
    const number = value.replace(/\D/g, "");
    return new Intl.NumberFormat("id-ID").format(Number(number));
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="w-[95vw] sm:max-w-[425px] max-h-[90vh] overflow-y-auto rounded-lg p-4 sm:p-6">
        <DialogHeader>
          <DialogTitle>
            {isEdit ? "Edit Employee" : "Add New Employee"}
          </DialogTitle>
        </DialogHeader>

        <Form {...form}>
          <form
            onSubmit={form.handleSubmit((values) => {
              const payload: CreateEmployeePayload = {
                full_name: values.full_name,
                nik: values.nik,
                department_id: Number(values.department_id),
                shift_id: Number(values.shift_id),
                role_id: Number(values.role_id),
                base_salary: Number(values.base_salary),
                email: values.email,
                position: values.position,
                marital_status: values.marital_status,
                dependents_count: Number(values.dependents_count),
                join_date: values.join_date,
                ...(isEdit && { last_working_date: values.last_working_date }),
              };
              onSubmit(payload);
            })}
            className="space-y-4"
          >
            <FormField
              control={form.control}
              name="full_name"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>Full Name</FormLabel>
                  <FormControl>
                    <Input {...field} />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />

            <FormField
              control={form.control}
              name="nik"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>NIK</FormLabel>
                  <FormControl>
                    <Input {...field} />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />

            <div className="grid grid-cols-2 gap-4">
              <FormField
                control={form.control}
                name="department_id"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>Department</FormLabel>
                    <Select
                      onValueChange={field.onChange}
                      defaultValue={
                        field.value ? String(field.value) : undefined
                      }
                      value={field.value ? String(field.value) : undefined}
                    >
                      <FormControl>
                        <SelectTrigger>
                          <SelectValue
                            placeholder={
                              deptLoading ? "Loading..." : "Select Dept"
                            }
                          />
                        </SelectTrigger>
                      </FormControl>
                      <SelectContent>
                        {departments?.map((dept) => (
                          <SelectItem key={dept.id} value={String(dept.id)}>
                            {dept.name}
                          </SelectItem>
                        ))}
                      </SelectContent>
                    </Select>
                    <FormMessage />
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name="shift_id"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>Shift</FormLabel>
                    <Select
                      onValueChange={field.onChange}
                      defaultValue={
                        field.value ? String(field.value) : undefined
                      }
                      value={field.value ? String(field.value) : undefined}
                    >
                      <FormControl>
                        <SelectTrigger>
                          <SelectValue
                            placeholder={
                              shiftLoading ? "Loading..." : "Select Shift"
                            }
                          />
                        </SelectTrigger>
                      </FormControl>
                      <SelectContent>
                        {shifts?.map((shift) => (
                          <SelectItem key={shift.id} value={String(shift.id)}>
                            {shift.name}
                          </SelectItem>
                        ))}
                      </SelectContent>
                    </Select>
                    <FormMessage />
                  </FormItem>
                )}
              />
            </div>

            <FormField
              control={form.control}
              name="role_id"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>Role</FormLabel>
                  <Select
                    onValueChange={field.onChange}
                    defaultValue={field.value ? String(field.value) : undefined}
                    value={field.value ? String(field.value) : undefined}
                  >
                    <FormControl>
                      <SelectTrigger>
                        <SelectValue
                          placeholder={
                            roleLoading ? "Loading..." : "Select Role"
                          }
                        />
                      </SelectTrigger>
                    </FormControl>
                    <SelectContent>
                      {roles?.data?.map((role) => (
                        <SelectItem key={role.id} value={String(role.id)}>
                          {role.name}
                        </SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                  <FormMessage />
                </FormItem>
              )}
            />

            <FormField
              control={form.control}
              name="base_salary"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>Base Salary (Rp)</FormLabel>
                  <FormControl>
                    <Input
                      placeholder="0"
                      {...field}
                      type="text"
                      value={
                        field.value
                          ? `Rp ${formatCurrency(String(field.value))}`
                          : ""
                      }
                      onChange={(e) => {
                        const rawValue = e.target.value.replace(/\D/g, "");
                        field.onChange(rawValue);
                      }}
                    />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />

            <FormField
              control={form.control}
              name="email"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>Email</FormLabel>
                  <FormControl>
                    <Input {...field} />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />

            <FormField
              control={form.control}
              name="position"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>Position</FormLabel>
                  <FormControl>
                    <Input {...field} />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />

            <FormField
              control={form.control}
              name="marital_status"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>Marital Status</FormLabel>
                  <FormControl>
                    <select
                      className="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background focus:outline-none focus:ring-2 focus:ring-ring focus:ring-offset-2"
                      {...field}
                    >
                      <option value="">Pilih</option>
                      <option value="TK">Tidak Kawin / Single</option>
                      <option value="K">Kawin</option>
                    </select>
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />

            <FormField
              control={form.control}
              name="dependents_count"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>Dependents Count</FormLabel>
                  <Select
                    onValueChange={field.onChange}
                    defaultValue={field.value || "0"}
                    value={field.value || "0"}
                  >
                    <FormControl>
                      <SelectTrigger>
                        <SelectValue placeholder="Select count" />
                      </SelectTrigger>
                    </FormControl>
                    <SelectContent>
                      {[0, 1, 2, 3].map((n) => (
                        <SelectItem key={n} value={String(n)}>
                          {n}
                        </SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                  <FormMessage />
                </FormItem>
              )}
            />

            <FormField
              control={form.control}
              name="join_date"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>Join Date</FormLabel>
                  <FormControl>
                    <Input type="date" {...field} />
                  </FormControl>
                  <p className="text-xs text-slate-500">
                    Payroll starts in this month and is prorated by calendar
                    days. Leave it empty if payroll should always cover full
                    months.
                  </p>
                  <FormMessage />
                </FormItem>
              )}
            />

            {isEdit && (
              <FormField
                control={form.control}
                name="last_working_date"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>Last Working Date</FormLabel>
                    <FormControl>
                      <Input type="date" {...field} />
                    </FormControl>
                    <p className="text-xs text-slate-500">
                      Fill this in before generating the payroll of the last
                      month. That payroll is prorated by calendar days and
                      settles the PPh 21 of the year. Later months are skipped.
                    </p>
                    <FormMessage />
                  </FormItem>
                )}
              />
            )}

            <DialogFooter>
              <Button type="submit" disabled={isLoading}>
                {isLoading && <Loader2 className="mr-2 h-4 w-4 animate-spin" />}
                {isEdit ? "Save Changes" : "Create Employee"}
              </Button>
            </DialogFooter>
          </form>
        </Form>
      </DialogContent>
    </Dialog>
  );
}
