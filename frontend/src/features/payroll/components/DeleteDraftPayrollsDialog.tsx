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
import { useDeleteDraftPayrolls } from "@/features/payroll/hooks/usePayroll";
import { monthName } from "@/features/payroll/lib";

interface Props {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  month: number;
  year: number;
}

export function DeleteDraftPayrollsDialog({ open, onOpenChange, month, year }: Props) {
  const { mutate, isPending, data, reset } = useDeleteDraftPayrolls();
  const warnings = data?.warnings ?? [];

  const handleOpenChange = (next: boolean) => {
    if (!next) reset();
    onOpenChange(next);
  };

  const handleDelete = () =>
    mutate(
      { month, year },
      {
        onSuccess: (result) => {
          if (result.warnings.length === 0) handleOpenChange(false);
        },
      },
    );

  return (
    <AlertDialog open={open} onOpenChange={handleOpenChange}>
      <AlertDialogContent>
        {warnings.length > 0 ? (
          <>
            <AlertDialogHeader>
              <AlertDialogTitle>Sebagian draft tidak dihapus</AlertDialogTitle>
              <AlertDialogDescription>
                {data?.deleted_count ?? 0} draft dihapus. Draft berikut tetap
                ada:
              </AlertDialogDescription>
            </AlertDialogHeader>
            <ul className="max-h-60 list-disc space-y-1 overflow-y-auto pl-5 text-sm">
              {warnings.map((warning) => (
                <li key={warning}>{warning}</li>
              ))}
            </ul>
            <AlertDialogFooter>
              <AlertDialogCancel>Tutup</AlertDialogCancel>
            </AlertDialogFooter>
          </>
        ) : (
          <>
            <AlertDialogHeader>
              <AlertDialogTitle>Hapus semua draft payroll?</AlertDialogTitle>
              <AlertDialogDescription>
                Semua draft periode {monthName(month)} {year} akan dihapus,
                termasuk karyawan yang tidak tampil karena pencarian. Payroll
                yang sudah PAID tidak ikut dihapus. Untuk membuatnya lagi,
                gunakan Generate Payroll.
              </AlertDialogDescription>
            </AlertDialogHeader>
            <AlertDialogFooter>
              <AlertDialogCancel disabled={isPending}>Batal</AlertDialogCancel>
              <Button variant="destructive" disabled={isPending} onClick={handleDelete}>
                {isPending && <Loader2 className="mr-2 h-4 w-4 animate-spin" />}
                Hapus Semua Draft
              </Button>
            </AlertDialogFooter>
          </>
        )}
      </AlertDialogContent>
    </AlertDialog>
  );
}
