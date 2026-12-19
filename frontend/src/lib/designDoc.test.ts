import { describe, expect, it } from "vitest"
import { blobToBase64 } from "./designDoc"

describe("design doc", () => {
  it("encodes a picture as base64 in chunks", async () => {
    const bytes = new Uint8Array(70000).map((_, i) => i % 251)
    const b64 = await blobToBase64(new Blob([bytes]))
    expect(Uint8Array.from(atob(b64), (c) => c.charCodeAt(0))).toEqual(bytes)
  })
})
