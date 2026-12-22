// SPDX-License-Identifier: AGPL-3.0-only
#import "../../theme.typ": *

#procedure("R2", [Drawing on the canvas],
  materials: [Demo mode: the app from `make app`, with the target set to *Demo (simulated)* (or `make demo` with the Vite dev server); the HPC cluster template; a diagram of 40 resources or more; draw.io; internet for the icon pack. About two hours, in light and in dark.],
  lab([Open the HPC cluster template. Work through selecting and moving: click, double-click, Enter, selection box, Shift-click, ⌘A, the multi-select bar.],
    see: [The inspector follows the selection and closes on an empty click; Move to, Duplicate and Delete act on everything selected.]),
  lab([Resize and fit containers, drag boxes between containers, and connect lines from each edge. Try an invalid drop, such as a VM into a resource group.],
    see: [Lines float to the facing side; an invalid drop snaps back and says why.]),
  lab([Open the VM size picker and an old diagram with t-shirt sizes. Click each NSG and route-table badge; switch Settings › Line labels between ports, names and none.],
    see: [Sizes with vCPU, memory, GPU and price; old sizes mapped; badges open their resource; labels change at once.]),
  lab([Open the 40-resource diagram, then a small one; open `?showcase=loader`. Turn category colours on and off.],
    see: [The loader only on the big diagram; the colour chip shows only categories in use and never covers a box.]),
  lab([Download the Azure icon pack, check for an update, remove it, then import it from the zip. Restart Rubix.],
    see: [Microsoft's icons on boxes and toolbox, glyphs for the rest; the pack survives the restart; a random file is refused.],
    record: [Any resource kind listed with no matching icon.]),
  lab([Export PNG and SVG (light, dark, legend, icons on and off) and draw.io. Rename one box to `a & <b>` first. Open the draw.io file in draw.io.],
    see: [Pictures match the canvas and show the name correctly; in draw.io, moving a VNet moves its boxes.]),
  lab([Once the v0.9 UI changes are in: open Inspector, Review and Assistant together; narrow a subnet until its badges must shrink; set the window to 1440 px wide with a long target name; open the dock for the terminal only.],
    see: [One right-side panel with three tabs; badges become icons with the name on hover; the top bar stays on one line; the dock shows no step list.],
    record: [A screenshot of each in light and dark, for the issue log if anything overflows.]),
)
