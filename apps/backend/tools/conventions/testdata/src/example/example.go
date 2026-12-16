package example

import c "context"

type store interface {
	InTx(c.Context, func(c.Context) error) error
}

func sets(flags map[string]bool, bits []bool) {
	_ = make(map[int]struct{}) // want "use cpcolls.Set instead of a map to struct"
	flags["seen"] = true       // want "use cpcolls.Set instead of a map to bool"
	flags["unset"] = false
	bits[0] = true
}

func transactions(ctx c.Context, db store) {
	_ = db.InTx(ctx, func(inner c.Context) error { return ctx.Err() }) // want "name the transaction's context ctx"
	_ = db.InTx(ctx, func(ctx c.Context) error { return ctx.Err() })
}
