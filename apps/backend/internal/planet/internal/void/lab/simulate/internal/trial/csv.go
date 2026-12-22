package trial

import (
	"encoding/csv"
	"fmt"
	"io"
	"iter"
	"strconv"
	"time"
)

func WriteCSV(out io.Writer, results iter.Seq2[Result, error]) error {
	w := csv.NewWriter(out)
	columns := []string{
		"scenario", "style", "players", "effort", "seed", "seconds", "clicks", "strikes", "saved", "killed",
		"hearts", "initial", "final", "start_units", "final_units", "peak", "won", "pattern", "limit_seconds", "births", "income", "typical",
		"initial_hearts", "automatic", "strength", "defences", "brakes", "first_loss_s", "first_response_s", "area_30s", "max_rise_30s",
		"retune_after_s", "retune_to", "retuned",
	}
	for r, err := range results {
		if err != nil {
			return err
		}
		if columns != nil {
			if r.coast != nil {
				columns = append(columns, "landings_6s", "links_30s", "gb_6s", "gb_30s", "gb_final", "first_gap_s", "reconnected")
			}
			if err := w.Write(columns); err != nil {
				return fmt.Errorf("write header: %w", err)
			}
			columns = nil
		}
		if err := w.Write(r.record()); err != nil {
			return fmt.Errorf("write result: %w", err)
		}
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return fmt.Errorf("flush trials: %w", err)
	}
	return nil
}

func (r Result) record() []string {
	str := strconv.Itoa
	row := []string{
		string(r.Scenario), string(r.Tactics), str(r.Others), str(r.Effort), strconv.FormatUint(r.Seed, 10),
		fmt.Sprintf("%.2f", r.Duration.Seconds()), str(r.Clicks), str(r.Strikes), str(r.Saved), str(r.Kills),
		str(r.Hearts), str(r.Initial), str(r.Final), str(r.StartUnits), str(r.FinalUnits), str(r.Peak),
		strconv.FormatBool(r.Final == 0), string(r.Pattern), str(r.Limit), str(r.Births),
		strconv.FormatFloat(r.Rules.Share, 'g', -1, 64), strconv.FormatFloat(r.Rules.Typical, 'g', -1, 64),
		str(r.InitialHearts),
		strconv.FormatBool(r.Regulation.Automatic), str(r.InitialStrength), str(r.Regulation.Defences), str(r.Regulation.Brakes),
		fmt.Sprintf("%.2f", r.FirstLoss.Seconds()), fmt.Sprintf("%.2f", r.FirstResponse.Seconds()), str(r.Early), str(r.MaxRise),
		str(r.RetuneAfter), str(r.RetuneTo), strconv.FormatBool(r.Retuned),
	}
	if c := r.coast; c != nil {
		at := func(second, value int) string {
			if r.Duration < time.Duration(second)*time.Second {
				return ""
			}
			return str(value)
		}
		row = append(row, at(6, c.landings), at(30, c.links30), at(6, c.british6), at(30, c.british30), str(c.britishFinal),
			fmt.Sprintf("%.2f", c.firstGap.Seconds()), strconv.FormatBool(c.reconnected))
	}
	return row
}
