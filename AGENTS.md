# Working in Label

Use the [Backbar engineering handbook](https://github.com/backbar-dev/engineering) for shared practices. If available, run `backbar guide label`. Follow this repository’s checks and release rules.

This repository is Label, the component of Backbar that holds appearance only.
[How it fits together](https://github.com/backbar-dev/machine/blob/main/design-docs/how-it-fits-together.md) shows where Label sits among Backbar's other
components.

The [Backbar charter](https://github.com/backbar-dev/machine/blob/main/docs/charter.md) sets out the principles that every change keeps, and says which changes an agent decides alone, which need an independent review and which need the owner's approval.

[Writing for Backbar](https://github.com/backbar-dev/machine/blob/main/docs/writing.md) says how every document, rule and message is worded. Read it before writing prose that a person will read.

For repeat builds, follow the [assembly and comparison plan](design-docs/assembly-plan.md).

For a list and editor, [start from the working example](examples/records/README.md).
If the host already supplies the page and data, change just `fields.html`.
Choose the layout around the evidence someone needs. Compare [the print gallery](examples/collection/README.md)
with [a sound check](examples/readings/README.md). Keep the project design separate from the field list.
For other tasks, [choose a record flow](design-docs/record-flows.md).

For interactive Backbar examples, use the app’s pinned HTMX and Alpine CSP.
Start with ordinary links and forms. Use HTMX for server updates and Alpine
CSP for local state such as an open editor. Keep each value under one
owner. Avoid a second framework or a custom renderer that replaces those
flows. Keep scripts in the app. Test the [return path](design-docs/record-flows.md)
after a real response and with scripts off. Before presenting an interactive
build, [verify the first edit](cmd/showcase/README.md#check-an-in-place-edit).
Serve the pinned files and load them in the page. A working ordinary
link can hide a missing script.

For design work, start with [Creating and improving a design](design-docs/design-creation.md).
Read the chosen pack's brief and existing project decisions, then use the relevant
review guidance linked there. For artwork, also use
[Creating illustrations](design-docs/illustration-creation.md). Keep implementation,
checks, visual acceptance and adoption distinct in progress reports.

Use the [whole-screen studies](design-docs/whole-screen-references.md) for the chosen task and its return path.
