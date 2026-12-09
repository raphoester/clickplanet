package postgres_room_store

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"

	"github.com/raphoester/countryclicker-backend/internal/matches/internal/ground"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/match"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rooms"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rules"
	"github.com/raphoester/countryclicker-backend/internal/shared/cppg"
)

type Store struct {
	db cppg.Conn
}

var _ rooms.Store = Store{}

func New(db cppg.Conn) Store {
	return Store{db: db}
}

func (s Store) Keep(ctx context.Context, batch rooms.Batch) error {
	var c columns
	for i := range batch.Kept {
		if err := c.add(batch.Kept[i]); err != nil {
			return err
		}
	}
	gone := make([]string, len(batch.Gone))
	for i, id := range batch.Gone {
		gone[i] = id.String()
	}
	var guests struct {
		changed, room, guest []string
		arrival              []int64
		kicked               []bool
	}
	for room, list := range batch.Guests {
		guests.changed = append(guests.changed, room.String())
		for i, g := range list {
			guests.room = append(guests.room, room.String())
			guests.guest = append(guests.guest, g.Guest)
			guests.arrival = append(guests.arrival, int64(i))
			guests.kicked = append(guests.kicked, g.Kicked)
		}
	}
	return s.db.InTx(ctx, func(ctx context.Context) error { //nolint:wrapcheck // each statement names its error.
		for _, statement := range []struct {
			what  string
			query string
			args  []any
		}{
			{
				"the rooms", `
				INSERT INTO rooms (id, room, board, phase, time_left, version, seats, seats_per_nation, match_length,
				                   countdown, rematch_countdown, clicks_per_second, click_burst, bot_difficulty, near_km,
				                   capital_shields, end_reason, stopped, knock_out, enemy_click_cost, capitals_apart,
				                   kept_at)
				SELECT id, room, board, phase::room_phase, make_interval(secs => time_left), version, seats,
				       seats_per_nation, make_interval(secs => match_length), make_interval(secs => countdown),
				       make_interval(secs => rematch_countdown), clicks_per_second, click_burst,
				       bot_difficulty::bot_difficulty, near_km, capital_shields, nullif(end_reason, '')::end_reason,
				       stopped, knock_out::knock_out, enemy_click_cost, capitals_apart, now()
				FROM unnest($1::uuid[], $2::text[], $3::text[], $4::float8[], $5::bigint[], $6::integer[],
				            $7::integer[], $8::float8[], $9::float8[], $10::real[], $11::integer[], $12::text[],
				            $13::uuid[], $14::float8[], $15::integer[], $16::text[], $17::boolean[], $18::integer[],
				            $19::text[], $20::real[], $21::integer[])
				     AS r(id, board, phase, time_left, version, seats, seats_per_nation, match_length, countdown,
				          clicks_per_second, click_burst, bot_difficulty, room, rematch_countdown, capital_shields,
				          end_reason, stopped, near_km, knock_out, enemy_click_cost, capitals_apart)
				ON CONFLICT (id) DO UPDATE SET phase = excluded.phase, time_left = excluded.time_left,
				    version = excluded.version, end_reason = excluded.end_reason, seats = excluded.seats,
				    seats_per_nation = excluded.seats_per_nation, match_length = excluded.match_length,
				    bot_difficulty = excluded.bot_difficulty, stopped = excluded.stopped, kept_at = excluded.kept_at,
				    board = excluded.board, capital_shields = excluded.capital_shields, knock_out = excluded.knock_out`,
				[]any{
					pq.Array(c.rooms.id), pq.Array(c.rooms.board), pq.Array(c.rooms.phase), pq.Array(c.rooms.left),
					pq.Array(c.rooms.version), pq.Array(c.rooms.seats), pq.Array(c.rooms.perNation),
					pq.Array(c.rooms.length), pq.Array(c.rooms.countdown), pq.Array(c.rooms.clicksPerSec),
					pq.Array(c.rooms.burst), pq.Array(c.rooms.bots), pq.Array(c.rooms.room), pq.Array(c.rooms.rematch),
					pq.Array(c.rooms.shields), pq.Array(c.rooms.reason), pq.Array(c.rooms.stopped),
					pq.Array(c.rooms.near), pq.Array(c.rooms.knockOut), pq.Array(c.rooms.enemyCost),
					pq.Array(c.rooms.apart),
				},
			},
			{
				// The owner's settings change no loot rule: a match's row is written once.
				"the rooms' loot", `
				INSERT INTO room_loot (room, box_every, boxes_max, box_front_share, box_spread, box_enclose, box_virus,
				                       box_bomb, spread_held, spread_per_box, spread_rings, enclose_held, enclose_per_box,
				                       enclose_max_tiles, virus_held, virus_every, virus_infections, bombs_held,
				                       bomb_range, bomb_rings, box_shield, shield_held, shield_per_box, shield_per_tile,
				                       box_refill, refill_held)
				SELECT room, make_interval(secs => box_every), boxes_max, box_front_share, box_spread, box_enclose,
				       box_virus, box_bomb, spread_held, spread_per_box, spread_rings, enclose_held, enclose_per_box,
				       enclose_max_tiles, virus_held, make_interval(secs => virus_every), virus_infections, bombs_held,
				       bomb_range, bomb_rings, box_shield, shield_held, shield_per_box, shield_per_tile, box_refill,
				       refill_held
				FROM unnest($1::uuid[], $2::float8[], $3::integer[], $4::real[], $5::integer[], $6::integer[],
				            $7::integer[], $8::integer[], $9::integer[], $10::integer[], $11::integer[], $12::integer[],
				            $13::integer[], $14::integer[], $15::integer[], $16::float8[], $17::integer[], $18::integer[],
				            $19::integer[], $20::integer[], $21::integer[], $22::integer[], $23::integer[],
				            $24::integer[], $25::integer[], $26::integer[])
				     AS l(room, box_every, boxes_max, box_front_share, box_spread, box_enclose, box_virus, box_bomb,
				          spread_held, spread_per_box, spread_rings, enclose_held, enclose_per_box, enclose_max_tiles,
				          virus_held, virus_every, virus_infections, bombs_held, bomb_range, bomb_rings, box_shield,
				          shield_held, shield_per_box, shield_per_tile, box_refill, refill_held)
				ON CONFLICT (room) DO NOTHING`,
				c.args(),
			},
			{
				// A room counting down seats and unseats guests: its nations and players are written whole.
				"the lobbies' seats", `
				WITH gone AS (DELETE FROM nations WHERE room = ANY($1::uuid[]))
				DELETE FROM players WHERE room = ANY($1::uuid[])`,
				[]any{pq.Array(c.lobbies)},
			},
			{
				"the nations", `
				INSERT INTO nations (room, nation, flag, capital)
				SELECT * FROM unnest($1::uuid[], $2::smallint[], $3::text[], $4::integer[])
				ON CONFLICT (room, nation) DO NOTHING`,
				[]any{
					pq.Array(c.nations.room), pq.Array(c.nations.nation), pq.Array(c.nations.flag),
					pq.Array(c.nations.capital),
				},
			},
			{
				"the players", `
				INSERT INTO players (room, seat, name, nation, guest, takes, clicks, bombs, spread_clicks, enclosures,
				                     viruses, shields, refills)
				SELECT * FROM unnest($1::uuid[], $2::smallint[], $3::text[], $4::smallint[], $5::uuid[], $6::integer[],
				                     $7::real[], $8::smallint[], $9::smallint[], $10::smallint[], $11::smallint[],
				                     $12::smallint[], $13::smallint[])
				ON CONFLICT (room, seat) DO UPDATE SET takes = excluded.takes, clicks = excluded.clicks,
				    bombs = excluded.bombs, spread_clicks = excluded.spread_clicks, enclosures = excluded.enclosures,
				    viruses = excluded.viruses, shields = excluded.shields, refills = excluded.refills`,
				[]any{
					pq.Array(c.players.room), pq.Array(c.players.seat), pq.Array(c.players.name),
					pq.Array(c.players.nation), pq.Array(c.players.guest), pq.Array(c.players.takes),
					pq.Array(c.players.clicks), pq.Array(c.players.held.bombs), pq.Array(c.players.held.spreads),
					pq.Array(c.players.held.enclosures), pq.Array(c.players.held.viruses),
					pq.Array(c.players.held.shields), pq.Array(c.players.held.refills),
				},
			},
			{
				"the bots", `
				INSERT INTO bots (room, seat, name, nation, takes, wait, bombs, spread_clicks, enclosures, viruses,
				                  shields, clicks, refills)
				SELECT room, seat, name, nation, takes, make_interval(secs => wait), bombs, spread_clicks, enclosures,
				       viruses, shields, clicks, refills
				FROM unnest($1::uuid[], $2::smallint[], $3::text[], $4::smallint[], $5::integer[], $6::float8[],
				            $7::smallint[], $8::smallint[], $9::smallint[], $10::smallint[], $11::smallint[],
				            $12::real[], $13::smallint[])
				     AS b(room, seat, name, nation, takes, wait, bombs, spread_clicks, enclosures, viruses, shields,
				          clicks, refills)
				ON CONFLICT (room, seat) DO UPDATE SET takes = excluded.takes, wait = excluded.wait,
				    clicks = excluded.clicks,
				    bombs = excluded.bombs, spread_clicks = excluded.spread_clicks, enclosures = excluded.enclosures,
				    viruses = excluded.viruses, shields = excluded.shields, refills = excluded.refills`,
				[]any{
					pq.Array(c.bots.room), pq.Array(c.bots.seat), pq.Array(c.bots.name), pq.Array(c.bots.nation),
					pq.Array(c.bots.takes), pq.Array(c.bots.wait), pq.Array(c.bots.held.bombs),
					pq.Array(c.bots.held.spreads), pq.Array(c.bots.held.enclosures), pq.Array(c.bots.held.viruses),
					pq.Array(c.bots.held.shields), pq.Array(c.bots.clicks), pq.Array(c.bots.held.refills),
				},
			},
			{
				"the tiles", `
				INSERT INTO tiles (room, tile, seat)
				SELECT room, tile, nullif(seat, -1) FROM unnest($1::uuid[], $2::integer[], $3::smallint[]) AS t(room, tile, seat)
				ON CONFLICT (room, tile) DO UPDATE SET seat = excluded.seat`,
				[]any{pq.Array(c.tiles.room), pq.Array(c.tiles.tile), pq.Array(c.tiles.seat)},
			},
			{
				// A match's shields, boxes and viruses are written whole.
				"the shields, boxes and viruses before", `
				WITH shields AS (DELETE FROM shields WHERE room = ANY($1::uuid[])),
				     boxes AS (DELETE FROM boxes WHERE room = ANY($1::uuid[]))
				DELETE FROM viruses WHERE room = ANY($1::uuid[])`,
				[]any{pq.Array(c.rooms.id)},
			},
			{
				"the shields", `
				INSERT INTO shields (room, tile, shields)
				SELECT * FROM unnest($1::uuid[], $2::integer[], $3::smallint[])`,
				[]any{pq.Array(c.shields.room), pq.Array(c.shields.tile), pq.Array(c.shields.shields)},
			},
			{
				"the boxes", `INSERT INTO boxes (room, tile) SELECT * FROM unnest($1::uuid[], $2::integer[])`,
				[]any{pq.Array(c.boxes.room), pq.Array(c.boxes.tile)},
			},
			{
				"the viruses", `
				INSERT INTO viruses (room, virus, seat, tiles, infections, wait)
				SELECT room, virus, seat, tiles[first:last], infections, make_interval(secs => wait)
				FROM unnest($1::uuid[], $2::smallint[], $3::smallint[], $4::integer[], $5::integer[], $6::smallint[],
				            $7::float8[])
				     AS v(room, virus, seat, first, last, infections, wait),
				     LATERAL (SELECT coalesce($8::integer[], '{}') AS tiles) AS t`,
				[]any{
					pq.Array(c.viruses.room), pq.Array(c.viruses.virus), pq.Array(c.viruses.seat),
					pq.Array(c.viruses.first), pq.Array(c.viruses.last), pq.Array(c.viruses.infections),
					pq.Array(c.viruses.wait), pq.Array(c.viruses.tiles),
				},
			},
			{"the matches gone", `DELETE FROM rooms WHERE id = ANY($1::uuid[])`, []any{pq.Array(gone)}},
			{
				// A room's guests are written whole.
				"the rooms' guests before", `DELETE FROM room_guests WHERE room = ANY($1::uuid[])`,
				[]any{pq.Array(guests.changed)},
			},
			{
				"the rooms' guests", `
				INSERT INTO room_guests (room, guest, arrival, kicked)
				SELECT * FROM unnest($1::uuid[], $2::uuid[], $3::integer[], $4::boolean[])`,
				[]any{pq.Array(guests.room), pq.Array(guests.guest), pq.Array(guests.arrival), pq.Array(guests.kicked)},
			},
			{
				"the guests of the rooms gone",
				`DELETE FROM room_guests g WHERE NOT EXISTS (SELECT 1 FROM rooms r WHERE r.room = g.room)`,
				nil,
			},
		} {
			if _, err := s.db.On(ctx).ExecContext(ctx, statement.query, statement.args...); err != nil {
				return fmt.Errorf("failed to keep %s: %w", statement.what, err)
			}
		}
		return nil
	})
}

