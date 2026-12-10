import type { DestroyItem } from "./events"

/** A readable name for a Terraform type: azurerm_storage_account → "Storage account". */
export function typeLabel(t: string): string {
  const special: Record<string, string> = {
    azurerm_lb: "Load balancer", azurerm_lb_rule: "Load balancer rule", azurerm_lb_probe: "Load balancer probe",
    azurerm_lb_backend_address_pool: "Load balancer pool", azurerm_vpc: "Virtual network",
  }
  if (special[t]) return special[t]
  const s = t.replace(/^(azurerm|azuread|aws|google|random|time)_/, "").replace(/_/g, " ")
  return s.charAt(0).toUpperCase() + s.slice(1)
}

export interface DestroyRow { addr: string; label: string; parts?: number }
export interface DestroyGroup { title: string; rows: DestroyRow[] }

const tfName = (name: string) => name.replace(/[^A-Za-z0-9_]/g, "_")

/**
 * The destroy preview as the dialog shows it. What holds data comes first,
 * one row each. The rest is one row per diagram box (a load balancer's pool,
 * probe and rule count as its parts), grouped by the box's kind; anything
 * Terraform made that no box owns is listed by address under "Other".
 */
export function groupDestroy(items: DestroyItem[], boxName: (id: string) => string | undefined): { data: DestroyRow[]; rest: DestroyGroup[] } {
  const data: DestroyRow[] = []
  const dataRow = new Map<string, DestroyRow>() // a box whose own resource holds data → its row
  for (const i of items.filter((x) => x.data)) {
    const box = i.node_id ? boxName(i.node_id) : undefined
    const own = !!box && i.addr.endsWith("." + tfName(box))
    const kind = typeLabel(i.type).toLowerCase()
    const row: DestroyRow = { addr: i.addr, label: `${box && own ? box : box ? `${box} · ${kind}` : i.addr} (${kind})` }
    if (own) dataRow.set(i.node_id!, row)
    data.push(row)
  }
  const byBox = new Map<string, DestroyItem[]>()
  const other: DestroyRow[] = []
  for (const it of items.filter((i) => !i.data)) {
    const box = it.node_id ? boxName(it.node_id) : undefined
    if (!it.node_id || !box) { other.push({ addr: it.addr, label: it.addr }); continue }
    const dr = dataRow.get(it.node_id)
    if (dr) { dr.parts = (dr.parts ?? 0) + 1; continue } // a part of a box listed under data
    byBox.set(it.node_id, [...(byBox.get(it.node_id) ?? []), it])
  }
  const groups = new Map<string, DestroyRow[]>()
  for (const [id, its] of byBox) {
    const box = boxName(id)!
    const main = its.find((i) => i.addr.endsWith("." + tfName(box))) ?? its[0]
    const title = typeLabel(main.type)
    groups.set(title, [...(groups.get(title) ?? []), { addr: main.addr, label: box, parts: its.length > 1 ? its.length - 1 : undefined }])
  }
  const rest = [...groups].map(([title, rows]) => ({ title, rows }))
  if (other.length) rest.push({ title: "Other", rows: other })
  return { data, rest }
}
