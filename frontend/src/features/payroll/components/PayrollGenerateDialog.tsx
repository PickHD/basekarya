import { useState } from "react";
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogDescription,
  DialogFooter,
} from "@/components/ui/dialog";
import { Button } from "@/components/ui/button";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { Loader2, Calculator } from "lucide-react";
import {
  getIncompleteTaxYears,
  useGeneratePayroll,
} from "@/features/payroll/hooks/usePayroll";
import { monthName, payrollYears } from "@/features/payroll/lib";

interface Props {
  open: boolean;
  onOpenChange: (open: boolean) => void;
}

export function PayrollGenerateDialog({ open, onOpenChange }: Props) {
  const { mutate, isPending, data, error, reset } = useGeneratePayroll();

  const [month, setMonth] = useState<string>(String(new Date().getMonth() + 1));
  const [year, setYear] = useState<string>(String(new Date().getFullYear()));

  const warnings = data?.data?.warnings ?? [];
  const incomplete = getIncompleteTaxYears(error);

  const handleOpenChange = (next: boolean) => {
    if (!next) reset();
    onOpenChange(next);
  };

  // A confirmation only holds for the period it was asked for.
  const handlePeriodChange = (setPeriod: (value: string) => void) => (value: string) => {
    reset();
    setPeriod(value);
  };

  const handleGenerate = () => {
    mutate(
      {
        month: Number(month),
        year: Number(year),
        ...(incomplete && { allow_incomplete_year: true }),
      },
      {
        onSuccess: (response) => {
          if (!response.data?.warnings?.length) handleOpenChange(false);
        },
      },
    );
  };

  if (warnings.length > 0) {
    return (
      <Dialog open={open} onOpenChange={handleOpenChange}>
        <DialogContent className="sm:max-w-[480px]">
          <DialogHeader>
            <DialogTitle>Payroll Perlu Diperiksa</DialogTitle>
            <DialogDescription>
              {data?.data?.success_count ?? 0} slip gaji dibuat. Hal berikut
              perlu ditindaklanjuti:
            </DialogDescription>
          </DialogHeader>
          <ul className="max-h-60 list-disc space-y-1 overflow-y-auto pl-5 text-sm">
            {warnings.map((warning) => (
              <li key={warning}>{warning}</li>
            ))}
          </ul>
          <DialogFooter>
            <Button onClick={() => handleOpenChange(false)}>Tutup</Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    );
  }

  return (
    <Dialog open={open} onOpenChange={handleOpenChange}>
      <DialogContent className="sm:max-w-[480px]">
        <DialogHeader>
          <DialogTitle className="flex items-center gap-2">
            <Calculator className="h-5 w-5" /> Generate Payroll
          </DialogTitle>
          <DialogDescription>
            Sistem akan menghitung gaji pokok, potongan telat, dan reimbursement
            untuk periode yang dipilih. Gaji karyawan yang masuk atau keluar di
            tengah bulan dihitung prorata per hari kalender.
          </DialogDescription>
        </DialogHeader>

        <div className="grid grid-cols-2 gap-4 py-4">
          <div className="space-y-2">
            <label className="text-sm font-medium">Bulan</label>
            <Select value={month} onValueChange={handlePeriodChange(setMonth)}>
              <SelectTrigger>
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                {Array.from({ length: 12 }, (_, i) => (
                  <SelectItem key={i + 1} value={String(i + 1)}>
                    {new Date(0, i).toLocaleString("id-ID", { month: "long" })}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>

          <div className="space-y-2">
            <label className="text-sm font-medium">Tahun</label>
            <Select value={year} onValueChange={handlePeriodChange(setYear)}>
              <SelectTrigger>
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                {payrollYears().map((y) => (
                  <SelectItem key={y} value={String(y)}>
                    {y}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>
        </div>

        {incomplete && (
          <div
            role="alert"
            className="space-y-2 rounded-md border border-yellow-300 bg-yellow-50 p-3 text-sm text-yellow-900"
          >
            <p>
              Pajak setahun dihitung pada payroll ini, tetapi ada bulan tanpa
              payroll dan tanpa saldo awal PPh 21:
            </p>
            <ul className="max-h-40 list-disc overflow-y-auto pl-5">
              {incomplete.map((employee) => (
                <li key={employee.employee_id}>
                  <span className="font-medium">
                    {employee.employee_name} ({employee.employee_nik})
                  </span>
                  <span className="block">
                    {employee.missing_months.map(monthName).join(", ")}
                  </span>
                </li>
              ))}
            </ul>
            <p>
              Lanjutkan hanya bila mereka memang tidak menerima gaji dari
              perusahaan ini pada bulan tersebut. Bila menerima, isi Saldo Awal
              PPh 21 dahulu.
            </p>
          </div>
        )}

        <DialogFooter>
          <Button variant="outline" onClick={() => handleOpenChange(false)}>
            Batal
          </Button>
          <Button onClick={handleGenerate} disabled={isPending}>
            {isPending && <Loader2 className="mr-2 h-4 w-4 animate-spin" />}
            {incomplete ? "Tetap Lanjutkan" : "Mulai Hitung"}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
