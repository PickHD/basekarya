import { expect, it } from "vitest";
import { decisionLabel } from "@/lib/decision";

it.each([
  ["APPROVE", "disetujui"],
  ["REJECT", "ditolak"],
  ["APPROVED", "disetujui"],
  ["REJECTED", "ditolak"],
] as const)("should call %s %s", (decision, label) => {
  expect(decisionLabel(decision)).toBe(label);
});
