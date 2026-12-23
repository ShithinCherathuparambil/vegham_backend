import { describe, expect, it } from "vitest";
import type { Shop } from "../types/api";

function formatZoneLabel(shop: Pick<Shop, "zone" | "zone_name">): string {
  return shop.zone_name || `Zone ${shop.zone}`;
}

describe("formatZoneLabel", () => {
  it("uses zone_name from API when present", () => {
    expect(formatZoneLabel({ zone: 1, zone_name: "Kondotty North" })).toBe("Kondotty North");
  });

  it("falls back to Zone N when zone_name is absent", () => {
    expect(formatZoneLabel({ zone: 3 })).toBe("Zone 3");
  });
});
