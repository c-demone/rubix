// Draws the toy pieces and the template icons for docs/design-system.md, from the app's own code.
//   node scripts/docs-diagrams/pieces.mjs   (after npm install in frontend/)
import { mkdirSync, readdirSync, readFileSync, writeFileSync } from "node:fs"
import { createRequire } from "node:module"
import path from "node:path"
import { fileURLToPath, pathToFileURL } from "node:url"

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "../.."), out = path.join(root, "docs/assets/design")
const require = createRequire(path.join(root, "frontend/package.json"))
const { createServer } = await import(pathToFileURL(path.join(root, "frontend/node_modules/vite/dist/node/index.js")).href)
const { renderToStaticMarkup } = require("react-dom/server"), { createElement } = require("react")
const vite = await createServer({ root: path.join(root, "frontend"), server: { middlewareMode: true, ws: false }, appType: "custom", logLevel: "error" })
const { toySvg } = await vite.ssrLoadModule("/src/lib/toy.ts")
const { TemplateIcon } = await vite.ssrLoadModule("/src/components/templates/TemplateIcon.tsx")

// The dark theme's plates and lines, as templates.css has them.
const css = readFileSync(path.join(root, "frontend/src/components/templates/templates.css"), "utf8")
const vars = css.match(/\.rx-toy\{(--rg:[^}]*)\}/)[1], rules = css.split("\n").filter((l) => /^\.toy-/.test(l)).join("")
const style = `<style>svg{${vars}}${rules}text{font:500 13px Inter,system-ui,sans-serif;fill:#c8d4e0}</style>`

const one = (type, properties = {}) => toySvg({ resources: [{ id: "a", name: "a", type, properties }], edges: [] })
const PIECES = [
  ["Virtual machine", "compute.virtual_machine"], ["Scale set", "compute.scale_set"], ["Load balancer", "network.load_balancer"], ["NAT gateway", "network.nat_gateway"], ["Azure Firewall", "network.firewall"], ["Bastion", "network.bastion"],
  ["Company hub", "network.existing_vnet"], ["Hub with a firewall", "network.existing_vnet", { azure: { hub_firewall_ip: "10.0.1.4" } }], ["Virtual network", "network.vpc"], ["Subnet", "network.subnet"], ["Private endpoint", "network.private_endpoint"], ["Key Vault", "security.key_vault"],
  ["Managed disk", "storage.block"], ["Storage account", "storage.object"], ["File share", "storage.fileshare"], ["Managed Lustre", "storage.lustre"], ["Log Analytics", "management.log_analytics"], ["Managed identity", "identity.managed_identity"],
]
const sheet = (cells, w, h, cols, pic) => {
  const W = cols * w + 24, H = Math.ceil(cells.length / cols) * h + 24
  return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${W} ${H}" role="img">${style}<rect width="${W}" height="${H}" rx="18" fill="#10151d"/>${cells.map((c, i) => {
    const x = 12 + (i % cols) * w, y = 12 + Math.floor(i / cols) * h
    return `<g transform="translate(${x} ${y})">${pic(c)}<text x="${w / 2}" y="${h - 14}" text-anchor="middle">${c[0]}</text></g>`
  }).join("")}</svg>\n`
}
mkdirSync(out, { recursive: true })
writeFileSync(path.join(out, "toy-pieces.svg"), sheet(PIECES, 156, 150, 6, ([name, type, props]) => {
  const p = one(type, props)
  if (!p) throw new Error(`${name}: ${type} draws nothing`)
  const [x, y, w, h] = p.viewBox.split(" ").map(Number), k = Math.min(0.95, 128 / w, 108 / h)
  return `<g transform="translate(${78 - (x + w / 2) * k} ${64 - (y + h / 2) * k}) scale(${k})">${p.body}</g>`
}))
const dir = path.join(root, "backend/templates")
const order = ["network-starter", "small-business-web-app", "web-tier", "hpc-cluster", "secure-hpc-landing-zone", "cyclecloud", "deployer-role", "state-personal", "state-enterprise"]
const named = Object.fromEntries(readdirSync(dir).filter((f) => f.endsWith(".json")).map((f) => JSON.parse(readFileSync(path.join(dir, f), "utf8"))).map((t) => [t.id, t.name]))
const missing = Object.keys(named).filter((id) => !order.includes(id))
if (missing.length) throw new Error(`templates without a place on the sheet: ${missing}`)
writeFileSync(path.join(out, "template-icons.svg"), sheet([...order.map((id) => [named[id], id]), ["Your own templates", undefined]], 187, 132, 5, ([, id]) =>
  renderToStaticMarkup(createElement(TemplateIcon, { id, size: 84 })).replace("<svg ", '<svg x="51" y="10" ')))
await vite.close()
console.log("docs/assets/design/toy-pieces.svg, template-icons.svg")
process.exit(0)
