# Receive a reply while writing

A person reading earlier messages should stay there. Someone following
the latest messages should see the next one. Both should keep their work
and their place in the reply box.

## Use the same page

Start from [the records example](../records/README.md). Use this
[fields file](fields.html) in place of the gallery fields. Load
[replies.css](replies.css) after the page styles and [replies.js](replies.js)
after the page script, before Alpine CSP. The example uses one open
conversation. It shares the list, search, return, submit and field error
handling. Set the submit label to the app's action for sending a reply.

Pass `Thread` and `Reply` in `Detail.Fields`. Reply is a notes field.
Keep `Detail.Saved` false so the form stays available. Thread takes

| Key | Purpose |
|---|---|
| ID | The stable conversation ID as a string. Two conversations may have the same title. |
| Title and Latest | A heading for the history and an action to jump to new messages. |
| URL | The app's read route for this conversation. Include the conversation key. |
| ReadError | What to show if a read fails. |
| Messages | The visible history in order. Each entry has a unique ID, Author, Timestamp for the time element, a readable Time and plain Text. |
| Receipt | Supply only on the response confirming the person's own post. Set Detail.Confirmation on that response too. |

Start with the ordinary page, form and links. With scripts off, reopening
the conversation reads the current messages. On an invalid POST, keep the
entered text and return its field error. Confirm a successful POST with
the updated thread and an empty reply box. Keep the record version for
the thing being edited. An unrelated incoming message should leave a
valid draft available.

## Connect the app's existing notifications

When the app learns that conversation 86 has changed, it can signal

```js
window.dispatchEvent(new CustomEvent("reply-arrived", {detail: {id: "86"}}))
```

Keep the transport and access checks in the app. The notice carries a
key. The open conversation uses HTMX to read just its new entries.
Return the `reply-entries` template with Messages after the supplied
`after` ID, in order. The initial read can have no cursor. A response
with no new entries may use 204. Only use this append pattern for a
history that grows at the end. Edited or removed messages need a separate
way to reconcile their contents.

The request leaves the textarea in place. Its selection, inner scroll
position and focus survive arrivals. Alpine also keeps the selection with
a page-local draft when the reader returns to the list. Arrivals leave the
decision unchanged. The jump action appears when a new entry arrives
while the reader is further up the log.

If the read fails, **Check replies** asks for messages after the last
one already loaded. The draft stays in place. A successful read
returns focus to the conversation if the button still has focus. A later
notice can also clear the error while the person continues typing.

## Check two conversations with the same title

From the Label root, run

```sh
python3 -B examples/replies/testdata/check.py ../gas --browser chromium
python3 -B examples/replies/testdata/check.py ../gas --browser webkit
```

The [local host](testdata/thread.py) uses fictional messages. The test
supplies the change signal and checks the real GET and POST responses,
including two arrivals in flight, retrying a failed read, a rejected reply,
resuming a scrolled draft and one confirmed write. It also submits a
native form. Check the app's notification delivery independently.