type columns struct {
	lobbies []string
	rooms   struct {
		id, room, board, phase, bots, reason, knockOut []string
		left, length, countdown, rematch, clicksPerSec []float64
		enemyCost                                      []float64
		stopped                                        []bool
		version                                        []int64
		seats, perNation, burst, shields, near, apart  []int64
	}
	loot struct {
		room                 []string
		boxEvery, virusEvery []float64
		frontShare           []float32
		// Each match's counts, column by column, in the table's order.
		counts [22][]int64
	}
	nations struct {
		room, flag      []string
		nation, capital []int64
	}
	players struct {
		room, name, guest   []string
		seat, nation, takes []int64
		held                held
		clicks              []float64
	}
	bots struct {
		room, name          []string
		seat, nation, takes []int64
		held                held
		wait, clicks        []float64
	}
	tiles struct {
		room       []string
		tile, seat []int64
	}
	shields struct {
		room          []string
		tile, shields []int64
	}
	boxes struct {
		room []string
		tile []int64
	}
	viruses struct {
		room                                        []string
		virus, seat, first, last, infections, tiles []int64
		wait                                        []float64
	}
}

type held struct {
	bombs, spreads, enclosures, viruses, shields, refills []int64
}

func (h *held) add(charges match.Charges) {
	h.bombs = append(h.bombs, int64(charges.Bombs))
	h.spreads = append(h.spreads, int64(charges.Spreads))
	h.enclosures = append(h.enclosures, int64(charges.Enclosures))
	h.viruses = append(h.viruses, int64(charges.Viruses))
	h.shields = append(h.shields, int64(charges.Shields))
	h.refills = append(h.refills, int64(charges.Refills))
}

