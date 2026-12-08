package cpredis

func Subscribe[T any](name string, handle func(T)) {}
