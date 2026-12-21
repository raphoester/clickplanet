# Acting on a report

The Reports inbox (`src/reports/`, `#/reports`): the list with what was said, one report, one verdict that acts and
closes it, then the next. The rules of a report are the backend's [Support](../../backend/docs/support.md#player-reports).

An automatic outcome, mute or removal links to its [AI decision](decisions.md). A cheating report can show the
antibot's suggestion beside the open verdict. Marking that suggestion leaves the operator's verdict alone.

- **The row shows the reported line itself**, not only the reason, and `×N` for an account reported more than once.
- **The report shows where the reported account stands** (its ban, the jury's opinion, its mute), so the verdict starts
  from what was done already.
- **The verdict is one form**: remove the message, mute, ban, a comment, and close the account's other open reports too.
  Act and Dismiss each ask one question that names every step.
- **The steps run in order, and a step the server refuses stops the rest.** The page says what was done, then the
  refusal, and the report stays open.
- **The removal and the mute keep a reason in the account's moderation history**: the comment, or else the report's
  reason, cut to the server's 500 characters.
- **An empty comment records what was done** ("Removed the message. Muted for 1 day.").

## The chat around it

- **A message alone cannot be judged**, so the page reads the chat around it: 10 messages before and 10 after, then more
  on demand.
- **"What they said" is folded and read only once opened**, except for a report that names no message (from a player's
  card), where it is the only evidence.
- **One of their messages a conversation already holds gets none of its own, and conversations that touch are joined**,
  so an exchange of three insults reads as one conversation.
- **A line said in a flag's room is tagged with it**: only that flag's players read it, and a conversation can mix the
  World chat with a room's lines.
