---
hide:
  - navigation
  - toc
lesson:
  number: 6
  track: design
  about: >-
    Describe what you need, see Rubix check the draft, then accept it or say no.
  card: Describe it, then check what it drew.
  picture: The Assistant beside the canvas in Rubix, with a proposed design waiting to be accepted
  read:
    Assistant: assistant.md
    What the Assistant sends: who-secures-what.md#what-the-assistant-sends
---

# Ask the Assistant

In demo mode a built-in assistant does this lesson, with no key and no cost. Outside it, set up your own model in
**Settings › Assistant**; its answers will differ from these.

## The steps

1. Start with a **Blank diagram**, and click the **sparkle** on the left to open the Assistant.
2. Ask: *"Build a small web app for my shop behind a load balancer."*
3. Watch the steps. Before you see a design, Rubix checks the draft: Review, and whether the right traffic gets
   through. The first draft had problems, so it was sent back and fixed.
4. The result is a **proposal**. The card on the canvas lists what it adds and changes, and what Review finds.
   Nothing has changed yet.
5. Click **Accept**. It's one edit, so one undo takes it all back. **Reject…** lets you say why.

## Your turn

Treat it like a colleague's work, and check it yourself. Open **Check connectivity…** from
[lesson 3](who-can-reach-what.md): can the internet reach the load balancer on 443? Can it reach a server
on 22?
