package modules

var Registry []Module

type Module struct {
	Name      string
	ApkAuthor string
	Proto     []string
	Extension string
	Decrypt   func(proto, payload, extension, file string) (string, error)
}

func Register(m Module) {
	Registry = append(Registry, m)
}
