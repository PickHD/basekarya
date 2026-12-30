import { useState, type FormEvent } from "react";
import { Loader2 } from "lucide-react";
import {
  AlertDialog,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@/components/ui/alert-dialog";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import {
  useDeleteTaxOpeningBalance,
  useSaveTaxOpeningBalance,
  useTaxOpeningBalances,
} from "@/features/payroll/hooks/useTaxOpeningBalance";
import { monthName, payrollYears } from "@/features/payroll/lib";
import type { EmployeeTaxOpeningBalance } from "@/features/payroll/types";
import { LoadError } from "@/components/shared/LoadError";

const selectClass =
  "flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background focus:outline-none focus:ring-2 focus:ring-ring focus:ring-offset-2";

const formatNumber = (value: number) => new Intl.NumberFormat("id-ID").format(value);

const formatDigits = (value: string) => {
  const digits = value.replace(/\D/g, "");
  return digits ? formatNumber(Number(digits)) : "";
};

const parseDigits = (value: string) => Number(value.replace(/\D/g, ""));

const AMOUNTS = [
  { name: "taxable_gross", label: "Penghasilan bruto (Rp)" },
  { name: "pension_contribution", label: "Iuran JHT dan JP karyawan (Rp)" },
  { name: "pph21_amount", label: "PPh 21 yang sudah dipotong (Rp)" },
] as const;

interface Props {
  open: boolean;
  onOpenChange: (open: boolean) => void;
}

export function TaxOpeningBalanceDialog({ open, onOpenChange }: Props) {
  const [year, setYear] = useState(new Date().getFullYear());
  const [editing, setEditing] = useState<EmployeeTaxOpeningBalance | null>(null);
  const [deleting, setDeleting] = useState<EmployeeTaxOpeningBalance | null>(null);

  const { data: employees, isLoading, isLoadingError, error, refetch } = useTaxOpeningBalances(year, open);
  const { mutate: remove, isPending: isDeleting } = useDeleteTaxOpeningBalance();

  const handleOpenChange = (next: boolean) => {
    if (!next) setEditing(null);
    onOpenChange(next);
  };

  return (
    <>
      <Dialog open={open} onOpenChange={handleOpenChange}>
        <DialogContent className="w-[95vw] sm:max-w-[720px] max-h-[90vh] overflow-y-auto">
          <DialogHeader>
            <DialogTitle>Saldo Awal PPh 21</DialogTitle>
            <DialogDescription>
              Penghasilan dan PPh 21 dari perusahaan ini untuk bulan sebelum
              payroll memakai sistem ini. Dipakai saat perhitungan pajak
              setahun.
            </DialogDescription>
          </DialogHeader>

          {editing ? (
            <BalanceForm
              key={editing.employee_id}
              employee={editing}
              year={year}
              onClose={() => setEditing(null)}
            />
          ) : (
            <div className="space-y-4">
              <div className="w-32 space-y-2">
                <Label htmlFor="opening-balance-year">Tahun</Label>
                <select
                  id="opening-balance-year"
                  className={selectClass}
                  value={year}
                  onChange={(e) => setYear(Number(e.target.value))}
                >
                  {payrollYears().map((y) => (
                    <option key={y} value={y}>
                      {y}
                    </option>
                  ))}
                </select>
              </div>

              {isLoading ? (
                <div className="flex justify-center py-10">
                  <Loader2 className="h-6 w-6 animate-spin text-blue-600" />
                </div>
              ) : isLoadingError ? (
                <LoadError error={error} onRetry={refetch} />
              ) : !employees?.length ? (
                <p className="py-10 text-center text-slate-500">
                  Belum ada karyawan.
                </p>
              ) : (
                <Table>
                  <TableHeader>
                    <TableRow>
                      <TableHead>Karyawan</TableHead>
                      <TableHead>Saldo awal</TableHead>
                      <TableHead className="text-right">Aksi</TableHead>
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {employees.map((employee) => (
                      <TableRow key={employee.employee_id}>
                        <TableCell>
                          <div className="font-semibold text-slate-900">
                            {employee.employee_name}
                          </div>
                          <div className="text-xs text-slate-500">
                            {employee.employee_nik}
                          </div>
                        </TableCell>
                        <TableCell className="text-sm">
                          {employee.balance ? (
                            <>
                              <div>
                                {monthName(employee.balance.from_month)} –{" "}
                                {monthName(employee.balance.until_month)}
                              </div>
                              <div className="text-xs text-slate-500">
                                Bruto Rp{" "}
                                {formatNumber(employee.balance.taxable_gross)},
                                PPh 21 Rp{" "}
                                {formatNumber(employee.balance.pph21_amount)}
                              </div>
                            </>
                          ) : (
                            <span className="text-slate-400">Belum diisi</span>
                          )}
                        </TableCell>
                        <TableCell className="space-x-2 text-right">
                          <Button
                            variant="outline"
                            size="sm"
                            onClick={() => setEditing(employee)}
                          >
                            {employee.balance ? "Ubah" : "Isi"}
                          </Button>
                          {employee.balance && (
                            <Button
                              variant="outline"
                              size="sm"
                              className="text-red-600"
                              onClick={() => setDeleting(employee)}
                            >
                              Hapus
                            </Button>
                          )}
                        </TableCell>
                      </TableRow>
                    ))}
                  </TableBody>
                </Table>
              )}
            </div>
          )}
        </DialogContent>
      </Dialog>

      <AlertDialog
        open={!!deleting}
        onOpenChange={(next) => !next && setDeleting(null)}
      >
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Hapus saldo awal PPh 21?</AlertDialogTitle>
            <AlertDialogDescription>
              Saldo awal {deleting?.employee_name} tahun {year} akan dihapus.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel disabled={isDeleting}>Batal</AlertDialogCancel>
            <Button
              variant="destructive"
              disabled={isDeleting}
              onClick={() =>
                deleting &&
                remove(
                  { employeeId: deleting.employee_id, year },
                  { onSettled: () => setDeleting(null) },
                )
              }
            >
              Hapus
            </Button>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </>
  );
}

