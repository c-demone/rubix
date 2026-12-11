# Azure icons

Rubix draws the official Microsoft Azure Architecture Icons in the corner of
every box. Without them it falls back to simple stand-in glyphs.

1. Download the icon set from Microsoft's "Azure icons" page and read its terms.
2. Copy the SVGs you need into this folder, unmodified.
3. Add `manifest.json` mapping Rubix icon kinds to file names:

```json
{
  "rg": "10007-icon-service-Resource-Groups.svg",
  "vnet": "10061-icon-service-Virtual-Networks.svg",
  "vm": "10021-icon-service-Virtual-Machine.svg"
}
```

Kinds: rg, vnet, subnet, nsg, vm, vmss, disk, lb, nat, rt, afw, bas, pe, dns, storage, fileshare, lustre, sql, keyvault, aks, appgw, id.
File names above are examples; use the names in the download you have.
