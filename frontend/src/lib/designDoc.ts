import type { Diagram } from "../types/ir"
import { getBackend } from "./api"

/** A design document as rubixd returns it: computed facts, the model's prose. */
export interface DesignDoc {
  facts: { name: string; resources: unknown[]; cost?: { currency: string; monthly: number; missing: number } }
  prose: Record<string, string>
  /** Sentences the number check removed: they had numbers Rubix didn't compute. */
  dropped?: string[]
  writer: "model" | "demo"
}

export type DocFormat = "md" | "docx" | "pdf"

export const FORMAT_LABEL: Record<DocFormat, string> = { md: "Markdown (.zip with the picture)", docx: "Word (.docx)", pdf: "PDF" }

async function post(path: string, body: unknown, signal?: AbortSignal): Promise<Response> {
  const b = await getBackend()
  const res = await fetch(b.baseUrl + path, {
    method: "POST", headers: { Authorization: `Bearer ${b.token}`, "Content-Type": "application/json" }, body: JSON.stringify(body), signal,
  })
  if (!res.ok) throw new Error((await res.json().catch(() => ({}))).error ?? res.statusText)
  return res
}

/** Gathers the facts and has the chosen model write the prose. */
export async function writeDesignDoc(diagram: Diagram, model: { provider: string; model: string; baseUrl: string }, currency: string, signal?: AbortSignal) {
  const res = await post("/assistant/doc", { provider: model.provider, model: model.model, base_url: model.baseUrl, currency, diagram }, signal)
  return (await res.json()) as DesignDoc
}

/** Renders the document in rubixd: md (zip), docx or html. image is a PNG as base64. */
export async function renderDesignDoc(doc: DesignDoc, format: "md" | "docx" | "html", name: string, image?: string): Promise<Blob> {
  return (await post("/docs/render", { format, name, doc, image })).blob()
}

export async function blobToBase64(b: Blob): Promise<string> {
  const bytes = new Uint8Array(await b.arrayBuffer())
  let s = ""
  for (let i = 0; i < bytes.length; i += 0x8000) s += String.fromCharCode(...bytes.subarray(i, i + 0x8000))
  return btoa(s)
}

/**
 * PDF: the desktop app prints the HTML in a hidden window; a plain browser
 * opens the print dialog on it (Save as PDF), so returns null.
 */
export async function toPDF(html: string): Promise<Blob | null> {
  if (window.rubix?.printPDF) {
    const bytes = await window.rubix.printPDF(html)
    return new Blob([new Uint8Array(bytes)], { type: "application/pdf" })
  }
  const frame = document.createElement("iframe")
  frame.style.cssText = "position:fixed;width:0;height:0;border:0;right:0;bottom:0"
  frame.srcdoc = html
  document.body.appendChild(frame)
  await new Promise((r) => (frame.onload = r))
  frame.contentWindow?.print()
  setTimeout(() => frame.remove(), 60_000)
  return null
}
