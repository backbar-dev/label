# Log a reading

Use this example when someone needs earlier measurements to interpret a new
one. A sound engineer checks six inputs in the same studio. Two microphones
have the same name. The channel number and position identify the right one.

From a Label checkout with a sibling Gas checkout, run

```sh
python3 -B examples/readings/testdata/studio.py ../gas
```

Open the printed local address. On the second vocal channel, compare
the last peak with its target. Open the exact values. Try a peak of 6,
then −10.5, and mark the gain for adjustment. Save. Check the other vocal
channel, change the original entry and cancel. The readings are fictional.
The server keeps the changes in memory until it stops.

## What to carry over

- Give a reading a place, time and unit. Keep the last observation, target
  and new entry distinct. The studio uses an [optional header](../records/host.md#decide-what-stays-in-view)
  to identify the session on a long page. A measured zero and an absent reading differ.
  Compare the piano with the audience microphone.
- Align the channel numbers, results and form labels. Use the same scale
  across comparable channels. The dashed line here is the common target.
  Use the stored observations for both the line and the exact values.
  On the narrowest screens keep the values even if the graph cannot fit.
- Keep the form and the summary control still when switching views. Use
  native `details` for the values. The graph needs no script. If a pair of
  numbers is enough, supply only [the comparison](../records/README.md#put-the-comparison-beside-the-decision).
- Show the recorded result in the list. Include the next link only when
  another unchecked channel matches the current search.

## Prepare the project once

Follow [the record host instructions](../records/host.md). Use Helm and
load common, controls, finder, [symbols](../../ui/SYMBOLS.md) and
[instruments](../../ui/INSTRUMENTS.md), then the records and readings
stylesheets. Use the local symbol sheet. Keep the records script, HTMX
and Alpine CSP from the prepared page. In Gas use the app's asset helper
for every link, including the sheet and mark.

Parse [readings.html](readings.html) after the page and controls and
before [fields.html](fields.html). The project supplies the header, list,
history and result. The records page still owns the form and its read-only
comparison. A new author can change just the two field calls.

The [host](testdata/studio.py) supplies Session, Edition, Date and Progress.
For the optional Share, supply one block per item up to twelve and a count
of completed items. Give each row its stored Meta, Checked flag and any
outstanding Action. Detail takes Evidence, optional History and an optional
Next link. Keep the channel order stable after a save.

The example plots ten evenly spaced readings, from left to right, across
540 units. The vertical scale runs from 0 at the top to 144 at the bottom.
The host supplies X, Y, Time and Value for each point, the unit, three scale
labels, both time labels and the summary text. The target is the midpoint
of this scale. Change the scale and reference together for another task.
For irregular or incomplete data, supply the facts alone until the project
can show the gaps accurately.

## Check the handover

With the [showcase browser setup](../../cmd/showcase/README.md), run

```sh
python3 -B examples/readings/testdata/check.py ../gas --browser chromium
python3 -B examples/readings/testdata/check.py ../gas --browser webkit
```

Add `--screens /tmp/readings` to see the checked states. The checks cover
two similar channels, data and control positions, an interrupted draft,
rejection, correction, a cancelled change and the next unchecked channel.
They also run with scripts off and with enlarged text.