func (c *columns) add(kept match.Kept) error {
	phase, err := phaseOf(kept.Phase)
	if err != nil {
		return err
	}
	id := kept.ID.String()
	if kept.Phase == match.Countdown {
		c.lobbies = append(c.lobbies, id)
	}
	r := &c.rooms
	r.id = append(r.id, id)
	r.room = append(r.room, kept.Room.String())
	r.board = append(r.board, kept.Board)
	r.phase = append(r.phase, phase)
	r.left = append(r.left, kept.Left.Seconds())
	r.version = append(r.version, int64(kept.Version)) //nolint:gosec // a match has far fewer takes.
	r.seats = append(r.seats, int64(kept.Rules.Seats))
	r.perNation = append(r.perNation, int64(kept.Rules.SeatsPerNation))
	r.length = append(r.length, kept.Rules.Length.Seconds())
	r.countdown = append(r.countdown, kept.Rules.Countdown.Seconds())
	r.rematch = append(r.rematch, kept.Rules.RematchCountdown.Seconds())
	r.clicksPerSec = append(r.clicksPerSec, kept.Rules.ClicksPerSec)
	r.burst = append(r.burst, int64(kept.Rules.ClickBurst))
	r.enemyCost = append(r.enemyCost, kept.Rules.EnemyClickCost)
	r.bots = append(r.bots, string(kept.Rules.Bots))
	r.shields = append(r.shields, int64(kept.Rules.CapitalShields))
	c.addLoot(id, kept.Rules.Loot)
	r.reason = append(r.reason, reasonOf(kept.Reason))
	r.stopped = append(r.stopped, kept.Stopped)
	r.near = append(r.near, int64(kept.Rules.NearKm))
	r.apart = append(r.apart, int64(kept.Rules.CapitalsApart))
	r.knockOut = append(r.knockOut, string(kept.Rules.KnockOut))
	for _, nation := range kept.Nations {
		c.nations.room = append(c.nations.room, id)
		c.nations.nation = append(c.nations.nation, int64(nation.Index))
		c.nations.flag = append(c.nations.flag, string(nation.Flag))
		c.nations.capital = append(c.nations.capital, int64(nation.Capital))
	}
	for _, player := range kept.Players {
		p := &c.players
		p.room = append(p.room, id)
		p.seat = append(p.seat, int64(player.Seat))
		p.name = append(p.name, player.Name)
		p.nation = append(p.nation, int64(player.Nation))
		p.guest = append(p.guest, player.Guest)
		p.takes = append(p.takes, int64(player.Takes))
		p.clicks = append(p.clicks, player.Clicks)
		p.held.add(player.Charges)
	}
	for _, bot := range kept.Bots {
		b := &c.bots
		b.room = append(b.room, id)
		b.seat = append(b.seat, int64(bot.Seat))
		b.name = append(b.name, bot.Name)
		b.nation = append(b.nation, int64(bot.Nation))
		b.takes = append(b.takes, int64(bot.Takes))
		b.wait = append(b.wait, bot.Wait.Seconds())
		b.clicks = append(b.clicks, bot.Clicks)
		b.held.add(bot.Charges)
	}
	for _, hold := range kept.Holds {
		c.tiles.room = append(c.tiles.room, id)
		c.tiles.tile = append(c.tiles.tile, int64(hold.Tile))
		c.tiles.seat = append(c.tiles.seat, int64(hold.Seat))
	}
	for _, tile := range kept.Cleared {
		c.tiles.room = append(c.tiles.room, id)
		c.tiles.tile = append(c.tiles.tile, int64(tile))
		c.tiles.seat = append(c.tiles.seat, -1)
	}
	for _, shielded := range kept.Shields {
		c.shields.room = append(c.shields.room, id)
		c.shields.tile = append(c.shields.tile, int64(shielded.Tile))
		c.shields.shields = append(c.shields.shields, int64(shielded.Shields))
	}
	for _, tile := range kept.Boxes {
		c.boxes.room = append(c.boxes.room, id)
		c.boxes.tile = append(c.boxes.tile, int64(tile))
	}
	for i, virus := range kept.Viruses {
		v := &c.viruses
		v.room = append(v.room, id)
		v.virus = append(v.virus, int64(i))
		v.seat = append(v.seat, int64(virus.Seat))
		v.infections = append(v.infections, int64(virus.Infections))
		v.wait = append(v.wait, virus.Wait.Seconds())
		v.first = append(v.first, int64(len(v.tiles))+1)
		for _, tile := range virus.Tiles {
			v.tiles = append(v.tiles, int64(tile))
		}
		v.last = append(v.last, int64(len(v.tiles)))
	}
	return nil
}

