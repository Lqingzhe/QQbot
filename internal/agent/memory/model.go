package memory

type TypeBaseWeight float32

func (i TypeBaseWeight) F32() float32 {
	return float32(i)
}
func (i TypeBaseWeight) DecayRate() float32 {
	switch i {
	case Preference:
		return 0.023 //约30天半衰期
	case Fact:
		return 0.1 //约7天半衰期
	case Event:
		return 0.17 //约4天半衰期
	case Meme:
		return 0.35 //约2天半衰期
	case Unknown:
		return 0.35
	default:
		return Unknown.DecayRate()
	}
}
func StringToTypeBaseWeight(s string) TypeBaseWeight {
	switch s {
	case "Preference":
		return Preference
	case "Fact":
		return Fact
	case "Event":
		return Event
	case "Meme":
		return Meme
	default:
		return Unknown
	}
}

const (
	Preference TypeBaseWeight = 1
	Fact       TypeBaseWeight = 0.85
	Event      TypeBaseWeight = 0.75
	Meme       TypeBaseWeight = 0.7
	Unknown    TypeBaseWeight = 0.5
)
