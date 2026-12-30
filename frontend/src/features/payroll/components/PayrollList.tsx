import { useState } from "react";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import {
  Loader2,
  Plus,
  Search,
  Download,
  FileText,
  Calculator,
  Eye,
} from "lucide-react";
import { format } from "date-fns";
import { PaginationControls } from "@/components/shared/PaginationControls";
import { PayrollGenerateDialog } from "@/features/payroll/components/PayrollGenerateDialog";
import {
  usePayrolls,
  downloadPayslip,
} from "@/features/payroll/hooks/usePayroll";
import { useDebounce } from "@/hooks/useDebounce";
import { PayrollDetailDialog } from "@/features/payroll/components/PayrollDetailDialog";
import { DeleteDraftPayrollsDialog } from "@/features/payroll/components/DeleteDraftPayrollsDialog";
import { TaxOpeningBalanceDialog } from "@/features/payroll/components/TaxOpeningBalanceDialog";
import { payrollYears } from "@/features/payroll/lib";
import { usePermissions } from "@/hooks/usePermissions";
import { PERMISSIONS } from "@/config/permissions";
import { SendEmailAction } from "@/features/payroll/components/SendEmailAction";
import { LoadError } from "@/components/shared/LoadError";

export default function PayrollList() {
  const [page, setPage] = useState(1);
  const [month, setMonth] = useState<string>(String(new Date().getMonth() + 1));
  const [year, setYear] = useState<string>(String(new Date().getFullYear()));
  const [search, setSearch] = useState("");

  const { hasPermission } = usePermissions();
  const [isGenerateOpen, setIsGenerateOpen] = useState(false);
  const [isDeleteDraftsOpen, setIsDeleteDraftsOpen] = useState(false);
  const hasPeriod = month !== "0" && year !== "0";
  const [isOpeningBalanceOpen, setIsOpeningBalanceOpen] = useState(false);
  const [isDownloading, setIsDownloading] = useState<number | null>(null);

  const debouncedSearch = useDebounce(search, 500);

  const { data, isLoading, isLoadingError, error, refetch } = usePayrolls({
    page,
    limit: 10,
    month: Number(month),
    year: Number(year),
    search: debouncedSearch,
  });

  const [selectedPayrollId, setSelectedPayrollId] = useState<number | null>(
    null,
  );
  const [isDetailOpen, setIsDetailOpen] = useState(false);

  const formatCurrency = (amount: number) => {
    return new Intl.NumberFormat("id-ID", {
      style: "currency",
      currency: "IDR",
      minimumFractionDigits: 0,
    }).format(amount);
  };

  const handleDownload = async (
    id: number,
    nik: string,
    periodDate: string,
  ) => {
    setIsDownloading(id);
    const dateStr = format(new Date(periodDate), "MMMyyyy");
    const filename = `Payslip-${nik}-${dateStr}.pdf`;

    await downloadPayslip(id, filename);
    setIsDownloading(null);
  };

  return (
    <div className="space-y-6">
      <div className="flex flex-col sm:flex-row justify-between items-start sm:items-center gap-4">
        <div>
          <h2 className="text-3xl font-bold tracking-tight text-slate-900">
            Payroll
          </h2>
          <p className="text-slate-500">
            Manage employee salaries and generate payslips.
          </p>
        </div>
        {hasPermission(PERMISSIONS.GENERATE_PAYROLL) && (
          <div className="flex flex-wrap gap-2">
            <Button
              variant="outline"
              className="text-red-600"
              disabled={!hasPeriod}
              title={hasPeriod ? undefined : "Pilih satu bulan dan tahun dahulu"}
              onClick={() => setIsDeleteDraftsOpen(true)}
            >
              Hapus Draft
            </Button>
            <Button
              variant="outline"
              onClick={() => setIsOpeningBalanceOpen(true)}
            >
              Saldo Awal PPh 21
            </Button>
            <Button
              onClick={() => setIsGenerateOpen(true)}
              className="bg-blue-600 hover:bg-blue-700"
            >
              <Plus className="mr-2 h-4 w-4" /> Generate Payroll
            </Button>
          </div>
        )}
      </div>

      <Card>
        <CardHeader>
          <div className="flex flex-col md:flex-row justify-between gap-4">
            <CardTitle className="flex items-center gap-2">
              <Calculator className="h-5 w-5 text-black-600" /> Payslip History
            </CardTitle>

            <div className="flex flex-wrap gap-2">
              <div className="relative w-full md:w-60">
                <Search className="absolute left-2 top-2.5 h-4 w-4 text-slate-400" />
                <Input
                  placeholder="Search employee..."
                  className="pl-8"
                  value={search}
                  onChange={(e) => {
                    setSearch(e.target.value);
                    setPage(1);
                  }}
                />
              </div>

              <Select
                value={month}
                onValueChange={(val) => {
                  setMonth(val);
                  setPage(1);
                }}
              >
                <SelectTrigger className="w-[130px]">
                  <SelectValue placeholder="Month" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="0">All Month</SelectItem>
                  {Array.from({ length: 12 }, (_, i) => (
                    <SelectItem key={i + 1} value={String(i + 1)}>
                      {new Date(0, i).toLocaleString("id-ID", {
                        month: "short",
                      })}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>

              <Select
                value={year}
                onValueChange={(val) => {
                  setYear(val);
                  setPage(1);
                }}
              >
                <SelectTrigger className="w-[100px]">
                  <SelectValue placeholder="Year" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="0">All Year</SelectItem>
                  {payrollYears().map((y) => (
                    <SelectItem key={y} value={String(y)}>
                      {y}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>
          </div>
        </CardHeader>

        <CardContent>
          <div className="hidden md:block rounded-md border">
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Period</TableHead>
                  <TableHead>Employee</TableHead>
                  <TableHead>Status</TableHead>
                  <TableHead className="text-right">Net Salary</TableHead>
                  <TableHead className="text-right">Action</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {isLoading ? (
                  <TableRow>
                    <TableCell colSpan={5} className="h-24 text-center">
                      <div className="flex justify-center items-center gap-2 text-slate-500">
                        <Loader2 className="h-5 w-5 animate-spin" /> Loading
                        data...
                      </div>
                    </TableCell>
                  </TableRow>
                ) : isLoadingError ? (
                  <TableRow>
                    <TableCell colSpan={5}>
                      <LoadError error={error} onRetry={refetch} />
                    </TableCell>
                  </TableRow>
                ) : data?.data.length === 0 ? (
                  <TableRow>
                    <TableCell
                      colSpan={5}
                      className="h-32 text-center text-slate-500"
                    >
                      <div className="flex flex-col items-center justify-center gap-2">
                        <FileText className="h-8 w-8 text-slate-300" />
                        <p>No payroll data found for this period.</p>
                      </div>
                    </TableCell>
                  </TableRow>
                ) : (
                  data?.data.map((item) => (
                    <TableRow key={item.id}>
                      <TableCell className="font-medium text-slate-600">
                        {format(new Date(item.period_date), "MMMM yyyy")}
                      </TableCell>
                      <TableCell>
                        <div className="font-semibold text-slate-900">
                          {item.employee_name}
                        </div>
                        <div className="text-xs text-slate-500">
                          {item.employee_nik}
                        </div>
                      </TableCell>
                      <TableCell>
                        <Badge
                          variant={
                            item.status === "PAID" ? "default" : "secondary"
                          }
                          className={
                            item.status === "PAID"
                              ? "bg-green-100 text-green-700 hover:bg-green-100"
                              : "bg-yellow-100 text-yellow-700 hover:bg-yellow-100"
                          }
                        >
                          {item.status}
                        </Badge>
                      </TableCell>
                      <TableCell className="text-right font-bold text-slate-700">
                        {formatCurrency(item.net_salary)}
                      </TableCell>
                      <TableCell className="text-right">
                        <Button
                          variant="ghost"
                          size="icon"
                          className="h-8 w-8"
                          onClick={() => {
                            setSelectedPayrollId(item.id);
                            setIsDetailOpen(true);
                          }}
                        >
                          <Eye className="h-4 w-4 text-slate-500 hover:text-blue-600" />
                        </Button>
                        <Button
                          variant="ghost"
                          size="icon"
                          className="h-8 w-8"
                          onClick={() =>
                            handleDownload(
                              item.id,
                              item.employee_nik,
                              item.period_date,
                            )
                          }
                          disabled={isDownloading === item.id}
                        >
                          {isDownloading === item.id ? (
                            <Loader2 className="h-4 w-4 animate-spin text-blue-600" />
                          ) : (
                            <Download className="h-4 w-4 text-slate-500 hover:text-blue-600" />
                          )}
                          <span className="sr-only">Download</span>
                        </Button>

                        <SendEmailAction
                          payrollId={item.id}
                          employeeName={item.employee_name}
                          period={format(
                            new Date(item.period_date),
                            "MMMM yyyy",
                          )}
                          isDraft={item.status === "DRAFT"}
                        />
                      </TableCell>
                    </TableRow>
                  ))
                )}
              </TableBody>
            </Table>
          </div>

          {/* Mobile View */}
          <div className="grid grid-cols-1 gap-4 md:hidden">
            {isLoading ? (
              <div className="flex justify-center py-10">
                <Loader2 className="h-8 w-8 animate-spin text-blue-600" />
              </div>
            ) : isLoadingError ? (
              <LoadError error={error} onRetry={refetch} />
            ) : data?.data.length === 0 ? (
              <div className="text-center py-10 text-slate-500 border rounded-md">
                <div className="flex flex-col items-center justify-center gap-2">
                  <FileText className="h-10 w-10 text-slate-300" />
                  <p>No payroll data found.</p>
                </div>
              </div>
            ) : (
              data?.data.map((item) => (
                <div
                  key={item.id}
                  className="flex flex-col rounded-lg border bg-card p-4 shadow-sm space-y-4"
                >
                  <div className="flex justify-between items-start">
                    <div>
                      <div className="font-semibold text-slate-900">
                        {item.employee_name}
                      </div>
                      <div className="text-xs text-slate-500">
                        {item.employee_nik}
                      </div>
                      <div className="text-xs text-slate-500 mt-1">
                        {format(new Date(item.period_date), "MMMM yyyy")}
                      </div>
                    </div>
                    <Badge
                      variant={item.status === "PAID" ? "default" : "secondary"}
                      className={
                        item.status === "PAID"
                          ? "bg-green-100 text-green-700 hover:bg-green-100"
                          : "bg-yellow-100 text-yellow-700 hover:bg-yellow-100"
                      }
                    >
                      {item.status}
                    </Badge>
                  </div>

                  <div className="flex items-center justify-between border-t pt-3">
                    <div className="flex flex-col">
                      <span className="text-xs text-slate-500">Net Salary</span>
                      <span className="font-bold text-slate-700 text-lg">
                        {formatCurrency(item.net_salary)}
                      </span>
                    </div>
                  </div>

                  <div className="flex flex-col gap-2 pt-1">
                    <div className="flex gap-1">
                      <Button
                        variant="ghost"
                        size="icon"
                        className="h-8 w-8"
                        onClick={() => {
                          setSelectedPayrollId(item.id);
                          setIsDetailOpen(true);
                        }}
                      >
                        <Eye className="h-4 w-4" />
                      </Button>

                      <Button
                        variant="ghost"
                        size="icon"
                        className="h-8 w-8"
                        onClick={() =>
                          handleDownload(
                            item.id,
                            item.employee_nik,
                            item.period_date,
                          )
                        }
                        disabled={isDownloading === item.id}
                      >
                        {isDownloading === item.id ? (
                          <Loader2 className="h-4 w-4 animate-spin" />
                        ) : (
                          <Download className="h-4 w-4" />
                        )}
                      </Button>
                    </div>

                    <div className="w-full [&>button]:w-full [&>button>span]:!inline [&>button]:justify-center">
                      <SendEmailAction
                        payrollId={item.id}
                        employeeName={item.employee_name}
                        period={format(new Date(item.period_date), "MMMM yyyy")}
                        isDraft={item.status === "DRAFT"}
                      />
                    </div>
                  </div>
                </div>
              ))
            )}
          </div>

          {data?.meta && (
            <PaginationControls
              meta={{
                limit: 10,
                page: data.meta.page,
                total_page: data.meta.total_page,
                total_data: data.meta.total_data,
              }}
              onPageChange={setPage}
              isLoading={isLoading}
            />
          )}</CardContent>
      </Card>

      <PayrollDetailDialog
        open={isDetailOpen}
        onOpenChange={(open) => {
          setIsDetailOpen(open);
          if (!open) setSelectedPayrollId(null);
        }}
        payrollId={selectedPayrollId}
      />

      <DeleteDraftPayrollsDialog
        open={isDeleteDraftsOpen}
        onOpenChange={(open) => {
          setIsDeleteDraftsOpen(open);
          if (!open) setPage(1);
        }}
        month={Number(month)}
        year={Number(year)}
      />

      <PayrollGenerateDialog
        open={isGenerateOpen}
        onOpenChange={setIsGenerateOpen}
      />

      <TaxOpeningBalanceDialog
        open={isOpeningBalanceOpen}
        onOpenChange={setIsOpeningBalanceOpen}
      />
    </div>
  );
}