func (c *columns) addLoot(id string, loot rules.Loot) {
	l := &c.loot
	l.room = append(l.room, id)
	l.boxEvery = append(l.boxEvery, loot.BoxEvery.Seconds())
	l.virusEvery = append(l.virusEvery, loot.VirusEvery.Seconds())
	l.frontShare = append(l.frontShare, float32(loot.FrontShare))
	w := loot.Weights
	for i, count := range []int{
		loot.BoxesMax, w.Spread, w.Enclose, w.Virus, w.Bomb, loot.SpreadHeld, loot.SpreadPerBox, loot.SpreadRings,
		loot.EncloseHeld, loot.EnclosePerBox, loot.EncloseMaxTiles, loot.VirusHeld, loot.VirusInfections,
		loot.BombsHeld, loot.BombRange, loot.BombRings, w.Shield, loot.ShieldHeld, loot.ShieldPerBox, loot.ShieldPerTile,
		w.Refill, loot.RefillHeld,
	} {
		l.counts[i] = append(l.counts[i], int64(count))
	}
}

// args are the loot's arrays in the order of the INSERT's unnest.
func (c *columns) args() []any {
	l := c.loot
	args := make([]any, 0, 4+len(l.counts))
	args = append(args, pq.Array(l.room), pq.Array(l.boxEvery), pq.Array(l.counts[0]), pq.Array(l.frontShare))
	for _, counts := range l.counts[1:12] {
		args = append(args, pq.Array(counts))
	}
	args = append(args, pq.Array(l.virusEvery))
	for _, counts := range l.counts[12:] {
		args = append(args, pq.Array(counts))
	}
	return args
}

