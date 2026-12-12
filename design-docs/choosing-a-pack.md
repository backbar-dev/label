---
title: Choosing a pack
summary: How a static site or an app names its pack and the repository it comes from, what happens when either is wrong, and how a new version of the pack reaches it.
weight: 2
lastmod: 2026-12-05
---

A site or an app names its pack once, in its own settings, with two
values: the pack's name, and the Go module that holds it. The kit's packs
come from `github.com/backbar-dev/label`, and an organisation's own
pack comes from its own repository. Neither a site nor an app copies an
organisation's logo or colours into its own code.

## A static site

A site made from the [static site template](../site-template/_index.md)
names its pack with `brand` in its `site.yaml`:

```yaml
brand:
  name: neutral
  module: github.com/backbar-dev/label
```

A new site starts with the neutral pack. `make access` adds the pack's
module to the site's `hugo.toml`, and `make brands` copies the module into
the site's `_vendor/` folder. The server that builds the site therefore
needs neither Go nor a network connection, and needs no access to a
private pack repository. `make check` stops with a message that names the
command to run when the module is not imported, not copied, or does not
hold the named pack.

The site draws its header band from the pack, and can mark each section with
one of the pack's section colours.

## An app

An app made from the [app template](../app-template/_index.md) names its
pack with `pack` in its `brand/brand.yaml`, with the release to copy:

```yaml
pack:
  name: neutral
  module: github.com/backbar-dev/label
  version: v0.2.0
```

When the name is empty, the app uses its own five-colour palette instead.
`make pack` copies the named release of the pack into `brand/pack/` and
checks it against the contract. `make generate` then writes the app's
stylesheet from the copy and copies the pack's heading font into the app.
The app's tests fail if the copy does not match the setting or has been
edited by hand, and its checks fail if the stylesheet differs from a fresh
generation, so the author commits all three. The app's builds read only the
copy, so they need no access to a private pack repository.

## When a pack changes

A change to a pack reaches a site or app only through a new tagged release
of the pack's repository. Renovate, the bot that proposes dependency
updates, then opens a pull request in each site and app that uses the pack,
provided it can read the pack's repository. Once someone merges that pull
request, a site refreshes its copy with `make brands`, and an app with
`make pack` and `make generate`. Each site or app therefore changes its look
only when its own repository records the change.
