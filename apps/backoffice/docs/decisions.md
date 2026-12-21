# AI decisions

Open **Moderation → [AI decisions](https://backoffice.clickplanet.lol/#/decisions)** for the tasks the server has
seen. Pick a task for its newest decisions or only those marked wrong. A task name is data. New tasks need no
page change. Only the links back to a submission or report and the way their evidence is shown depend on the name.

**A decision link opens the captured case** (`#/decisions/<id>`). Pictures are read by their original position.
Chat shows the reported line in its conversation and quotes the messages the model flagged. Reconstructed records
can lack the original request, model and cost. Erased records retain their facts.

**Mark as wrong** records the note and the learning choice once. The first mark is final. The game handles any
reversal separately, even with learning off. The page reads the case again after marking and once more after
three seconds to allow for event delivery. A cheating suggestion is advice only.

A report, a mute and several removals can share one decision. The open case shares that read and the saved mark
across its controls. Older rows without a decision id have no link or marking action.
