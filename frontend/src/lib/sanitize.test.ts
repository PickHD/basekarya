import { describe, expect, it } from "vitest";
import { sanitizeHtml } from "@/lib/sanitize";

describe("sanitizeHtml", () => {
  it("should keep the formatting of an announcement", () => {
    const html = "<h2>Libur</h2><p><strong>Kantor</strong> tutup</p><ul><li>Senin</li></ul>";

    expect(sanitizeHtml(html)).toBe(html);
  });

  it.each([
    ["script", "<p>a</p><script>alert(1)</script>"],
    ["event handler", '<img src="x" onerror="alert(1)">'],
    ["javascript link", '<a href="javascript:alert(1)">a</a>'],
    ["frame", '<iframe src="https://example.com"></iframe>'],
  ])("should remove a %s", (_name, html) => {
    expect(sanitizeHtml(html)).not.toMatch(/alert|onerror|javascript:|iframe/);
  });

  it("should open links in a new tab without access to the opener", () => {
    const container = document.createElement("div");
    container.innerHTML = sanitizeHtml('<a href="https://example.com">a</a>');

    expect(container.firstChild).toHaveAttribute("target", "_blank");
    expect(container.firstChild).toHaveAttribute("rel", "noopener noreferrer");
  });
});