interface FormProps {
  employee: EmployeeTaxOpeningBalance;
  year: number;
  onClose: () => void;
}

function BalanceForm({ employee, year, onClose }: FormProps) {
  const { mutate: save, isPending } = useSaveTaxOpeningBalance();
  const { balance } = employee;

  const [fromMonth, setFromMonth] = useState(balance?.from_month ?? 1);
  const [untilMonth, setUntilMonth] = useState(balance?.until_month ?? 1);
  const [amounts, setAmounts] = useState({
    taxable_gross: balance ? formatNumber(Math.round(balance.taxable_gross)) : "",
    pension_contribution: balance
      ? formatNumber(Math.round(balance.pension_contribution))
      : "",
    pph21_amount: balance ? formatNumber(Math.round(balance.pph21_amount)) : "",
  });

  const isComplete =
    untilMonth >= fromMonth &&
    parseDigits(amounts.taxable_gross) > 0 &&
    AMOUNTS.every(({ name }) => amounts[name] !== "");

  const handleSubmit = (e: FormEvent) => {
    e.preventDefault();
    save(
      {
        employee_id: employee.employee_id,
        year,
        from_month: fromMonth,
        until_month: untilMonth,
        taxable_gross: parseDigits(amounts.taxable_gross),
        pension_contribution: parseDigits(amounts.pension_contribution),
        pph21_amount: parseDigits(amounts.pph21_amount),
      },
      { onSuccess: onClose },
    );
  };

  // A balance covers months before the system was used, so December always has a payroll.
  const monthOptions = Array.from({ length: 11 }, (_, i) => (
    <option key={i + 1} value={i + 1}>
      {monthName(i + 1)}
    </option>
  ));

  return (
    <form onSubmit={handleSubmit} className="space-y-4">
      <p className="text-sm font-medium">
        {employee.employee_name} ({employee.employee_nik}), tahun {year}
      </p>

      <div className="grid grid-cols-2 gap-4">
        <div className="space-y-2">
          <Label htmlFor="from-month">Dari bulan</Label>
          <select
            id="from-month"
            className={selectClass}
            value={fromMonth}
            onChange={(e) => setFromMonth(Number(e.target.value))}
          >
            {monthOptions}
          </select>
        </div>
        <div className="space-y-2">
          <Label htmlFor="until-month">Sampai bulan</Label>
          <select
            id="until-month"
            className={selectClass}
            value={untilMonth}
            onChange={(e) => setUntilMonth(Number(e.target.value))}
          >
            {monthOptions}
          </select>
        </div>
      </div>
      {untilMonth < fromMonth && (
        <p className="text-sm text-red-500">
          Bulan akhir tidak boleh sebelum bulan awal.
        </p>
      )}

      {AMOUNTS.map(({ name, label }) => (
        <div key={name} className="space-y-2">
          <Label htmlFor={name}>{label}</Label>
          <Input
            id={name}
            inputMode="numeric"
            placeholder="0"
            value={amounts[name]}
            onChange={(e) =>
              setAmounts({ ...amounts, [name]: formatDigits(e.target.value) })
            }
          />
        </div>
      ))}
      <p className="text-xs text-slate-500">
        Isi jumlah total untuk seluruh bulan di atas. Bruto termasuk premi JKK,
        JKM, dan BPJS Kesehatan yang dibayar perusahaan. Isi 0 bila tidak ada
        iuran atau pajak.
      </p>

      <DialogFooter>
        <Button type="button" variant="outline" onClick={onClose}>
          Kembali
        </Button>
        <Button type="submit" disabled={!isComplete || isPending}>
          {isPending && <Loader2 className="mr-2 h-4 w-4 animate-spin" />}
          Simpan
        </Button>
      </DialogFooter>
    </form>
  );
}
