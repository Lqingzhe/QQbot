package handlemessage

type Deps struct {
	IsInGroup   func(int64) bool
	IsInPrivate func(int64) bool
	GetSelfQQ   func() int64
}

var deps Deps

func SetDeps(d Deps) {
	deps = d
}