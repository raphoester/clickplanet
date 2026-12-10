# Badges

**A player's badges are its streak and the title it wears, drawn beside its name wherever the name shows.** The page
composes them: the name from the nameplates store ([Nameplates](nameplates.md)), the badges from one store, both read
by the account id beside the name. Nothing else carries badges. `GetBadges` is the backend's
[Progression](../../backend/docs/progression.md#the-badges).

- **Asked, then batched per frame**: the accounts asked within 16 ms go out in one call, cut at 100 ids, the server's
  limit. A chat history of 200 messages from 40 authors is one call.
- **Fresh for 5 minutes**: another player's new title, or a streak it extended today, shows within 5 minutes, at the
  next render of its name.
- **An account the server leaves out is kept as `NO_BADGE`**, and not asked again while fresh.
- **A failed read breaks nothing**: names draw as they would, and those accounts are read again no sooner than a minute
  later. A backend with no `GetBadges` costs one call a minute.
- **A badge read again unchanged keeps its object**, so a name that shows it does not render again.
- **What the page learns of its own account it writes at once, and an older read cannot undo it**: the title worn
  (from `WearTitle` and `GetTitles`) and the streak (from its own `GetProgress`).
- **The page expires its own badge when it cannot tell the change**: after the day's first take (the streak moved, by
  an amount the page cannot know) and after a title earned (a higher rank on the worn track replaces it on the server).
- **A player card expires its player's badge as it opens**, so the title on its banner agrees with the titles listed
  under it.
- **The boards, the Hall of Fame and the debrief draw the title worn now**: scoring never keeps a title.
