import { AlertCircle, RefreshCw } from "lucide-react";
import { Button } from "@/components/ui/button";
import { getErrorMessage } from "@/lib/errors";

interface LoadErrorProps {
  error: unknown;
  onRetry: () => unknown;
}

/** Takes the place of data that could not be loaded. */
export function LoadError({ error, onRetry }: LoadErrorProps) {
  return (
    <div role="alert" className="flex flex-col items-center justify-center gap-2 py-10 text-center">
      <AlertCircle className="h-8 w-8 text-red-500" />
      <p className="font-medium text-slate-900">Gagal memuat data</p>
      <p className="text-sm text-slate-500">{getErrorMessage(error, "Terjadi kesalahan yang tidak dikenal.")}</p>
      <Button type="button" variant="outline" size="sm" onClick={() => onRetry()}>
        <RefreshCw className="mr-2 h-4 w-4" /> Coba lagi
      </Button>
    </div>
  );
}
