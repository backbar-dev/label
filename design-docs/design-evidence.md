---
title: Design evidence
summary: Published guidance and research informing Label, with the limits of each source.
weight: 6
lastmod: 2026-12-10
---

# Design evidence

Reviewed 10 December 2026. These sources inform decisions; they do not require
adopting another system's code, branding or dependencies. The application column
records Label's interpretation. No source validates the complete Backbar design.

| Source | Evidence type and contribution | Application and limit |
|---|---|---|
| [GOV.UK Design System](https://design-system.service.gov.uk/) and [patterns](https://design-system.service.gov.uk/patterns/) | Published practice separating styles, reusable components and task patterns | Separate common elements from page composition; its public-service identity is not a Label pack specification. |
| [GOV.UK contribution criteria](https://design-system.service.gov.uk/community/contribution-criteria/) | Governance guidance: useful, unique proposals; usable, consistent and versatile implementations | Require a concrete need and an independent example before generalising. This is practice guidance, not an experiment establishing our architecture. |
| [Adobe Spectrum design tokens](https://spectrum.adobe.com/foundations/design-data) | Published architecture for reusable decisions, semantic tokens and platform adaptation | Keep purpose-based tokens distinct from raw values and implementation choices. Keep Label's current CSS and Go tools; no token framework is required. |
| [IBM Carbon spacing](https://www.carbondesignsystem.com/building-blocks/foundations/spacing/overview) | Published design-system practice for a consistent spacing system | Use a shared scale and intentional grouping. Label's particular values remain conventions to assess in context. |
| [NN/g proximity guidance](https://www.nngroup.com/articles/gestalt-proximity/) | Practitioner explanation of perceptual grouping, including responsive examples | Check that related labels, values and actions stay close when columns stack. This article does not establish an ideal pixel distance. |
| [Rosenholtz, Li and Nakano, Measuring visual clutter (2007)](https://pubmed.ncbi.nlm.nih.gov/18217832/), DOI 10.1167/7.2.17 | Peer-reviewed visual-perception research; the abstract reports that its clutter measures correlate with visual-search performance | Motivates checking grouping and visual search difficulty. We consulted the abstract; this is not a direct study of Backbar dashboards and supplies no optimal padding or density for them. |
| [W3C: understanding reflow](https://www.w3.org/WAI/WCAG22/Understanding/reflow) | Informative explanation of WCAG SC 1.4.10, including 320 CSS-pixel width and exceptions for necessary two-dimensional layout | Exercise page reflow and locally scrolling tables. A no-overflow assertion alone cannot establish conformance. |
| [W3C: understanding text spacing](https://www.w3.org/WAI/WCAG22/Understanding/text-spacing.html) | Informative explanation of WCAG SC 1.4.12 and its user-override values | Test resilience to changed text spacing. Do not mistake those values for mandatory author defaults. |

Material layout, Apple's materials guidance and Grafana's dashboard guidance also
informed the initial engineering preview; links remain in [its guide](../ui/README.md).
They are design references, not evidence that a particular Backbar implementation
is faster, easier to use or accessible.

## Evidence still needed

Monitor's visual checks establish behaviour for specific synthetic fixtures and
viewports. They do not establish usability for club staff, members, people using
assistive technology or low-cost devices. The next showcase trial should preserve
realistic failure and missing-data examples, then observe representative tasks.
Measure task completion, mistakes and points of confusion; compare alternatives
when a claim of improvement depends on the comparison. Keep that record with the
trial, and promote only the resulting general lesson into shared guidance.

## Distinct languages and the owner's “AI feel” criterion

The owner found the first six-pack page insufficiently distinctive. The next
iteration follows [six explicit language briefs](design-languages.md), with
composition and task cues as well as tokens. The criterion is a design judgement,
not a reliable test of whether an author used AI.

| Source | Supported finding or practice | Application and limit |
|---|---|---|
| [Wadinambiarachchi et al., CHI 2024](https://doi.org/10.1145/3613904.3642919) | In a 60-participant visual ideation experiment, AI image assistance increased fixation on an initial example relative to the comparison conditions | Develop independent composition sketches before polishing a common example. The experiment was not a study of generated web apps or these models. |
| [Anderson, Shah and Kreminski, C&C 2024](https://arxiv.org/abs/2402.01536) | A 36-participant study found ideas from different ChatGPT users less semantically distinct than those from users of an alternative creativity support tool | Compare the collection's diversity, not just the apparent quality of each result. Semantic idea diversity does not measure the look of a UI. |
| [Doshi and Hauser, Science Advances 2024](https://pmc.ncbi.nlm.nih.gov/articles/PMC11244532/) | AI-assisted short stories received better creativity ratings in the studied conditions, while stories became more similar across writers | Good individual polish can coexist with a repetitive collection. This writing experiment does not prove a universal visual “AI aesthetic”. |
| [How AI Ideas Affect the Creativity, Diversity, and Evolution of Human Ideas, CI 2025](https://doi.org/10.1145/3715928.3737481) | In a dynamic brainstorming experiment with over 800 participants, high AI exposure increased collective diversity without improving individual idea creativity | Homogenisation is not inevitable. Effects depend on the task and how examples circulate; do not cherry-pick only convergence findings. |
| [Jahanian, Keshvari and Rosenholtz, 2018](https://link.springer.com/article/10.1186/s41235-018-0099-2) | After 120ms website exposure, ten-category recognition averaged 47%, and 43% with scrambled text; chance was 10%. Response time was not limited | Test whether composition signals app purpose. These familiar website categories do not establish a recognition target for our novel packs. |
| [Tuch et al., 2012](https://research.google/pubs/the-role-of-visual-complexity-and-prototypicality-regarding-first-impression-of-websites-working-towards-understanding-aesthetic-judgments/) | Complexity and resemblance to category prototypes influenced rapid aesthetic ratings of website screenshots | Use familiar task structures within distinctive languages. Appeal is not functional recognition, usability or proof of authorship. |
| [Reinecke and Gajos, CHI 2014](https://eecs.harvard.edu/~kgajos/papers/2014/reinecke14visual.shtml) | About 40,000 participants contributed 2.4 million ratings; preferred colourfulness and complexity varied | Test each direction with its intended audience. A collection-wide beauty score would hide differences and is not task-performance evidence. |
| [IBM Design Language principles](https://www.ibm.com/design/language/philosophy/principles/) | Published design practice connecting a coherent identity with purposeful craft | Use a small set of principles to explain multiple choices, rather than inventing an effect for each component. This is a precedent, not causal research. |
| [Google's Material expressive research account](https://design.google/library/expressive-material-design-google-research) | Google's published account describes iteration across size, shape, colour and other visual decisions to explore expressive experiences | Explore several coordinated dimensions. Treat reported outcomes as vendor research in its tested context, not evidence that our more expressive pack is easier to use. |
| [Pentagram: The Public Theater](https://www.pentagram.com/work/the-public-theater?page=1&rel=search) | The designers relate an active typographic language to the theatre's public mission | Let the purpose shape typography and composition. Do not reproduce the theatre's literal identity or apply its expressive treatment to every task. |
| [Pentagram: MIT Media Lab](https://www.pentagram.com/news/mit-media-lab) | A shared seven-by-seven grid supports the lab monogram and distinct group identities | Use repeatable generative rules to achieve family coherence. The identity case is not a controlled study of recognition or usability. |
| [Financial Times designers interviewed by magCulture](https://magculture.com/blogs/journal/at-work-with-mark-leeds-and-kevin-wilson-the-financial-times) | The designers connect a move from eight to six columns with an edited, more considered reading experience | Trace editorial measure and layout choices to the reading brief. This is first-hand practice, not evidence for a universal column count. |

For Label, reduce interchangeable slogans and layouts, unmotivated decoration,
and unexamined dependence on the first generated composition. Do not ban rounded
corners or gradients as supposed evidence of AI, or add random irregularity to
fake human authorship. Every effect must serve a language and a task, and ordinary
controls must remain understandable. Recognition, preference and task success
are separate observations. Agent review can identify problems but cannot stand
in for participant findings.

## Chartroom: Material 3 as a complete language

The owner selected Chartroom for a Material Design showpiece. Google describes
Material 3 theming through colour, typography and shape, with named foreground
and container roles. Its Reply example is a useful precedent for selected work
within a list-detail workspace. Chartroom adapts those relationships using
Label's existing semantic colours and Plex fonts, with tonal surfaces, a compact
rail, filter chips and restrained state transitions.

- [Material 3 theming and the Reply example](https://developer.android.com/develop/ui/compose/designsystems/material3)
- [Navigation rail](https://developer.android.com/develop/ui/compose/components/navigation-rail)
- [Adaptive list-detail layouts](https://developer.android.com/develop/ui/compose/layouts/adaptive/list-detail)
- [Filter chips](https://developer.android.com/develop/ui/compose/components/chip)

These are design references, not Android dependencies. The local HTML/CSS viewer
is not Google's component implementation; it does not implement wallpaper colour
extraction or claim Material certification. Reusing a design language does not
establish task success or accessibility for this implementation.

## Sailcloth reference proposed after owner feedback

The owner found the calmer Sailcloth composition generic. Airbnb’s original DLS
account describes a welcoming, accessible and recognisable system, making it a
useful precedent for community participation. Proposed interpretation: readable
headings, editorial event imagery, warm surfaces, concrete participation details
and a coherent navy/yellow identity. The owner’s subsequent request to strengthen Sailcloth led to an illustrated
community-event candidate using this reference. No claim is made that applying it will reproduce Airbnb’s results or establish usability.

- [Airbnb: Building a Visual Language, by Karri Saarinen](https://medium.com/airbnb-design/building-a-visual-language-behind-the-scenes-of-our-airbnb-design-system-224748775e4e)
- [The DLS designer’s account](https://karrisaarinen.com/dls/)

## Purposeful vector illustration

[IBM’s illustration principles](https://www.ibm.com/design/language/illustration/overview/)
place clear purpose and explanation before embellishment. Its
[line-style guidance](https://www.ibm.com/design/language/illustration/line-style/design/)
is a useful precedent for controlled geometry and line weight. Drydock takes
those ideas into original workshop drawings with numbered callouts, while
Chartroom retains its own rounded tonal illustration. This is design precedent,
not evidence that a particular drawing improves inspection performance.

## Helm: attention, stable layout and tables

The owner identified an unflagged 90% disk reading, competing table treatments,
and the need to reserve room for changing values and messages. These are direct
design findings from the local trial. Fixed geometry under expected state changes
is an owner requirement; it does not justify clipping content at enlarged sizes.

[Carbon's status guidance](https://www.carbondesignsystem.com/building-blocks/core/patterns/status-indicators)
combines severity, shape, colour and descriptive labels. Helm uses that principle
for warnings, failures and missing evidence, with app-supplied meanings rather
than thresholds inferred by the pack. Its
[motion guidance](https://v10.carbondesignsystem.com/guidelines/motion/overview/)
distinguishes routine productive motion from expressive moments. Helm's local
choice is brief control feedback and an optional evidence reveal, with static
readings and persistent warnings. This is design guidance, not a measured claim
that motion improves this dashboard.

[Carbon's data-table guidance](https://www.carbondesignsystem.com/building-blocks/core/components/data-table/guidelines)
and [specifications](https://www.carbondesignsystem.com/building-blocks/core/components/data-table/specifications)
provide a precedent for consistent row allowances and coordinated table controls.
Helm adapts those ideas to fixed columns, aligned tabular figures and quieter
row treatments; it does not import Carbon's component implementation.

Ji, Perin and Nacenta's controlled study,
[The Effect of Visual Aids on Reading Numeric Data Tables](https://ieeevis.b-cdn.net/vis_2024/pdfs/v-full-1288.pdf),
found task-dependent benefits: colour and bars helped locate maxima, while zebra
striping helped more for proportional comparisons. That supports choosing cues
for the task rather than declaring one table treatment universally best. Helm's
subtle row tracking and emphasis on nonzero failures are a local hypothesis;
the study did not test this dashboard or its severity semantics.
