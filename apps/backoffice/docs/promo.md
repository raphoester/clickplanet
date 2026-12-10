# Promo: the battle teasers

The Promo page (`src/promo/`, `#/promo`, under Ops) edits each rule set's teaser cards and the library of backgrounds
they pick from. The rules are the backend's [Promo](../../backend/docs/promo.md).

- **An upload does not ask first**, as a video's does not ([Videos](videos.md)). A removal does.
- **The server refuses to remove a background a card shows**, and names the sets.
- **The battle's values (`{battle.points.first}` …) show as in the server's example ×3 battle**, labelled so: a set
  plays in no battle of its own.
- **A card being written is filled in the page** (`fill.ts`) with the server's rules: a number with no trailing zero, a
  duration in its largest whole unit. Change both together. A card as saved shows what the server filled, or its
  `problem`.
- **Save stays off while a card shows a problem the server would refuse.** Saving no card removes every card, and the
  question says its battles are not teased then.
