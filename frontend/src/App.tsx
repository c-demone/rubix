import { useEffect, useMemo, useRef } from "react"
import { Background, BackgroundVariant, Controls, ReactFlow, ReactFlowProvider, useReactFlow, type Edge, type Node } from "@xyflow/react"
import type { ResourceData } from "./components/canvas/nodes"
import { nodeTypes } from "./components/canvas/nodeTypes"
import type { IconKind } from "./components/canvas/iconKinds"
import { DeployDock } from "./components/deploy/DeployDock"
import { RubixMark } from "./components/brand/RubixMark"
import { useDeploy } from "./state/deploy"
import { playMockRun } from "./dev/mockRun"
import type { Action } from "./lib/events"
import type { Target } from "./types/ir"

// Sample diagram. In the real app this comes from the diagram store.
const box = (id: string, kind: IconKind, name: string, subtitle: string, x: number, y: number, w: number, h: number, parent?: string): Node<ResourceData> => ({
  id, type: "container", position: { x, y }, style: { width: w, height: h }, data: { kind, name, subtitle },
  ...(parent ? { parentId: parent, extent: "parent" as const } : {}),
})
const leaf = (id: string, kind: IconKind, name: string, subtitle: string, x: number, y: number, parent: string): Node<ResourceData> => ({
  id, type: "resource", position: { x, y }, parentId: parent, extent: "parent", data: { kind, name, subtitle },
})

const nodes: Node<ResourceData>[] = [
  box("rg", "rg", "rg-hpc-dev", "canadacentral", 0, 0, 860, 480),
  box("vnet", "vnet", "vnet-hub", "10.0.0.0/16", 20, 50, 820, 410, "rg"),
  box("snet-c", "subnet", "snet-compute", "10.0.1.0/24", 20, 50, 470, 340, "vnet"),
  box("snet-d", "subnet", "snet-data", "10.0.2.0/24", 520, 50, 270, 340, "vnet"),
  leaf("lb", "lb", "lb-front", "Standard", 24, 60, "snet-c"),
  leaf("vm1", "vm", "vm-login", "D2s_v5", 200, 60, "snet-c"),
  leaf("vm2", "vm", "vm-worker", "F16s_v2", 200, 180, "snet-c"),
  leaf("nsg", "nsg", "nsg-compute", "Network security group", 300, 260, "snet-c"),
  leaf("disk", "disk", "disk-scratch", "1024 GB · Premium", 24, 180, "snet-c"),
  leaf("sql", "sql", "sql-meta", "S1 (20 DTU)", 55, 70, "snet-d"),
  leaf("kv", "keyvault", "kv-secrets", "standard", 55, 190, "snet-d"),
]
const edges: Edge[] = [
  { id: "e1", source: "lb", target: "vm1", label: "routes_to" },
  { id: "e2", source: "lb", target: "vm2", label: "routes_to" },
  { id: "e3", source: "vm2", target: "disk", label: "mounts" },
  { id: "e4", source: "vm1", target: "nsg", label: "protected_by" },
  { id: "e5", source: "vm1", target: "sql", label: "reads_from", style: { strokeDasharray: "4 3" } },
]
const addrs: Record<string, string> = {
  rg: "azurerm_resource_group.rg_hpc_dev", vnet: "azurerm_virtual_network.vnet_hub", "snet-c": "azurerm_subnet.snet_compute",
  "snet-d": "azurerm_subnet.snet_data", lb: "azurerm_lb.lb_front", vm1: "azurerm_linux_virtual_machine.vm_login",
  vm2: "azurerm_linux_virtual_machine.vm_worker", nsg: "azurerm_network_security_group.nsg_compute",
  disk: "azurerm_managed_disk.disk_scratch", sql: "azurerm_mssql_database.sql_meta", kv: "azurerm_key_vault.kv_secrets",
}
const target: Target = { tenant: "3f1c5d2e-aaaa-4b1c-9d2e-7a9d20c1a9d2", scope: "8a77c0de-1111-4f00-a1b2-9c3d41be41be" }

/** Re-fits the diagram whenever the dock opens or closes and the canvas resizes. */
function FitOnResize({ open }: { open: boolean }) {
  const { fitView } = useReactFlow()
  useEffect(() => {
    const t = setTimeout(() => fitView({ padding: 0.1, duration: 300 }), 60)
    return () => clearTimeout(t)
  }, [open, fitView])
  return null
}

export default function App() {
  const stop = useRef<() => void>(() => {})
  const { open, active } = useDeploy()
  const list = useMemo(() => Object.entries(addrs).map(([id, addr]) => ({ id, addr })), [])

  const run = (a: Action) => {
    stop.current()
    stop.current = playMockRun(a, list)
  }
  const cancel = () => { stop.current(); useDeploy.setState({ active: false, ended: true, error: "cancelled" }) }

  return (
    <div className="rx-app">
      <header className="rx-top">
        <div className="rx-brand"><RubixMark size={26} />RUBIX</div>
        <span className="rx-chip" style={{ ["--c" as string]: "var(--azure-light)" }}>Azure</span>
        <b style={{ color: "var(--text-bright)" }}>hpc-dev.ir.json</b>
        <span className="sp" />
        <span style={{ color: "var(--text-dim)" }}>est.</span><span className="rx-cost">$993</span><span style={{ color: "var(--text-dim)" }}>/mo</span>
        <button className="rx-btn plan" disabled={active} onClick={() => run("plan")}>Plan</button>
        <button className="rx-btn apply" disabled={active} onClick={() => run("apply")}>Apply</button>
        <button className="rx-btn destroy" disabled={active} onClick={() => run("destroy")}>Destroy</button>
      </header>
      <main className="rx-canvas">
        <ReactFlowProvider>
        <ReactFlow nodes={nodes} edges={edges} nodeTypes={nodeTypes} fitView fitViewOptions={{ padding: 0.12 }}
          nodesConnectable={false} proOptions={{ hideAttribution: true }}>
          <Background variant={BackgroundVariant.Dots} gap={22} size={1} color="var(--border)" />
          <Controls showInteractive={false} />
          <FitOnResize open={open} />
        </ReactFlow>
        </ReactFlowProvider>
      </main>
      {open && <div className="rx-dockslot"><DeployDock target={target} estimatedMonthly="$993" onCancel={cancel} /></div>}
    </div>
  )
}
