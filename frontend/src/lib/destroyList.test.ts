import { describe, expect, it } from "vitest"
import { groupDestroy, typeLabel } from "./destroyList"

describe("destroy preview", () => {
  it("names types for people", () => {
    expect(typeLabel("azurerm_storage_account")).toBe("Storage account")
    expect(typeLabel("azurerm_lb")).toBe("Load balancer")
    expect(typeLabel("time_sleep")).toBe("Sleep")
  })

  it("puts what holds data first, then one row per box grouped by kind", () => {
    const names: Record<string, string> = { st: "stdata", vm: "vm-web", lb: "lb-web" }
    const g = groupDestroy([
      { addr: "azurerm_storage_account.stdata", type: "azurerm_storage_account", node_id: "st", data: true },
      { addr: "azurerm_linux_virtual_machine.vm_web", type: "azurerm_linux_virtual_machine", node_id: "vm" },
      { addr: "azurerm_network_interface.vm_web_nic", type: "azurerm_network_interface", node_id: "vm" },
      { addr: "azurerm_lb.lb_web", type: "azurerm_lb", node_id: "lb" },
      { addr: "azurerm_lb_probe.lb_web_probe", type: "azurerm_lb_probe", node_id: "lb" },
      { addr: "azurerm_lb_rule.lb_web_rule", type: "azurerm_lb_rule", node_id: "lb" },
      { addr: "time_sleep.wait", type: "time_sleep" },
      { addr: "azurerm_role_assignment.vm_stdata", type: "azurerm_role_assignment", node_id: "st" },
    ], (id) => names[id])
    expect(g.data).toEqual([{ addr: "azurerm_storage_account.stdata", label: "stdata (storage account)", parts: 1 }])
    expect(g.rest.map((x) => x.title)).toEqual(["Linux virtual machine", "Load balancer", "Other"])
    expect(g.rest[0].rows).toEqual([{ addr: "azurerm_linux_virtual_machine.vm_web", label: "vm-web", parts: 1 }])
    expect(g.rest[1].rows[0]).toMatchObject({ label: "lb-web", parts: 2 })
    expect(g.rest[2].rows[0].label).toBe("time_sleep.wait")
  })
})
