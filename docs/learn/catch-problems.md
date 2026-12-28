---
hide:
  - navigation
  - toc
lesson:
  number: 4
  track: check
  about: >-
    Someone opens a server "just for a minute". See Rubix catch it before anything reaches Azure.
  card: Review, one-click fixes and the cost.
  picture: Review in Rubix explaining an open SSH port, with the path from the internet to the server
  files:
    - examples/training/lesson-04-exercise.rbx
  read:
    Review: review.md
    Costs and budgets: costs.md
    Your first rule: first-rule.md
---

# Catch problems early

## The steps

1. Open the **Web tier** template. The shield in the top bar is green: there's nothing to fix.
2. Double-click **vm-web-1** and tick **Public IP address**. The shield turns yellow. That's a warning: worth
   a look, but it won't stop you.
3. Click **nsg-app** on the subnet and add a rule: name `ssh`, ports `22`, from `0.0.0.0/0`. Now it's red. Red
   is an error, and Rubix won't plan or deploy until it's fixed.
4. Click the shield. The finding says what's wrong and what to do, and shows the way in, from the internet to
   the server.
5. Click **Fix** on the red one. Rubix narrows the rule so that only your own network can use it. It's an
   ordinary edit, so you can undo it.
6. Click **Fix** on the public IP address. The shield is green again.
7. Click the monthly amount, then **Set budget**. If the design goes over, Rubix says so here and in Review.

The blue findings that are left are only information. These say people can reach the website, which is the point
of it.

## Your turn

Download the **practice diagram** and open it with **File › Open…**. It has three problems. Can you get the
shield back to green?

??? success "How"

    Every one of them has a **Fix**: open Review and work down the list. Three clicks do it. Before each one,
    read why it matters.
