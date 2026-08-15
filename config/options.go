package config

type Input struct{ AuditEnabled *bool }
type Options struct{ AuditEnabled bool }

func Load(in Input) Options {
	o := Options{AuditEnabled: true}
	if in.AuditEnabled != nil {
		o.AuditEnabled = *in.AuditEnabled
	}
	return o
}
