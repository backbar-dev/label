---
title: Adopting a style and learning from its use
summary: Ownership of organisation preferences, project choices and reports to Backbar.
weight: 7
lastmod: 2026-12-10
---

# Adopting a style and learning from its use

This is the proposed creation and feedback workflow for Gas and Block consumers.
The existing pack contract already supports organisation-owned repositories and
pinned app copies. Automatic style selection, preference capture and issue
creation are not implemented by this document or by the local showcase.

Start with [Creating and improving a design](design-creation.md) to choose among
the five entry routes and record review status. This page defines ownership,
consumer adoption and feedback destinations for those routes.

## Ownership

| Location | Commit or keep there | Keep elsewhere |
|---|---|---|
| Organisation's Label repository | Valid brand packs; permitted logos/fonts; appearance defaults supported by the existing contract; design intent, decisions and reviewed examples | App data, navigation destinations, permissions, secrets and generated copies from individual apps |
| Gas or Block project repository | Exact pack module/name/release reference using that template's existing settings; required vendored/generated assets; task-specific composition; documented local exceptions and their evidence | An edited fork of an upstream generated asset, or an organisation-wide preference hidden in one app |
| Individual user's device or account | Supported personal choices such as light/dark preference; respect browser accessibility preferences | Changes to the organisation's committed defaults or another user's settings |
| Backbar repositories | Shared principles, elements and patterns; consumer adapters; fixes and capability proposals with reproducible evidence | Private organisation content or an unreviewed local taste promoted into a universal rule |

An organisation can keep several packs: for example, an expressive member pack
and a compact staff pack sharing its identity. Choosing that family does not mean
that every app should have the same navigation or information density. Record
which defaults apply to which audience. Scope exceptions to the task that needs
them and record why; do not quietly change the organisation's defaults.

## Creating an app

1. Start from an existing organisation pack, a kit pack, or a description of the
   desired character. Recommend a supported starting point for the task; show a
   realistic example before asking for a visual decision. Do not expose every
   token as a mandatory setup question.
2. If the description calls for a custom pack, create a candidate in the
   organisation's repository. Use the existing pack fields and asset contract.
   Keep the source pack and release as provenance, plus a short design intent
   describing what is retained and what changes. This is an explicit fork, not
   a new runtime inheritance mechanism.
3. Record design rationale beside the pack, for example in `design/intent.md` and
   `design/decisions.md`. Those filenames are documentation conventions, not new
   required schema fields. Unknown keys remain errors in `brand.yaml`; do not
   invent preference fields the generator silently ignores.
4. Run pack checks, render supported task patterns, review realistic states and
   revise the design. Separate the owner's visual acceptance from implementation
   checks and independent review. A description becoming valid YAML does not
   make a finished style.
5. Pin the accepted pack release in the project through its existing Gas or Block
   workflow. Pin any shared UI release as well. Only claim a pattern is selectable
   when that template implements the selection. Show unsupported combinations
   explicitly instead of silently dropping preferences.

A kit pack may be used directly without creating a new organisation repository.
Create that repository when shared identity or preferences need an owner and a
release history. Keep shared UI assets pinned and generated; avoid a permanent
per-app CSS fork merely to remember an organisation's preferences.

## Turning feedback into a lasting decision

When someone says “we prefer this”, establish its scope from the task and context:
this person, this screen, this kind of app, or the whole organisation. Record the
narrowest supported scope, the reason and an example. Ask only when that scope
changes a meaningful outcome. A preference seen in one task is not automatically
a global default.

A recurring local exception is a candidate for a shared pack choice or upstream
capability, with evidence from its uses. Promotion still needs review. Avoid a
new public option for every isolated request. Organisation instructions should
point to their design record; project instructions should point to the chosen
pack and its local exceptions. Agents should read those records when doing UI
work, rather than rely on conversation memory or load a large style manual on
every unrelated task.

Updates to a shared pack produce a new release and consumer changes through the
normal update/review process. They must not restyle deployed apps silently. Keep
project pins, generated copies and the last accepted evidence so a visual update
can be compared and reverted.

## Reporting difficulties to Backbar

| Observation | First destination | When to raise it upstream |
|---|---|---|
| Wrong logo, palette or organisation preference | Organisation pack | A valid pack cannot express or apply a reusable requirement |
| A page needs a different grouping or workflow | Project | A missing common pattern appears across supported tasks |
| Focus, wrapping or state styling fails in a shared element | Label | A minimal example reproduces with supported tokens and markup |
| Gas or Block drops a supported pack choice, or generation fails | The consuming template/adapter | It reproduces with a valid pack and documented version |
| A contract rejects an intended legitimate pack | Label | The expected rule and the failing input can be stated precisely |
| Repeated agent confusion about ownership or setup | Relevant documentation/tool | The unclear step can be reproduced, ideally with a simpler default |
| Access, data isolation or authority fails | Relevant security component and its established private reporting route | Preserve the finding; do not mask it with a visual workaround or publish sensitive proof |

Prepare a reviewable issue draft containing component versions and pack source
revision, expected and actual behaviour, the smallest synthetic reproduction,
viewport/theme or browser details when relevant, and the observations already
made. Explain whether it is a defect, missing capability, unclear guidance or
intentional local variation. Check for an existing issue before proposing another.
Attach only information authorised for that destination: remove organisation
names, personal records, credentials and sensitive screenshots, and reproduce
with synthetic content. A public issue is not the default place for private
application evidence. Publishing a draft is a separate authorised action; this
workflow does not silently send telemetry or create issues.

Link the adopted fix back to the finding and test the consuming project again.
An upstream merge alone does not close a problem in an app that still uses the
old dependency. Keep unverified and unsupported cases visible in the trial record.
