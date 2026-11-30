package cpletterhead

// The game's colours, copied from the page's apps/frontend/src/tokens.css (the backend cannot read the page's files):
// change one there, change it here. Each keeps its job (apps/frontend/DESIGN.md).
const (
	ink         = "#05070D" // --ink: every outline and hard shadow
	ground      = "#0B1226" // --ground: the sky behind the panels
	groundGlow  = "#1D2D5C" // --ground-glow
	panel       = "#18224A" // --panel
	panelRaised = "#222F61" // --panel-raised: a box inside a panel
	text        = "#FFFFFF" // --text
	textSoft    = "#C9D1F5" // --text-soft
	textMuted   = "#9DAAE0" // --text-muted
	textFaint   = "#7F89B0" // --text-faint
	action      = "#E5402B" // --action: the one thing to press
	gold        = "#FFC93C" // --gold: the headlines
	goldLight   = "#FFE58A" // --gold-light
	goldShade   = "#E09A12" // --gold-shade
	goldInk     = "#4A2C02" // --gold-ink
)

// The sale nudge's mixes of gold into ink (apps/frontend/src/app/nudges/SaleNudge.css), worked out, since a mail
// client draws no color-mix().
const (
	goldOnInk12 = "#231E13" // color-mix(in srgb, var(--gold) 12%, var(--ink)): a plan's box, the time left
	goldOnInk45 = "#765E22" // 45%: the time left's outline
	goldOnInk55 = "#8F7227" // 55%: a plan's outline
	goldGlow    = "rgba(255,201,60,0.24)"
)
