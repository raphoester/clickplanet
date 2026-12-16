# Nudges

**A nudge is a full screen that reminds or asks, with no fact of the moment behind it**: the next battle's teaser, the
shop's sale, and the asks (a TikTok follow, a YouTube subscribe). A moment tells what just happened and plays
once; a nudge comes back on a clock. Both go through the one announcements queue ([Battles](battle.md#the-announcements-queue)),
so nothing is drawn over anything.

## The lane

- **At most one nudge in the queue, only when the queue is empty and the map showed for 3 s**, so the moments due as a
  page opens queue first.
- **The teaser before any ask**, by its own rules ([Battles](battle.md#the-teaser)).
- **Then the sale while one runs, in the asks' place**: no ask shows during a sale.
- **Then one ask, when no ask and no teaser was closed in the last 12 hours**, the asks in turn.
- **No ask and no sale on a guided page (a first visit, until its 50 takes) or during a battle.**
- **Closing counts as asked; the link counts as followed.** A follow opened is never asked again.
- **No count of its own**: whether the asks work is read where they land, in Zernio's follower stats.
- **No donation ask.** A "Buy me a coffee" ask and button never brought a payment, so the game asks for none.

## The sale

- **Due on the first visit while a sale runs, then once a day at most, and once more in its last 6 hours.** A sale is
  known by its end. Closing it and its button both count as seen; a sale that ends while it shows closes it.
- **It shows the sale of the shop's mode.** In wallet mode: the Shekel packs' sale, its title from the sale's name (an
  unknown name reads as a plain "Shekel Sale"), three packs at their struck list price and their price now, and a
  button that opens the wallet. In direct mode: the flag's plans, and a line that the cut is off the first payment and
  a month or a year then renews at its full price, as the coupon is ([The shop](shop.md#a-sale)).
- **In fake mode**, `startSale(5)` shows it at once on a page past its guided visit; `startSale(5, 30, "christmas")`
  names it.
