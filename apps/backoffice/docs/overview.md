# What this is

**The operator's page, at `backoffice.clickplanet.lol`.** It calls the backend's `AdminService`s, which were
reachable only over SSH before. **Most admin methods have a place on it**; the jobs' calls and a few reads are
Claude's and the jobs' alone (see [Claude as a connector](../../backend/docs/connector.md)). One page at a time, picked in the
burger menu (see [The menu](menu.md)), by group:

- **Overview**: Home, how the game is doing now and over the last hours (see [The home page](home.md)).
- **Feedback**: Ideas and bugs, the notes players send, which the operator answers by email (see
  [Answering a note](notes.md)), each with who sent it (see [Who sent a note](note-sender.md)) and its photos and
  videos (see [A note's photos and videos](note-media.md)).
- **Moderation**: Reports, which the operator acts on and closes (see [Acting on a report](reports.md)),
  Players, who played and every tool on one player (see [The player page](player-page.md)), Graffiti, the
  swastikas and banned words the vandal squad flagged, drawn, with their painter's ban and revert (see [Graffiti](graffiti.md)), and
  Flag submissions, the flags players submit, approved or rejected, then opened once paid for (see
  [Flag submissions](flag-submissions.md)).
- **Map**: Download a replay (see [The map tools](map-tools.md)).
- **Clips**: Clip stats, the daily numbers of every post the game made, the clips' among them, and a CSV of them (see
  [Clip stats](clip-stats.md)), the Lab, each experiment of the video lab against the control of the same days, and
  each day's arrivals by platform (see [The Lab](lab.md)), and Videos, the season-end videos to post by hand, with their captions (see
  [Videos](videos.md)).
- **Ops**: Timeline, what the gamemaster does next, as blocks and a list; Reconcile titles, the run after a deploy; Link Discord members, the players in the Discord server whom no sign-in linked; Game rules, the rule sets the game plays by; Box & quiz rules, the rule sets the boxes are offered by and the quizzes asked by; Anti-bot rules,
  the rule sets the antibot judges with; Mission rules, the numbers a flag mission is drawn with; Coin rules, what each mission pays in coins; Rule schedule, which set planet, the antibot, the boxes, the bonuses and the quizzes play and when, and a battle's points' times; Seasons, each season's window (see [Ops](ops.md)); Flags, the sold flags, opened, given days, renamed and closed by hand (see
  [Flags](flags.md)); and Promo, the backgrounds and each rule set's cards a battle is teased with in the game (see [Promo](promo.md)).

What is left of the plan is a live chat view: `ListMessages` pages through the chat (the report and player pages
read it), and no admin method streams it.

It is a third app, not a page of the game: **it imports nothing from `apps/frontend`** and has no Three.js (see
the root's [Independence of the apps](../../../docs/app-independence.md)).
