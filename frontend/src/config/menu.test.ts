import { describe, expect, it } from "vitest";
import { menuItems } from "./menu";

describe("menuItems", () => {
  it.each([
    ["/overtime", "overtime"],
    ["/loan", "loan"],
    ["/reimbursement", "reimbursement"],
  ])("hides %s when the plan lacks the module", (href, module) => {
    expect(menuItems.find((item) => item.href === href)?.requiredModule).toBe(module);
  });
});
