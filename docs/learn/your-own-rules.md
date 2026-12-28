---
hide:
  - navigation
  - toc
lesson:
  number: 8
  track: check
  about: >-
    Add a rule of your own, and see Review use it on every diagram you open.
  card: Add one, then see it at work.
  picture: Review in Rubix showing findings from a rule pack someone wrote themselves
  files:
    - examples/training/lesson-08-exercise.rbx
    - examples/first-rule/5-cidr-within.yaml
  read:
    Your first rule: first-rule.md
    Writing rules: rules.md
---

# Your team's own rules

A company has a standard: **SSH only from the company network.** Here is a rule for it, already written.

## The steps

1. Download the **practice diagram** and the **finished rule**.
2. Open the diagram with **File › Open…**: three servers, each behind its own security group. The shield is green.
   As far as Rubix knows, all is well.
3. Open **Settings › Rule packs**, choose **Add pack…**, and pick the `.yaml` file.
4. The shield turns red. Click it: **nsg-partner** lets a supplier sign in from their own address. No built-in rule
   could know that breaks your company's standard. Yours does, and its source says **My first pack**.
5. Open the `.yaml` file in a text editor. Most of it is labels: a title, a severity, some advice. The rule
   itself is the part after `when`. If that's true, there's a problem.

## Your turn

Change `severity: error` to `severity: warning` in the file, and add the pack again. It no longer stops
a deploy, which is a gentler way to introduce a rule.

To write a rule from nothing, one step at a time and with the mistakes left in, follow
[Your first rule](../first-rule.md).