// reasonOf is the end reason's enum value: empty, kept as NULL, for a match still to end.
func reasonOf(reason match.EndReason) string {
	switch reason {
	case match.TimeUp:
		return "time_up"
	case match.LastStanding:
		return "last_standing"
	}
	return ""
}

func reasonNamed(name sql.NullString) match.EndReason {
	switch name.String {
	case "time_up":
		return match.TimeUp
	case "last_standing":
		return match.LastStanding
	}
	return 0
}

func phaseOf(phase match.Phase) (string, error) {
	switch phase {
	case match.Countdown:
		return "countdown", nil
	case match.Playing:
		return "playing", nil
	case match.Ended:
		return "ended", nil
	}
	return "", fmt.Errorf("a match in phase %d is not kept", phase)
}

func phaseNamed(name string) (match.Phase, error) {
	switch name {
	case "countdown":
		return match.Countdown, nil
	case "playing":
		return match.Playing, nil
	case "ended":
		return match.Ended, nil
	}
	return 0, fmt.Errorf("no phase %q", name)
}

func (s Store) Kept(ctx context.Context) ([]match.Kept, error) {
	var (
		all  []match.Kept
		byID = map[uuid.UUID]int{}
	)
	err := s.each(ctx, "rooms", `
		SELECT rooms.id, rooms.room, board, phase, extract(epoch FROM time_left), version, seats, seats_per_nation,
		       extract(epoch FROM match_length), extract(epoch FROM countdown), extract(epoch FROM rematch_countdown),
		       clicks_per_second, click_burst, bot_difficulty, near_km, capital_shields, end_reason, stopped, knock_out,
		       enemy_click_cost, capitals_apart, extract(epoch FROM l.box_every), l.boxes_max, l.box_front_share, l.box_spread, l.box_enclose,
		       l.box_virus, l.box_bomb, l.spread_held, l.spread_per_box, l.spread_rings, l.enclose_held,
		       l.enclose_per_box, l.enclose_max_tiles, l.virus_held, extract(epoch FROM l.virus_every),
		       l.virus_infections, l.bombs_held, l.bomb_range, l.bomb_rings, l.box_shield, l.shield_held,
		       l.shield_per_box, l.shield_per_tile, l.box_refill, l.refill_held
		FROM rooms JOIN room_loot l ON l.room = rooms.id ORDER BY kept_at, rooms.id`,
		func(rows *sql.Rows) error {
			var (
				id, room                         uuid.UUID
				k                                match.Kept
				phase, bots, knockOut            string
				left, length, countdown, rematch float64
				boxEvery, virusEvery             float64
				reason                           sql.NullString
			)
			l := &k.Rules.Loot
			if err := rows.Scan(&id, &room, &k.Board, &phase, &left, &k.Version, &k.Rules.Seats,
				&k.Rules.SeatsPerNation, &length, &countdown, &rematch, &k.Rules.ClicksPerSec, &k.Rules.ClickBurst,
				&bots, &k.Rules.NearKm, &k.Rules.CapitalShields, &reason, &k.Stopped, &knockOut,
				&k.Rules.EnemyClickCost, &k.Rules.CapitalsApart, &boxEvery, &l.BoxesMax,
				&l.FrontShare, &l.Weights.Spread, &l.Weights.Enclose, &l.Weights.Virus, &l.Weights.Bomb, &l.SpreadHeld,
				&l.SpreadPerBox, &l.SpreadRings, &l.EncloseHeld, &l.EnclosePerBox, &l.EncloseMaxTiles, &l.VirusHeld,
				&virusEvery, &l.VirusInfections, &l.BombsHeld, &l.BombRange, &l.BombRings, &l.Weights.Shield,
				&l.ShieldHeld, &l.ShieldPerBox, &l.ShieldPerTile, &l.Weights.Refill, &l.RefillHeld); err != nil {
				return err //nolint:wrapcheck // each wraps it.
			}
			p, err := phaseNamed(phase)
			if err != nil {
				return err
			}
			k.ID, k.Room, k.Phase, k.Left = match.ID(id), match.ID(room), p, seconds(left)
			k.Rules.Length, k.Rules.Countdown, k.Rules.Bots = seconds(length), seconds(countdown), rules.Difficulty(bots)
			k.Rules.RematchCountdown, k.Reason = seconds(rematch), reasonNamed(reason)
			k.Rules.KnockOut = rules.KnockOut(knockOut)
			l.BoxEvery, l.VirusEvery = seconds(boxEvery), seconds(virusEvery)
			byID[id] = len(all)
			all = append(all, k)
			return nil
		})
	if err != nil {
		return nil, err
	}

	of := func(id uuid.UUID) (*match.Kept, error) {
		i, ok := byID[id]
		if !ok {
			return nil, fmt.Errorf("a row of the room %s, which is not kept", id)
		}
		return &all[i], nil
	}
	for _, read := range []struct {
		what, query string
		scan        func(rows *sql.Rows) error
	}{
		{"nations", `SELECT room, nation, flag, capital FROM nations ORDER BY room, nation`, func(rows *sql.Rows) error {
			var (
				id     uuid.UUID
				nation match.Nation
			)
			if err := rows.Scan(&id, &nation.Index, &nation.Flag, &nation.Capital); err != nil {
				return err //nolint:wrapcheck // each wraps it.
			}
			k, err := of(id)
			if err != nil {
				return err
			}
			k.Nations = append(k.Nations, nation)
			return nil
		}},
		{
			"players", `
			SELECT room, seat, name, nation, guest, takes, clicks, bombs, spread_clicks, enclosures, viruses, shields,
			       refills
			FROM players ORDER BY room, seat`,
			func(rows *sql.Rows) error {
				var (
					id     uuid.UUID
					player match.KeptPlayer
				)
				if err := rows.Scan(&id, &player.Seat, &player.Name, &player.Nation, &player.Guest, &player.Takes,
					&player.Clicks, &player.Charges.Bombs, &player.Charges.Spreads, &player.Charges.Enclosures,
					&player.Charges.Viruses, &player.Charges.Shields, &player.Charges.Refills); err != nil {
					return err //nolint:wrapcheck // each wraps it.
				}
				k, err := of(id)
				if err != nil {
					return err
				}
				k.Players = append(k.Players, player)
				return nil
			},
		},
		{
			"bots", `
			SELECT room, seat, name, nation, takes, extract(epoch FROM wait), bombs, spread_clicks, enclosures, viruses,
			       shields, clicks, refills
			FROM bots ORDER BY room, seat`,
			func(rows *sql.Rows) error {
				var (
					id   uuid.UUID
					bot  match.KeptBot
					wait float64
				)
				if err := rows.Scan(&id, &bot.Seat, &bot.Name, &bot.Nation, &bot.Takes, &wait, &bot.Charges.Bombs,
					&bot.Charges.Spreads, &bot.Charges.Enclosures, &bot.Charges.Viruses, &bot.Charges.Shields,
					&bot.Clicks, &bot.Charges.Refills); err != nil {
					return err //nolint:wrapcheck // each wraps it.
				}
				k, err := of(id)
				if err != nil {
					return err
				}
				bot.Wait = seconds(wait)
				k.Bots = append(k.Bots, bot)
				return nil
			},
		},
		{"tiles", `SELECT room, tile, seat FROM tiles ORDER BY room, tile`, func(rows *sql.Rows) error {
			var (
				id   uuid.UUID
				tile int64
				seat sql.NullInt64
			)
			if err := rows.Scan(&id, &tile, &seat); err != nil {
				return err //nolint:wrapcheck // each wraps it.
			}
			k, err := of(id)
			if err != nil {
				return err
			}
			at := ground.Tile(tile) //nolint:gosec // a board has fewer tiles than uint32 holds.
			if !seat.Valid {
				k.Cleared = append(k.Cleared, at)
				return nil
			}
			k.Holds = append(k.Holds, match.Hold{Tile: at, Seat: int(seat.Int64)})
			return nil
		}},
		{"shields", `SELECT room, tile, shields FROM shields ORDER BY room, tile`, func(rows *sql.Rows) error {
			var (
				id       uuid.UUID
				tile     int64
				shielded match.Strike
			)
			if err := rows.Scan(&id, &tile, &shielded.Shields); err != nil {
				return err //nolint:wrapcheck // each wraps it.
			}
			k, err := of(id)
			if err != nil {
				return err
			}
			shielded.Tile = ground.Tile(tile) //nolint:gosec // a board has fewer tiles than uint32 holds.
			k.Shields = append(k.Shields, shielded)
			return nil
		}},
		{"boxes", `SELECT room, tile FROM boxes ORDER BY room, tile`, func(rows *sql.Rows) error {
			var (
				id   uuid.UUID
				tile int64
			)
			if err := rows.Scan(&id, &tile); err != nil {
				return err //nolint:wrapcheck // each wraps it.
			}
			k, err := of(id)
			if err != nil {
				return err
			}
			k.Boxes = append(k.Boxes, ground.Tile(tile)) //nolint:gosec // a board has fewer tiles than uint32 holds.
			return nil
		}},
		{
			"viruses", `SELECT room, seat, tiles, infections, extract(epoch FROM wait) FROM viruses ORDER BY room, virus`,
			func(rows *sql.Rows) error {
				var (
					id    uuid.UUID
					virus match.KeptVirus
					tiles pq.Int64Array
					wait  float64
				)
				if err := rows.Scan(&id, &virus.Seat, &tiles, &virus.Infections, &wait); err != nil {
					return err //nolint:wrapcheck // each wraps it.
				}
				k, err := of(id)
				if err != nil {
					return err
				}
				for _, tile := range tiles {
					virus.Tiles = append(virus.Tiles, ground.Tile(tile)) //nolint:gosec // a board's tile.
				}
				virus.Wait = seconds(wait)
				k.Viruses = append(k.Viruses, virus)
				return nil
			},
		},
	} {
		if err := s.each(ctx, read.what, read.query, read.scan); err != nil {
			return nil, err
		}
	}
	return all, nil
}

