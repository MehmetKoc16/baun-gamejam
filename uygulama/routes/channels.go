package routes

import (
	"strconv"

	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

func Channels(channel *routing.Channels) {
	channel.Private("etkinlik.{event}.duvar", mediaWall)
}

// mediaWall özel duvar kanalını yalnız etkinlik üyelerine ve yöneticilerine açar;
// misafirler yalnız herkese açık paylaşımların sinyal verdiği genel kanalı dinler.
func mediaWall(r *web.Request, _ *models.User) (bool, error) {
	eventID, err := strconv.ParseInt(r.PathValue("event"), 10, 64)
	if err != nil || eventID <= 0 {
		return false, nil
	}
	return services.From(r).Sosyal.CanSubscribeWall(r, eventID)
}
