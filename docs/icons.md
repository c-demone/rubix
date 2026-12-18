# Azure icons

Rubix draws its own line glyphs for every resource. To use Microsoft's official Azure
Architecture Icons instead, get the icon pack once from **Settings › Appearance**. Rubix never
ships the icons: Microsoft's terms allow them in architecture diagrams, training material
and documentation, not in someone else's installer, so the pack comes from Microsoft to
your computer, on your request.

## Download

1. **Settings › Appearance › Download Azure icons.**
2. Read the terms note (the link opens Microsoft's icons page) and choose **Continue**.
3. Rubix finds the current pack's link on Microsoft's icons page, downloads it (through
   your `HTTPS_PROXY` if you have one), keeps only the icons it draws, and switches the
   **Azure** icon set on.

If Microsoft's page can't be read or has changed, Rubix uses the last pack link it knew.

## Import from a file

On a machine that can't reach Microsoft, download `Azure_Public_Service_Icons_V*.zip`
from the [Azure icons page](https://learn.microsoft.com/en-us/azure/architecture/icons/)
elsewhere, copy it over, and use **Import from file…**. The zip must contain the SVGs; the
folder layout doesn't matter.

## Update and remove

**Check for update** compares your pack's version with the one Microsoft links now;
**Download again** installs the newer one. **Remove** deletes the pack and Rubix goes back
to its glyphs.

## What you'll see

Icons are scaled evenly and otherwise untouched. A resource with no match in the pack
(Rubix lists them after installing) keeps Rubix's glyph. The pack lives in the Rubix data
folder under `icons/azure`.