func (s Store) Guests(ctx context.Context) (map[match.ID][]rooms.Guest, error) {
	guests := map[match.ID][]rooms.Guest{}
	err := s.each(ctx, "rooms' guests", `SELECT room, guest, kicked FROM room_guests ORDER BY room, arrival`,
		func(rows *sql.Rows) error {
			var (
				room, guest uuid.UUID
				kicked      bool
			)
			if err := rows.Scan(&room, &guest, &kicked); err != nil {
				return err //nolint:wrapcheck // each wraps it.
			}
			guests[match.ID(room)] = append(guests[match.ID(room)], rooms.Guest{Guest: guest.String(), Kicked: kicked})
			return nil
		})
	if err != nil {
		return nil, err
	}
	return guests, nil
}

func (s Store) each(ctx context.Context, what, query string, scan func(rows *sql.Rows) error) error {
	rows, err := s.db.On(ctx).QueryContext(ctx, query)
	if err != nil {
		return fmt.Errorf("failed to read the kept %s: %w", what, err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		if err := scan(rows); err != nil {
			return fmt.Errorf("failed to read the kept %s: %w", what, err)
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("failed to read the kept %s: %w", what, err)
	}
	return nil
}

func seconds(s float64) time.Duration {
	return time.Duration(s * float64(time.Second))
}
