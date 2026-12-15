---
title: The brand packs
summary: One set of colours, fonts, header motif and logos for each organisation, kept in one repository, so that its static sites and apps look like one family.
status: live
contact: The platform's owner
decided-by: The platform's owner
weight: 7
lastmod: 2026-12-05
---

A brand pack holds one organisation's look: its colours, its heading font,
the pattern on its header band, its logo and its icon. Every static site and
app on Backbar takes its look from a pack rather than keeping its own
copy, so a change to a pack reaches each site and app at its next update,
and an organisation's handbook and its apps share the same header band.

The kit's repository, `backbar-dev/label`, holds starter and demonstration packs, the self-hosted
fonts and the status colours. An organisation keeps its own pack in a
repository of its own, which may be private, and names that repository
beside the pack. The kit's repositories need no change for a new pack.

| Pack | Organisation | Header motif | Heading font |
|---|---|---|---|
| `neutral` | None; a site or app shows this pack until it names another | Plain | The device's own system font |
| `example` | Example Organisation, a fictional organisation to copy from | Pinstripes, with a three-colour line beneath the band | Figtree |
| `sailcloth` | South Bay, a fictional club | Plain | Source Sans 3 |
| `chartroom` | South Bay | Plain | IBM Plex Sans |
| `helm` | South Bay | Plain | Atkinson Hyperlegible Next |
| `harbour-glass` | South Bay | Plain | Source Serif 4 |
| `drydock` | South Bay | Plain | Figtree |
| `atlas` | South Bay | Plain | Source Serif 4 |
| `backbar` | Backbar, its own identity and not a demonstration | Plain | Figtree |

Each language declares its own body and heading typefaces; see the
[language briefs](design-languages.md) and [design voice](design-voice.md).

## The pages

[Creating and improving a design](design-creation.md) provides routes for new apps,
new designs, global rule changes and feedback, with a common review cycle.
[Creating illustrations](illustration-creation.md) applies that cycle to the
distinct drawing languages and their SVG assets.

[Whole screens and interactions](whole-screen-references.md) connects each brief to reference applications and comparison exercises.

[What a pack holds](what-a-pack-holds.md) lists the files in a pack, the
colours each one sets, and the rules every pack must pass.
[Choosing a pack](choosing-a-pack.md) explains how a static site or an app
names its pack and the repository it comes from, and how a new version of
the pack reaches it.
[Adding a pack](adding-a-pack.md) sets out how an organisation starts a
pack repository of its own, and the rule on real logos.

The [static site template](../site-template/_index.md) and the
[app template](../app-template/_index.md) describe the sites and apps that
use the packs.
