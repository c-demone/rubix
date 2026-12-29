---
hide:
  - navigation
  - toc
lesson:
  number: 8
  track: check
  about: >-
    Write one of your company's standards as a rule, test it, add it, and see Review use it on every diagram you open.
  card: Write one, test it, add it.
  picture: Review in Rubix showing a finding from a rule someone wrote themselves
  files:
    - examples/training/lesson-08-exercise.rbx
    - examples/training/ssh-from-office.yaml
  read:
    Your first rule: first-rule.md
    Writing rules: rules.md
    The functions a rule can use: rules.md#functions
---

# Your team's own rules

A company has a standard: **people may only sign in to servers from the company network.** Its addresses all start with
10, written `10.0.0.0/8`. You'll write that down as a rule.

## The steps

**See the problem**

1. Download the **practice diagram** and open it with **File › Open…**. There are three servers, each behind its own
   security group. The shield is green: as far as Rubix knows, all is well.

**Write the rule**

2. Open any text editor and save a new file as `ssh-from-office.yaml`. Keep it wherever you like. A folder your team
   shares, or a Git repository, is a good place.
3. Type this in:

    ```yaml title="ssh-from-office.yaml"
    --8<-- "examples/training/ssh-from-office.yaml"
    ```

    | Part | What it says |
    |---|---|
    | `name`, `version` | What the pack is called. A pack is one file, with one rule or many |
    | `id`, `title` | The rule's own name. Start the `id` with something of yours, such as `our.` |
    | `severity` | `error` stops Plan and Deploy. `warning` and `info` don't |
    | `applies_to` | Which boxes to look at |
    | `when` | The problem. If it's true for a box, you get a finding |
    | `message`, `hint` | What people read, and what to do about it. `{name}` is the box's name |

    Read `when` like this: there are incoming rules, **and** one of them is for port 22 **and** comes from an address that
    isn't inside `10.0.0.0/8`. `cidr_within` is one of the [functions](../rules.md#functions) that come with Rubix.

**Test it**

4. `rubixd`, the program behind the app, can check a rule against a diagram. Open a terminal in the folder with both files.
   On a Mac:

    ```console
    $ /Applications/Rubix.app/Contents/Resources/rubixd rules check ssh-from-office.yaml lesson-08-exercise.rbx
    Our rules 1.0: 1 rule loads
    lesson-08-exercise.rbx: error our.ssh-from-office: nsg-partner lets people sign in from outside the company
    ```

    It finds the one it should, and leaves the other two alone. You can skip this step: Rubix also checks a rule when you
    add it.

**Add it**

5. Open **Settings › Rule packs** and choose **Add pack…**. Your computer asks for a file: go to your folder and pick
   `ssh-from-office.yaml`. Only `.yaml` files, and `.zip` files with one inside, can be picked.
6. Rubix reads the file first. If there's a mistake, it says where, and doesn't add it. Try it: change `cidr_within` to
   `cidr_witin`, save, and add it again.
7. If the rule is fine, Rubix keeps **its own copy**. So when you change your file later, add it again.

**See it work**

8. Close Settings. The shield is red. Click it: **nsg-partner** lets a supplier sign in from their own address. No built-in
   rule could know that breaks your company's standard. Yours does, and its source says **Our rules**.

## Your turn

Change `severity: error` to `severity: warning` in your file, and add it again. It no longer stops a deploy, which is a
gentler way to introduce a rule.

This rule is short, and there are other ways to open port 22, such as a range of ports. [Your first rule](../first-rule.md)
builds one that catches them all, one step at a time and with the mistakes left in. To give a rule to everyone in the
company, see [Guardrails for your company](../guardrails.md).
