// SPDX-License-Identifier: AGPL-3.0-only
#import "../../theme.typ": *

#procedure("R17", [Look, feel and interaction],
  materials: [Demo mode in Chrome (`make demo` with the Vite dev server) and the app from `make app`; the axe DevTools extension; the HPC cluster template; five people for the last step. About two hours alone, then 40 minutes a person.],
  lab([Go through the 14 screens in order: start, canvas, inspector, Review, Assistant, toolbox, target picker, a deploy running, a deploy finished, Destroy, Deployments, Costs, Connections, Settings. On each, ask the ten questions from section 5.],
    see: [A plain yes to each; anything that made you pause is an issue, even if you worked it out.],
    record: [Screen, principle, what happened, and its weight.]),
  lab([Run axe DevTools on each screen, in dark and in light.],
    see: [No critical or serious problems. Contrast at least 4.5 to 1 for text, 3 to 1 for large text and icons.],
    record: [Every finding, with the two colours for a contrast problem.]),
  lab([Put the mouse away. From a blank diagram, add a network, a subnet and a VM, name it, open Review, then Plan.],
    see: [Every step possible; the focus ring always visible, on canvas boxes too; focus never lost or trapped; Esc closes what's in front.]),
  lab([Turn on Reduce Motion in macOS, then zoom the page to 200%. Turn on greyscale in the display settings and look at Review, a failed deploy and the canvas.],
    see: [Nothing loops; nothing is cut off or overlaps; every state still readable without colour.]),
  lab([Make each mistake on purpose: Deploy with an error, Destroy with the wrong name, close with unsaved changes, unplug the network during a price lookup, stop `rubixd`.],
    see: [Each one is stopped or explained, says what to do next, and loses no work.]),
  lab([With each person: (1) start from a template and say what it would cost; (2) add a VM that only the login node can reach; (3) fix everything Review reports; (4) deploy, then find what was deployed; (5) undo a change and destroy the diagram. Then the ten questionnaire statements.],
    see: [At least four of five finish each task without help.],
    record: [Time, help given, wrong turns, a quote, and the score out of 100.]),
)
