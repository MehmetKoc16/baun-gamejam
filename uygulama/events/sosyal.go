package events

import (
	"fmt"

	"go.laravel.com/broadcast"
)

// MedyaDuvariGuncellendi canlı duvara "yenile" sinyali verir. Yük içerik taşımaz:
// tarayıcı duvarı kısmi yeniden yüklemeyle sunucudan ister ve görünürlük her
// istekte yeniden denetlenir.
type MedyaDuvariGuncellendi struct {
	EventID int64 `json:"etkinlik_id"`
	Genel   bool  `json:"-"`
	Etkin   bool  `json:"-"`
}

func MedyaDuvariUyeKanali(eventID int64) broadcast.Channel {
	return broadcast.Private(fmt.Sprintf("etkinlik.%d.duvar", eventID))
}

func MedyaDuvariGenelKanali(eventID int64) broadcast.Channel {
	return broadcast.Public(fmt.Sprintf("etkinlik.%d.duvar.genel", eventID))
}

func (e MedyaDuvariGuncellendi) BroadcastOn() []broadcast.Channel {
	channels := []broadcast.Channel{MedyaDuvariUyeKanali(e.EventID)}
	if e.Genel {
		channels = append(channels, MedyaDuvariGenelKanali(e.EventID))
	}
	return channels
}

func (e MedyaDuvariGuncellendi) BroadcastWhen() bool {
	return e.Etkin
}
