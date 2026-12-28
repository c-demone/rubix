---
hide:
  - navigation
  - toc
lesson:
  number: 3
  track: design
  about: >-
    Ask whether traffic gets from one box to another, see the rule that decided it, and change the answer.
  card: Security groups, and checking a path.
  picture: Check connectivity in Rubix, with the path from the internet through the load balancer to a server drawn on the canvas
  read:
    Check connectivity: network-model.md#check-connectivity-from-the-canvas
    Network security group rules: networking.md#network-security-group-rules
---

# Who can reach what

## The steps

1. Open the **Web tier** template: a load balancer in front of two web servers.
2. Right-click **vm-web-1** and choose **Check connectivity…**.
3. Set **From** to **The internet**, **To** to **lb-web** and the port to `80`, and click **Check**. It gets
   through. The path is drawn on the canvas, with the rule that allowed it.
4. Now try **The internet** to **vm-web-1** on port `22`. It's blocked: the load balancer only forwards port 80.
5. Next, **vm-web-1** to **vm-web-2** on port `22`. This one gets through, and the rule is one you never
   wrote: *AllowVnetInBound*. Azure lets everything inside a network talk to everything else, unless you say no.
6. Say no. Click **nsg-app** on the subnet, then **+ Add rule** under *Inbound rules*. Name it `no-ssh`, set
   **Deny**, ports `22`, from `0.0.0.0/0`.
7. The line turns red as you finish. Rubix checks the path again after every change.

## Your turn

Let one server in again. Add an **Allow** rule for port `22` with a **lower** priority number than `no-ssh`.
Azure reads the rules from the lowest number up, and stops at the first match.

??? success "One answer"

    Give `no-ssh` the priority `200`, then add `ssh-inside`: **Allow**, ports `22`, from the network's range
    (`10.30.0.0/16`), priority `190`. The line is green again.
