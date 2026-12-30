type Decision = "APPROVE" | "REJECT" | "APPROVED" | "REJECTED";

/** The word for the outcome of a review, as in "Cuti berhasil disetujui". */
export const decisionLabel = (decision: Decision) =>
  decision.startsWith("APPROVE") ? "disetujui" : "ditolak";
